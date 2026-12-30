package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/robertpelloni/hyperharness/foundation/adapters"
	"github.com/robertpelloni/hyperharness/internal/ai"
	"github.com/robertpelloni/hyperharness/internal/cache"
	"github.com/robertpelloni/hyperharness/internal/git"
	"github.com/robertpelloni/hyperharness/internal/memory"
	"github.com/robertpelloni/hyperharness/tools"
)

// LoopEventType identifies agent loop events
type LoopEventType string

const (
	LoopEventMessageStart  LoopEventType = "message_start"
	LoopEventMessageDelta  LoopEventType = "message_delta"
	LoopEventMessageEnd    LoopEventType = "message_end"
	LoopEventToolCallStart LoopEventType = "tool_call_start"
	LoopEventToolCallEnd   LoopEventType = "tool_call_end"
	LoopEventThinkingStart LoopEventType = "thinking_start"
	LoopEventThinkingEnd   LoopEventType = "thinking_end"
	LoopEventError         LoopEventType = "error"
	LoopEventComplete      LoopEventType = "complete"
)

// LoopEvent is emitted by the agent loop during execution
type LoopEvent struct {
	Type       LoopEventType `json:"type"`
	Content    string        `json:"content,omitempty"`
	ToolName   string        `json:"toolName,omitempty"`
	ToolArgs   string        `json:"toolArgs,omitempty"`
	ToolResult string        `json:"toolResult,omitempty"`
	ToolError  bool          `json:"toolError,omitempty"`
	ToolDur    time.Duration `json:"toolDur,omitempty"`
	Provider   string        `json:"provider,omitempty"`
	Model      string        `json:"model,omitempty"`
	InputTok   int           `json:"inputTok,omitempty"`
	OutputTok  int           `json:"outputTok,omitempty"`
	Cost       float64       `json:"cost,omitempty"`
	Err        error         `json:"err,omitempty"`
}

// LoopEventListener receives agent loop events
type LoopEventListener func(event LoopEvent)

// ParsedToolCall is a tool call extracted from LLM output
type ParsedToolCall struct {
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args"`
}

// ToolResult is the result of executing a tool
type ToolResult struct {
	Name   string        `json:"name"`
	Result string        `json:"result"`
	Error  bool          `json:"error"`
	Dur    time.Duration `json:"dur"`
}

// AgentLoopConfig configures a new agent loop
type AgentLoopConfig struct {
	Provider     ai.Provider
	ProviderName string
	Model        string
	WorkingDir   string
	Registry     *tools.Registry
	MaxTurns     int
	// F12 timeouts. Zero resolves from the environment
	// (HH_TOOL_TIMEOUT_SECONDS / HH_STREAM_INACTIVITY_SECONDS) or the
	// built-in defaults (600s / 300s) in NewAgentLoop.
	ToolTimeout             time.Duration
	StreamInactivityTimeout time.Duration
}

// AgentLoop is a provider-agnostic agent loop with tool calling
type AgentLoop struct {
	mu           sync.RWMutex
	provider     ai.Provider
	providerName string
	modelName    string
	messages     []ai.Message
	registry     *tools.Registry
	toolCache    *cache.Cache
	hyperAdapter *adapters.HyperCodeAdapter
	listeners    []LoopEventListener
	maxTurns     int
	toolTimeout      time.Duration
	streamInactivity time.Duration
	f12Err           atomic.Value // first F12 timeout message (string), if any
	totalInTok   int
	totalOutTok  int
	totalCost    float64
	aborted      bool
	workingDir   string
	kb           *memory.KnowledgeBase
}

