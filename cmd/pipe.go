package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/robertpelloni/hyperharness/agent"
	"github.com/robertpelloni/hyperharness/internal/ai"
	"github.com/robertpelloni/hyperharness/tools"
	"github.com/spf13/cobra"
)

var (
	pipeDir      string
	pipeSession  string
	pipeFresh    bool
	pipeMaxTurns int
)

var pipeCmd = &cobra.Command{
	Use:   "pipe [prompt]",
	Short: "Process a prompt through the LLM (non-interactive)",
	Long: "Send a single prompt to the LLM and print the response. Reads stdin if piped, otherwise uses the argument.\n\nWith --session <file>, conversation history is loaded from the file before the run and saved back after it (atomically), so separate pipe processes continue one conversation - the fleet-loop pattern. --fresh ignores stored history. --dir sets the working directory. Agent events stream to stdout as it works; a one-line summary goes to stderr.",
	Args:  cobra.MinimumNArgs(0),
	Run: func(cmd *cobra.Command, args []string) {
		var prompt string

		// Read from stdin if piped
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
				os.Exit(1)
			}
			prompt = string(data)
		}

		// Append any CLI argument as additional prompt
		if len(args) > 0 {
			if prompt != "" {
				prompt = prompt + "\n\n" + args[0]
			} else {
				prompt = args[0]
			}
		}

		if prompt == "" {
			fmt.Fprintln(os.Stderr, "Error: no prompt provided. Pass a prompt as an argument or pipe to stdin.")
			os.Exit(1)
		}

		if pipeDir != "" {
			if err := os.Chdir(pipeDir); err != nil {
				fmt.Fprintf(os.Stderr, "Error: cannot chdir to %s: %v\n", pipeDir, err)
				os.Exit(1)
			}
		}

		// Try real LLM provider first
		provider, providerName, modelName, err := agent.ResolveProvider()
		if err != nil || provider == nil {
			fmt.Fprintln(os.Stderr, "No LLM API key detected. Set one of:")
			fmt.Fprintln(os.Stderr, "  ANTHROPIC_API_KEY, OPENAI_API_KEY, GEMINI_API_KEY, DEEPSEEK_API_KEY, OPENROUTER_API_KEY")
			os.Exit(1)
		}

		wd, _ := os.Getwd()
		registry := tools.NewRegistry()
		loop := agent.NewAgentLoop(agent.AgentLoopConfig{
			Provider:     provider,
			ProviderName: providerName,
			Model:        modelName,
			WorkingDir:   wd,
			Registry:     registry,
			MaxTurns:     pipeMaxTurns,
		})

		// Session persistence: load prior conversation (F7).
		if pipeSession != "" && !pipeFresh {
			if data, err := os.ReadFile(pipeSession); err == nil && len(data) > 0 {
				var msgs []ai.Message
				if err := json.Unmarshal(data, &msgs); err == nil {
					if len(msgs) > 0 {
						loop.LoadHistory(msgs)
						fmt.Fprintf(os.Stderr, "[hh pipe] session loaded: %s (%d messages)\n", pipeSession, len(msgs))
					}
				} else {
					fmt.Fprintf(os.Stderr, "[hh pipe] session file unreadable (%v) - starting fresh\n", err)
				}
			}
		}

		// Stream agent events to stdout so supervisors see live progress.
		streamed := false
		loop.OnEvent(func(e agent.LoopEvent) {
			switch e.Type {
			case agent.LoopEventMessageDelta:
				fmt.Print(e.Content)
				streamed = true
			case agent.LoopEventToolCallStart:
				fmt.Printf("\n[tool] %s %s\n", e.ToolName, truncateStr(e.ToolArgs, 200))
				streamed = true
			case agent.LoopEventToolCallEnd:
				fmt.Printf("[tool done] %s (%s)\n", e.ToolName, e.ToolDur)
			case agent.LoopEventError:
				fmt.Fprintf(os.Stderr, "[hh pipe] error event: %v\n", e.Err)
			}
		})

		result, runErr := loop.Run(context.Background(), prompt)

		// Save session even on error: completed turns are real history.
		if pipeSession != "" {
			if msgs := loop.History(); msgs != nil {
				if data, err := json.Marshal(msgs); err == nil {
					if dir := filepath.Dir(pipeSession); dir != "" {
						_ = os.MkdirAll(dir, 0o755)
					}
					tmp := pipeSession + ".tmp"
					if err := os.WriteFile(tmp, data, 0o644); err == nil {
						_ = os.Rename(tmp, pipeSession)
					}
				}
			}
		}

		if runErr != nil {
			fmt.Fprintf(os.Stderr, "LLM error: %v\n", runErr)
			os.Exit(1)
		}

		inTok, outTok, _ := loop.Totals()
		if !streamed {
			fmt.Println(result)
		}
		fmt.Fprintf(os.Stderr, "[hh pipe] done: tokens in=%d out=%d history=%d messages\n", inTok, outTok, len(loop.History()))
	},
}

func truncateStr(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func init() {
	pipeCmd.Flags().StringVar(&pipeDir, "dir", "", "working directory for the run")
	pipeCmd.Flags().StringVar(&pipeSession, "session", "", "session file for conversation persistence across runs")
	pipeCmd.Flags().BoolVar(&pipeFresh, "fresh", false, "ignore stored session history (start a new conversation)")
	pipeCmd.Flags().IntVar(&pipeMaxTurns, "max-turns", 0, "max agent turns (0 = built-in default)")
	rootCmd.AddCommand(pipeCmd)
}