// NewAgentLoop creates a new universal agent loop
func NewAgentLoop(cfg AgentLoopConfig) *AgentLoop {
	if cfg.MaxTurns == 0 {
		cfg.MaxTurns = 50
	}
	if cfg.WorkingDir == "" {
		cfg.WorkingDir, _ = os.Getwd()
	}
	registry := cfg.Registry
	if registry == nil {
		registry = tools.NewRegistry()
	}
	hyperAdapter := adapters.NewHyperCodeAdapter(cfg.WorkingDir)
	kb, _ := memory.NewKnowledgeBase("")
	systemPrompt := buildUniversalSystemPrompt(cfg.WorkingDir, hyperAdapter)
	toolTimeout := resolveTimeout(cfg.ToolTimeout, "HH_TOOL_TIMEOUT_SECONDS", 600*time.Second)
	streamInactivity := resolveTimeout(cfg.StreamInactivityTimeout, "HH_STREAM_INACTIVITY_SECONDS", 300*time.Second)
	return &AgentLoop{
		provider:     cfg.Provider,
		providerName: cfg.ProviderName,
		modelName:    cfg.Model,
		registry:     registry,
		toolCache:    cache.New(cache.CacheOptions{MaxSize: 1000, DefaultTTL: 300000}),
		hyperAdapter: hyperAdapter,
		maxTurns:     cfg.MaxTurns,
		toolTimeout:      toolTimeout,
		streamInactivity: streamInactivity,
		workingDir:   cfg.WorkingDir,
		kb:           kb,
		messages:     []ai.Message{{Role: "system", Content: systemPrompt}},
	}
}

// OnEvent registers an event listener
func (l *AgentLoop) OnEvent(listener LoopEventListener) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.listeners = append(l.listeners, listener)
}

// History returns the conversation messages after the system prompt.
// Used by headless session persistence (cmd/pipe --session): the system
// prompt is rebuilt fresh by NewAgentLoop on every process start, so it
// is never part of the stored history.
func (l *AgentLoop) History() []ai.Message {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if len(l.messages) <= 1 {
		return nil
	}
	out := make([]ai.Message, len(l.messages)-1)
	copy(out, l.messages[1:])
	return out
}

// LoadHistory replaces the conversation with a previously stored
// history (see History). The freshly built system prompt is kept.
func (l *AgentLoop) LoadHistory(msgs []ai.Message) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.messages) == 0 {
		l.messages = []ai.Message{{Role: "system", Content: ""}}
	}
	l.messages = append(l.messages[:1], msgs...)
}

// Totals returns cumulative token usage for this loop.
func (l *AgentLoop) Totals() (in, out int, cost float64) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.totalInTok, l.totalOutTok, l.totalCost
}

func (l *AgentLoop) emit(event LoopEvent) {
	l.mu.RLock()
	listeners := l.listeners
	l.mu.RUnlock()
	for _, fn := range listeners {
		fn(event)
	}
}

// CreateProvider creates a provider by name using the appropriate API key from env
func CreateProvider(providerName string) (ai.Provider, string, string, error) {
	type c struct {
		pName, dModel string
		envVars       []string
		factory       func(string) ai.Provider
	}
	providers := []c{
		{"anthropic", "claude-sonnet-4-20250514", []string{"ANTHROPIC_API_KEY", "CLAUDE_API_KEY"}, func(k string) ai.Provider { return &ai.AnthropicProvider{APIKey: k} }},
		{"openai", "gpt-4o", []string{"OPENAI_API_KEY"}, func(k string) ai.Provider { return &ai.OpenAIProvider{APIKey: k} }},
		{"google", "gemini-2.5-flash", []string{"GOOGLE_API_KEY", "GEMINI_API_KEY"}, func(k string) ai.Provider { return &ai.GeminiProvider{APIKey: k} }},
		{"deepseek", "deepseek-chat", []string{"DEEPSEEK_API_KEY"}, func(k string) ai.Provider { return &ai.DeepSeekProvider{APIKey: k} }},
		{"openrouter", "anthropic/claude-3.5-sonnet", []string{"OPENROUTER_API_KEY"}, func(k string) ai.Provider { return &ai.OpenRouterProvider{APIKey: k} }},
		{"xiaomi", "mimo-v2.6-pro-ultraspeed", []string{"XIAOMI_API_KEY", "MIMO_API_KEY"}, func(k string) ai.Provider { return &ai.XiaomiProvider{APIKey: k, BaseURL: xiaomiBaseFromEnv()} }},
		{"ollama", "llama3:8b", []string{}, func(_ string) ai.Provider { return &ai.OllamaProvider{} }},
		{"lmstudio", "local-model", []string{}, func(_ string) ai.Provider { return &ai.LMStudioProvider{} }},
	}
	for _, p := range providers {
		if p.pName == providerName {
			for _, env := range p.envVars {
				if key := os.Getenv(env); key != "" {
					return p.factory(key), p.pName, p.dModel, nil
				}
			}
			// For local providers (ollama, lmstudio), no key needed
			if len(p.envVars) == 0 {
				return p.factory(""), p.pName, p.dModel, nil
			}
			return nil, "", "", fmt.Errorf("no API key for %s (set %s)", providerName, strings.Join(p.envVars, " or "))
		}
	}
	return nil, "", "", fmt.Errorf("unknown provider: %s", providerName)
}

// openAIFromEnv builds the OpenAI provider, honoring OPENAI_BASE_URL so any
// OpenAI-compatible endpoint (e.g. a local LiteLLM gateway) can be used.
// OPENAI_BASE_URL may be given as a base (http://host:4000/v1) or as a full
// chat-completions URL; OPENAI_MODEL overrides the default model.
func openAIFromEnv(k string) ai.Provider {
	base := os.Getenv("OPENAI_BASE_URL")
	if base != "" && !strings.HasSuffix(base, "/chat/completions") {
		base = strings.TrimSuffix(base, "/") + "/chat/completions"
	}
	return &ai.OpenAIProvider{APIKey: k, BaseURL: base}
}

// ResolveProvider creates a provider based on environment variables
func ResolveProvider() (ai.Provider, string, string, error) {
	type c struct {
		envVar, pName, dModel string
		factory               func(string) ai.Provider
	}
	for _, c := range []c{
		{"ANTHROPIC_API_KEY", "anthropic", "claude-sonnet-4-20250514", func(k string) ai.Provider { return &ai.AnthropicProvider{APIKey: k} }},
		{"CLAUDE_API_KEY", "anthropic", "claude-sonnet-4-20250514", func(k string) ai.Provider { return &ai.AnthropicProvider{APIKey: k} }},
		{"GOOGLE_API_KEY", "google", "gemini-2.5-flash", func(k string) ai.Provider { return &ai.GeminiProvider{APIKey: k} }},
		{"GEMINI_API_KEY", "google", "gemini-2.5-flash", func(k string) ai.Provider { return &ai.GeminiProvider{APIKey: k} }},
		{"OPENAI_API_KEY", "openai", "gpt-4o", func(k string) ai.Provider { return openAIFromEnv(k) }},
		{"DEEPSEEK_API_KEY", "deepseek", "deepseek-chat", func(k string) ai.Provider { return &ai.DeepSeekProvider{APIKey: k} }},
		{"OPENROUTER_API_KEY", "openrouter", "anthropic/claude-3.5-sonnet", func(k string) ai.Provider { return &ai.OpenRouterProvider{APIKey: k} }},
		{"XIAOMI_API_KEY", "xiaomi", "mimo-v2.6-pro-ultraspeed", func(k string) ai.Provider { return &ai.XiaomiProvider{APIKey: k, BaseURL: xiaomiBaseFromEnv()} }},
		{"MIMO_API_KEY", "xiaomi", "mimo-v2.6-pro-ultraspeed", func(k string) ai.Provider { return &ai.XiaomiProvider{APIKey: k, BaseURL: xiaomiBaseFromEnv()} }},
	} {
		if key := os.Getenv(c.envVar); key != "" {
			m := c.dModel
		if c.pName == "openai" {
			if om := os.Getenv("OPENAI_MODEL"); om != "" {
				m = om
			}
		}
		return c.factory(key), c.pName, m, nil
		}
	}
	return nil, "", "", fmt.Errorf("no LLM provider configured")
}

// Run executes the agent loop with the given user input
func (l *AgentLoop) Run(ctx context.Context, input string) (string, error) {
	l.mu.Lock()
	l.aborted = false
	l.mu.Unlock()

	l.messages = append(l.messages, ai.Message{Role: "user", Content: input})
	var finalContent string

	for turn := 0; turn < l.maxTurns; turn++ {
		if l.aborted {
			l.emit(LoopEvent{Type: LoopEventComplete, Content: finalContent})
			return finalContent, nil
		}
		select {
		case <-ctx.Done():
			return finalContent, ctx.Err()
		default:
		}

		l.emit(LoopEvent{Type: LoopEventMessageStart, Provider: l.providerName, Model: l.modelName})

		// Try streaming first (allows real-time TUI updates)
		var contentBuilder strings.Builder
		var streamingResp *ai.LLMResponse
		var streamErr error

		// F12: stream inactivity deadline. If the provider opens a stream
		// and then goes silent (dead connection, hung upstream), StreamChat
		// would block forever; the watchdog cancels the stream context
		// after streamInactivity with no chunk, and Run ends the turn with
		// a recorded error so the supervisor can rotate.
		streamCtx, streamCancel := context.WithCancel(ctx)
		var lastActivity atomic.Int64
		lastActivity.Store(time.Now().UnixNano())
		streamDone := make(chan struct{})
		go func() {
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-streamDone:
					return
				case <-ticker.C:
					if l.streamInactivity > 0 && time.Since(time.Unix(0, lastActivity.Load())) > l.streamInactivity {
						l.f12Store(fmt.Sprintf("F12: stream inactivity deadline exceeded (no data for %s); turn ended, session persisted, supervisor will rotate", l.streamInactivity))
						streamCancel()
						return
					}
				}
			}
		}()
		streamingResp, streamErr = l.provider.StreamChat(streamCtx, l.modelName, l.messages, func(chunk string) error {
			lastActivity.Store(time.Now().UnixNano())
			// emit() takes l.mu.RLock itself; wrapping it in l.mu.Lock() here
			// self-deadlocks (RWMutex is not reentrant) on the first chunk.
			l.emit(LoopEvent{
				Type:    LoopEventMessageDelta,
				Content: chunk,
			})
			return nil
		})
		close(streamDone)
		streamCancel()
		if msg := l.f12Take(); msg != "" {
			l.emit(LoopEvent{Type: LoopEventError, Err: fmt.Errorf("%s", msg)})
			return finalContent, fmt.Errorf("%s", msg)
		}

		if streamErr == nil && streamingResp != nil {
			// Streaming succeeded
			content := streamingResp.Content
			l.totalInTok += streamingResp.Usage.InputTokens
			l.totalOutTok += streamingResp.Usage.OutputTokens
			l.totalCost += estimateCost(l.providerName, l.modelName, streamingResp.Usage.InputTokens, streamingResp.Usage.OutputTokens)

			l.emit(LoopEvent{
				Type:      LoopEventMessageEnd,
				Content:   content,
				Provider:  streamingResp.Provider,
				Model:     streamingResp.Model,
				InputTok:  streamingResp.Usage.InputTokens,
				OutputTok: streamingResp.Usage.OutputTokens,
				Cost:      l.totalCost,
			})

			l.messages = append(l.messages, ai.Message{Role: "assistant", Content: content})

			toolCalls := parseToolCalls(content)
			if len(toolCalls) == 0 {
				finalContent = content
				break
			}

			toolResults := l.executeToolCalls(ctx, toolCalls)
			if msg := l.f12Take(); msg != "" {
				l.emit(LoopEvent{Type: LoopEventError, Err: fmt.Errorf("%s", msg)})
				return finalContent, fmt.Errorf("%s", msg)
			}
			var rp []string
			for _, tr := range toolResults {
				rp = append(rp, fmt.Sprintf("Tool: %s\nResult: %s", tr.Name, tr.Result))
			}
			l.messages = append(l.messages, ai.Message{Role: "user", Content: strings.Join(rp, "\n\n")})
			finalContent = content
		} else if contentBuilder.Len() > 0 {
			// Partial streaming content available
			content := contentBuilder.String()
			l.emit(LoopEvent{
				Type:    LoopEventMessageEnd,
				Content: content,
			})
			l.messages = append(l.messages, ai.Message{Role: "assistant", Content: content})
			finalContent = content
			break
		} else {
			// Streaming not available (e.g. Anthropic, Gemini not yet streaming) — fall back to blocking GenerateText
			if streamErr != nil {
				// Only emit error if streaming truly failed (not "not supported")
				if !strings.Contains(streamErr.Error(), "not implemented") &&
					!strings.Contains(streamErr.Error(), "not supported") {
					l.emit(LoopEvent{Type: LoopEventError, Err: streamErr})
				}
			}

			// F12: no-response deadline for the non-streaming fallback -
			// a provider that never answers must not hang the cycle.
			type genResult struct {
				resp *ai.LLMResponse
				err  error
			}
			genCh := make(chan genResult, 1)
			go func() {
				r, e := l.provider.GenerateText(ctx, l.modelName, l.messages)
				genCh <- genResult{r, e}
			}()
			var resp *ai.LLMResponse
			var err error
			if l.streamInactivity > 0 {
				select {
				case gr := <-genCh:
					resp, err = gr.resp, gr.err
				case <-time.After(l.streamInactivity):
					msg := fmt.Sprintf("F12: provider produced no response within %s (no-response deadline); turn ended, session persisted, supervisor will rotate", l.streamInactivity)
					l.emit(LoopEvent{Type: LoopEventError, Err: fmt.Errorf("%s", msg)})
					return finalContent, fmt.Errorf("%s", msg)
				case <-ctx.Done():
					return finalContent, ctx.Err()
				}
			} else {
				gr := <-genCh
				resp, err = gr.resp, gr.err
			}
			if err != nil {
				l.emit(LoopEvent{Type: LoopEventError, Err: err})
				return finalContent, fmt.Errorf("LLM: %w", err)
			}

			l.totalInTok += resp.Usage.InputTokens
			l.totalOutTok += resp.Usage.OutputTokens
			l.totalCost += estimateCost(l.providerName, l.modelName, resp.Usage.InputTokens, resp.Usage.OutputTokens)

			l.emit(LoopEvent{
				Type:      LoopEventMessageEnd,
				Content:   resp.Content,
				Provider:  resp.Provider,
				Model:     resp.Model,
				InputTok:  resp.Usage.InputTokens,
				OutputTok: resp.Usage.OutputTokens,
				Cost:      l.totalCost,
			})

			l.messages = append(l.messages, ai.Message{Role: "assistant", Content: resp.Content})

			toolCalls := parseToolCalls(resp.Content)
			if len(toolCalls) == 0 {
				finalContent = resp.Content
				break
			}

			toolResults := l.executeToolCalls(ctx, toolCalls)
			if msg := l.f12Take(); msg != "" {
				l.emit(LoopEvent{Type: LoopEventError, Err: fmt.Errorf("%s", msg)})
				return finalContent, fmt.Errorf("%s", msg)
			}
			var rp []string
			for _, tr := range toolResults {
				rp = append(rp, fmt.Sprintf("Tool: %s\nResult: %s", tr.Name, tr.Result))
			}
			l.messages = append(l.messages, ai.Message{Role: "user", Content: strings.Join(rp, "\n\n")})
			finalContent = resp.Content
		}
	}

	l.emit(LoopEvent{Type: LoopEventComplete, Content: finalContent})
	return finalContent, nil
}

// Abort signals the loop to stop
func (l *AgentLoop) Abort() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.aborted = true
}

// Stats returns usage statistics
func (l *AgentLoop) Stats() (int, int, float64) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.totalInTok, l.totalOutTok, l.totalCost
}

// ListAvailableTools returns the names of all registered tools
func (l *AgentLoop) ListAvailableTools() []string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	names := make([]string, 0, len(l.registry.Tools))
	for _, t := range l.registry.Tools {
		names = append(names, t.Name)
	}
	return names
}

// Messages returns a copy of the conversation history
func (l *AgentLoop) Messages() []ai.Message {
	l.mu.RLock()
	defer l.mu.RUnlock()
	cp := make([]ai.Message, len(l.messages))
	copy(cp, l.messages)
	return cp
}

// parseToolCalls extracts tool calls from LLM text output
// Supports XML-style tags around JSON tool call specifications
func parseToolCalls(content string) []ParsedToolCall {
	var calls []ParsedToolCall
	// Tool calls are wrapped in special tags (built at runtime to avoid parsing issues)
	opentag := string([]byte{60}) + "tool_call" + string([]byte{62})
	closetag := string([]byte{60}) + "/tool_call" + string([]byte{62})
	idx := 0
	for {
		start := strings.Index(content[idx:], opentag)
		if start == -1 {
			break
		}
		start += idx + len(opentag)
		end := strings.Index(content[start:], closetag)
		if end == -1 {
			break
		}
		callJSON := strings.TrimSpace(content[start : start+end])
		idx = start + end + len(closetag)
		var call struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}
		if err := json.Unmarshal([]byte(callJSON), &call); err == nil && call.Name != "" {
			calls = append(calls, ParsedToolCall{Name: call.Name, Args: call.Arguments})
		} else if fc := parseFunctionDialect(callJSON); fc != nil {
			// Many models emit the function/parameter XML dialect instead of
			// the JSON body; accept it rather than dropping the call.
			calls = append(calls, *fc)
		}
	}
	return calls
}

// xiaomiBaseFromEnv resolves the MiMo endpoint for the native Xiaomi
// provider: XIAOMI_BASE_URL / MIMO_BASE_URL may hold a base URL or a full
// chat-completions URL; empty keeps the provider default. The current
// Token Plan lives on token-plan-sgp, not the legacy api.xiaomi.com host.
func xiaomiBaseFromEnv() string {
	base := os.Getenv("XIAOMI_BASE_URL")
	if base == "" {
		base = os.Getenv("MIMO_BASE_URL")
	}
	if base == "" {
		return ""
	}
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	return base + "/chat/completions"
}

// parseFunctionDialect parses the <function=name><parameter=k>v</parameter>
// dialect (also <function name="name">) that several model families emit
// inside tool_call tags when they do not follow the JSON body format.
func parseFunctionDialect(body string) *ParsedToolCall {
	name := ""
	if m := regexp.MustCompile(`<function=([A-Za-z0-9_\-]+)>`).FindStringSubmatch(body); m != nil {
		name = m[1]
	} else if m := regexp.MustCompile(`<function name="([^"]+)">`).FindStringSubmatch(body); m != nil {
		name = m[1]
	}
	if name == "" {
		return nil
	}
	args := map[string]interface{}{}
	paramRe := regexp.MustCompile(`(?s)<parameter=([^>]+)>(.*?)</parameter>`)
	for _, m := range paramRe.FindAllStringSubmatch(body, -1) {
		key := strings.TrimSpace(m[1])
		val := strings.TrimSpace(m[2])
		var asJSON interface{}
		if err := json.Unmarshal([]byte(val), &asJSON); err == nil {
			args[key] = asJSON
		} else {
			args[key] = val
		}
	}
	paramRe2 := regexp.MustCompile(`(?s)<parameter name="([^"]+)">(.*?)</parameter>`)
	for _, m := range paramRe2.FindAllStringSubmatch(body, -1) {
		key := strings.TrimSpace(m[1])
		val := strings.TrimSpace(m[2])
		var asJSON interface{}
		if err := json.Unmarshal([]byte(val), &asJSON); err == nil {
			args[key] = asJSON
		} else {
			args[key] = val
		}
	}
	// A nested "arguments" object is merged up one level.
	if nested, ok := args["arguments"].(map[string]interface{}); ok {
		delete(args, "arguments")
		for k, v := range nested {
			args[k] = v
		}
	}
	return &ParsedToolCall{Name: name, Args: args}
}

// executeToolCalls runs tool calls in parallel using goroutines
func (l *AgentLoop) executeToolCalls(ctx context.Context, calls []ParsedToolCall) []ToolResult {
	results := make([]ToolResult, len(calls))
	var wg sync.WaitGroup
	for i, call := range calls {
		wg.Add(1)
		go func(idx int, tc ParsedToolCall) {
			defer wg.Done()
			l.emit(LoopEvent{Type: LoopEventToolCallStart, ToolName: tc.Name, ToolArgs: formatArgs(tc.Args)})
			start := time.Now()
			result, isErr := l.executeTool(ctx, tc)
			dur := time.Since(start)
			results[idx] = ToolResult{Name: tc.Name, Result: result, Error: isErr, Dur: dur}
			l.emit(LoopEvent{Type: LoopEventToolCallEnd, ToolName: tc.Name, ToolResult: result, ToolError: isErr, ToolDur: dur})
		}(i, call)
	}
	wg.Wait()
	return results
}

// executeTool runs a single tool with caching for read-only tools
func (l *AgentLoop) executeTool(ctx context.Context, call ParsedToolCall) (string, bool) {
	readOnly := map[string]bool{
		"read": true, "read_file": true, "file_read": true,
		"ls": true, "list_directory": true, "tree": true,
		"grep": true, "find": true, "search": true,
		"websearch": true, "webfetch": true, "memory_search": true,
	}
	if readOnly[call.Name] && l.toolCache != nil {
		cacheKey := call.Name + ":" + formatArgs(call.Args)
		if cached, ok := l.toolCache.Get(cacheKey); ok {
			if s, ok := cached.(string); ok {
				return s, false
			}
		}
	}
	tool, ok := l.registry.Find(call.Name)
	if !ok {
		return fmt.Sprintf("Unknown tool: %s", call.Name), true
	}
	if p, ok := call.Args["path"].(string); ok {
		if !l.isPathAllowed(p) {
			return "Access denied: path outside working dir", true
		}
	}
	out, err, timedOut := callWithDeadline(l.toolTimeout, func() (string, error) { return tool.Execute(call.Args) })
	if timedOut {
		msg := fmt.Sprintf("F12: tool %s timed out after %s; turn ended, session persisted, supervisor will rotate", call.Name, l.toolTimeout)
		l.f12Store(msg)
		return fmt.Sprintf("Error: tool %s timed out after %s (F12 per-tool-call timeout)", call.Name, l.toolTimeout), true
	}
	if err != nil {
		if out != "" {
			return out, true
		}
		return fmt.Sprintf("Error: %v", err), true
	}
	if readOnly[call.Name] && l.toolCache != nil {
		l.toolCache.Set(call.Name+":"+formatArgs(call.Args), out, 5*time.Minute)
	}
	return out, false
}

// isPathAllowed checks if a path is within the working directory
func (l *AgentLoop) isPathAllowed(path string) bool {
	if !strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "\\") && !strings.Contains(path, ":") {
		return true
	}
	return strings.HasPrefix(path, l.workingDir)
}

// buildUniversalSystemPrompt creates the system prompt with tool instructions
func buildUniversalSystemPrompt(workingDir string, adapter *adapters.HyperCodeAdapter) string {
	baseCtx := adapter.BuildSystemContext()
	gitCtx, _ := git.GetAwarenessContext(workingDir)
	if gitCtx != "" {
		baseCtx = baseCtx + "\n\n" + gitCtx
	}
	ot := string([]byte{60}) + "tool_call" + string([]byte{62})
	ct := string([]byte{60}) + "/tool_call" + string([]byte{62})
	return strings.Join([]string{
		"You are HyperCode, a Go-native coding and terminal assistant.",
		"You have access to tools. Invoke them using XML tool_call tags.",
		"To call a tool: " + ot + `{"name":"tool_name","arguments":{}}` + ct,
		"You may call multiple tools. After receiving results, continue reasoning.",
		"Available: read, write, edit, bash, grep, ls, find, tree, glob, websearch, webfetch, memory_search, git_status, git_diff, git_log, mcp",
		"The mcp tool reaches MCP servers configured in ~/.borg/mcp.json. Call it as {\"name\":\"mcp\",\"arguments\":{\"connect\":\"<server>\"}} to connect, {\"search\":\"<query>\"} to find tools, or {\"tool\":\"<tool_name>\",\"arguments\":{...}} to invoke a tool on a connected server.",
		"Rules: Use read before editing. Use edit for precise edits. Verify changes. Report errors honestly.",
		baseCtx,
	}, "\n")
}

// formatArgs serializes tool arguments to JSON
func formatArgs(args map[string]interface{}) string {
	data, _ := json.Marshal(args)
	return string(data)
}

// estimateCost provides rough cost estimates per provider
func estimateCost(provider, model string, inputTok, outputTok int) float64 {
	costs := map[string][2]float64{
		"anthropic": {3.0, 15.0},
		"openai":    {2.5, 10.0},
		"google":    {0.075, 0.3},
		"deepseek":  {0.14, 0.28},
		"openrouter": {3.0, 15.0},
	}
	pc, ok := costs[provider]
	if !ok {
		return 0
	}
	return float64(inputTok)/1e6*pc[0] + float64(outputTok)/1e6*pc[1]
}

// --- F12 (filed 2026-12-29, fixed 2026-12-30): deadlines so a hung tool
// call or a silent stream can never block a cycle indefinitely. On any
// F12 timeout the turn ends with a recorded error; pipe mode persists
// the session and exits nonzero so the supervisor rotates. ---

// callWithDeadline runs fn and reports timedOut if it does not finish
// within d. A non-positive d disables the deadline. A result arriving
// after the deadline is discarded; the abandoned goroutine finishes on
// its own (or dies with the process in pipe mode).
func callWithDeadline(d time.Duration, fn func() (string, error)) (string, error, bool) {
	if d <= 0 {
		out, err := fn()
		return out, err, false
	}
	type res struct {
		out string
		err error
	}
	ch := make(chan res, 1)
	go func() {
		out, err := fn()
		ch <- res{out, err}
	}()
	select {
	case r := <-ch:
		return r.out, r.err, false
	case <-time.After(d):
		return "", nil, true
	}
}

// resolveTimeout picks the config value, then the env var (whole
// seconds), then the default.
func resolveTimeout(cfgVal time.Duration, envName string, def time.Duration) time.Duration {
	if cfgVal > 0 {
		return cfgVal
	}
	if v := os.Getenv(envName); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return def
}

// f12Store records the first F12 timeout message for this loop.
func (l *AgentLoop) f12Store(msg string) {
	l.f12Err.CompareAndSwap(nil, msg)
}

// f12Take returns the recorded F12 timeout message, if any.
func (l *AgentLoop) f12Take() string {
	if v := l.f12Err.Load(); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
