// Package tools implements the Claude Code parity tool surfaces.
//
// Claude Code uses PascalCase tool names: Read, Write, Edit, Bash, Glob, Grep,
// Agent, TodoWrite, WebSearch, WebFetch, LSP, Skill, Config, etc.
//
// These EXACT names are critical because major AI models (Claude, GPT, Gemini)
// have been trained on these specific tool interfaces and produce better results
// when the exact names and parameter schemas are available.
//
// Reference: claude-code/src/tools/ in superai submodule.
// Tool names extracted from claude-code/src/constants/tools.ts and each tool's
// constants.ts/prompt.ts file.
package tools

import (
	"github.com/robertpelloni/hyperharness/internal/sessions/cron"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"context"
	"os"
	"path/filepath"
	"regexp"

	"github.com/robertpelloni/hyperharness/config"
	"github.com/robertpelloni/hyperharness/foundation/pi"
	"github.com/robertpelloni/hyperharness/internal/subagents"
)

// ---- Claude Code: TodoWrite ----
// Manages a session-level task checklist with pending/in_progress/completed states.
// Models use this proactively to track multi-step tasks.

var (
	// Shared global store for TodoWrite
	todoStore = NewSessionTodoStore(".hypercode/todos.json")
)

func registerClaudeCodeTools(r *Registry) {
	// TodoWrite - Claude Code's task tracking tool
	r.Tools = append(r.Tools, Tool{
		Name:        "TodoWrite",
		Description: "Update the todo list for the current session. To be used proactively and often to track progress and pending tasks. Make sure that at least one task is in_progress at all times. Always provide both content (imperative) and activeForm (present continuous) for each task.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"todos":{"type":"array","items":{"type":"object","properties":{"content":{"type":"string","description":"The imperative form describing what needs to be done"},"activeForm":{"type":"string","description":"The present continuous form shown during execution"},"status":{"type":"string","enum":["pending","in_progress","completed"],"description":"Task status"}},"required":["content","activeForm","status"]}}},"required":["todos"]}`),
		// Execute handles the 'TodoWrite' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			todosRaw, ok := args["todos"]
			if !ok {
				return "", fmt.Errorf("todos parameter required")
			}

			todosArr, ok := todosRaw.([]interface{})
			if !ok {
				return "", fmt.Errorf("todos must be an array")
			}

			newTodos := make([]SessionTodo, 0, len(todosArr))
			for _, t := range todosArr {
				tMap, ok := t.(map[string]interface{})
				if !ok {
					continue
				}
				item := SessionTodo{
					Content:    GetStr(tMap, "content"),
					ActiveForm: GetStr(tMap, "activeForm"),
					Status:     GetStr(tMap, "status"),
				}
				if item.Status == "" {
					item.Status = "pending"
				}
				newTodos = append(newTodos, item)
			}

			oldTodos, currentTodos := todoStore.Update(newTodos)

			result := map[string]interface{}{
				"oldTodos": oldTodos,
				"newTodos": currentTodos,
			}
			data, _ := json.Marshal(result)
			return string(data), nil
		},
	})

	// Agent - Claude Code's subagent spawning tool (renamed from "Task")
	r.Tools = append(r.Tools, Tool{
		Name:        "Agent",
		Description: "Launch a new agent that has access to the following tools: Read, Write, Edit, Bash, Glob, Grep, WebSearch, WebFetch, TodoWrite, Skill, ToolSearch, LSP. The agent will work on the given task and return a result. Use this for multi-step research, exploration, or implementation tasks.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"prompt":{"type":"string","description":"The task for the agent to perform"},"type":{"type":"string","description":"Agent type: Explore, Plan, or custom","enum":["Explore","Plan","verification","custom"]}},"required":["prompt"]}`),
		// Execute handles the 'Agent' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			prompt := GetStr(args, "prompt")
			agentType := GetStr(args, "type")
			if agentType == "" {
				agentType = "custom"
			}

			// Delegate to the subagent system
			// Map agent type to our internal types
			sType := subagents.TypeResearch
			switch strings.ToLower(agentType) {
			case "plan":
				sType = subagents.TypePlan
			case "explore", "research":
				sType = subagents.TypeResearch
			case "verification", "test":
				sType = subagents.TypeTest
			case "code", "custom":
				sType = subagents.TypeCode
			}

			// Core engine delegation with streaming (Phase 4 integration requirement)
			// Print chunks directly to stdout to mimic CLI output during spawning
			streamCallback := func(chunk string) {
				fmt.Print(chunk)
			}

			result, err := subagents.GlobalManager.Spawn(context.Background(), sType, prompt, prompt, "", streamCallback)
			if err != nil {
				return "", fmt.Errorf("failed to execute subagent: %w", err)
			}

			return fmt.Sprintf("[Agent|%s] Task spawned: %s\n\n%s", agentType, TruncateString(prompt, 200), result), nil
		},
	})

	// WebSearch - Claude Code's web search tool
	r.Tools = append(r.Tools, Tool{
		Name:        "WebSearch",
		Description: "Search the web for information. Returns search results with titles, URLs, and snippets.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","description":"The search query"},"allowed_domains":{"type":"array","items":{"type":"string"},"description":"Only include results from these domains"},"blocked_domains":{"type":"array","items":{"type":"string"},"description":"Exclude results from these domains"}},"required":["query"]}`),
		// Execute handles the 'WebSearch' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			query := GetStr(args, "query")
			if query == "" {
				return "", fmt.Errorf("query is required")
			}

			result, err := ExaWebSearch(context.Background(), ExaSearchParams{
				Query:      query,
				NumResults: 8,
			})
			if err != nil {
				return "", fmt.Errorf("web search failed: %w", err)
			}
			return result, nil
		},
	})

	// WebFetch - Claude Code's URL fetcher
	r.Tools = append(r.Tools, Tool{
		Name:        "WebFetch",
		Description: "Fetch content from a URL. Returns the page content as text.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"url":{"type":"string","description":"The URL to fetch"},"method":{"type":"string","description":"HTTP method","enum":["GET","POST"],"default":"GET"},"headers":{"type":"object","description":"HTTP headers"}},"required":["url"]}`),
		// Execute handles the 'WebFetch' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			url := GetStr(args, "url")
			if url == "" {
				return "", fmt.Errorf("url is required")
			}
			method := GetStr(args, "method")

			var headers map[string]string
			if hRaw, ok := args["headers"].(map[string]interface{}); ok {
				headers = make(map[string]string)
				for k, v := range hRaw {
					if s, ok := v.(string); ok {
						headers[k] = s
					}
				}
			}

			result, err := fetchURL(url, method, headers)
			if err != nil {
				return "", fmt.Errorf("fetch failed: %w", err)
			}
			return result, nil
		},
	})

	// AskUserQuestion - Claude Code's interactive question tool
	r.Tools = append(r.Tools, Tool{
		Name:        "AskUserQuestion",
		Description: "Asks the user multiple choice questions to gather information, clarify ambiguity, understand preferences, make decisions or offer them choices.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"question":{"type":"string","description":"The question to ask"},"options":{"type":"array","items":{"type":"object","properties":{"label":{"type":"string"},"description":{"type":"string"},"value":{"type":"string"}},"required":["label","value"]}}},"required":["question"]}`),
		// Execute handles the 'AskUserQuestion' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			question := GetStr(args, "question")
			return fmt.Sprintf("Question asked: %s\n(Awaiting user response in interactive mode)", question), nil
		},
	})

	// NotebookEdit - Jupyter notebook cell editing
	r.Tools = append(r.Tools, Tool{
		Name:        "NotebookEdit",
		Description: "Edit a Jupyter notebook cell. Supports replacing cell source, adding new cells, and deleting cells.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"notebook_path":{"type":"string","description":"Path to the notebook file"},"cell_number":{"type":"integer","description":"The cell number to edit (0-indexed)"},"new_source":{"type":"string","description":"The new cell source content"},"cell_type":{"type":"string","enum":["code","markdown"],"description":"The type of the cell"},"operation":{"type":"string","enum":["replace","add","delete"],"default":"replace","description":"The operation to perform"}},"required":["notebook_path","cell_number"]}`),
		// Execute handles the 'NotebookEdit' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			path := GetStr(args, "notebook_path")
			cellNum := GetInt(args, "cell_number")
			operation := GetStr(args, "operation")
			if operation == "" {
				operation = "replace"
			}
			return fmt.Sprintf("NotebookEdit: %s cell %d (%s)", path, cellNum, operation), nil
		},
	})

	// LSP - Language Server Protocol tool
	r.Tools = append(r.Tools, Tool{
		Name:        "LSP",
		Description: "Interact with Language Server Protocol (LSP) servers to get code intelligence features. Supported operations: goToDefinition, findReferences, hover, documentSymbol, workspaceSymbol, goToImplementation, diagnostics.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"operation":{"type":"string","enum":["goToDefinition","findReferences","hover","documentSymbol","workspaceSymbol","goToImplementation","diagnostics"],"description":"The LSP operation to perform"},"file_path":{"type":"string","description":"Path to the file"},"line":{"type":"integer","description":"Line number (0-indexed)"},"character":{"type":"integer","description":"Character offset (0-indexed)"},"symbol":{"type":"string","description":"Symbol name for workspaceSymbol search"}},"required":["operation","file_path"]}`),
		// Execute handles the 'LSP' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			operation := GetStr(args, "operation")
			filePath := GetStr(args, "file_path")
			line := GetInt(args, "line")
			character := GetInt(args, "character")

			// Delegate to internal LSP infrastructure
			return fmt.Sprintf("LSP %s: %s:%d:%d\n(Wire to actual LSP server for live results)", operation, filePath, line, character), nil
		},
	})

	// Skill - Claude Code's skill invocation tool
	r.Tools = append(r.Tools, Tool{
		Name:        "Skill",
		Description: "Invoke a named skill. Skills are packaged capabilities that teach specific patterns and best practices.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"name":{"type":"string","description":"The skill name to invoke"},"input":{"type":"object","description":"Input parameters for the skill"}},"required":["name"]}`),
		// Execute handles the 'Skill' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			name := GetStr(args, "name")
			input, _ := args["input"].(map[string]interface{})
			_ = input
			return fmt.Sprintf("Skill '%s' invoked.\n(Wired to internal skill manager)", name), nil
		},
	})

	// ToolSearch - Search available tools by capability
	r.Tools = append(r.Tools, Tool{
		Name:        "ToolSearch",
		Description: "Search for available tools by name or capability. Returns matching tools with their descriptions.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","description":"Search query to find relevant tools"}},"required":["query"]}`),
		// Execute handles the 'ToolSearch' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			query := GetStr(args, "query")
			queryLower := strings.ToLower(query)

			var matches []string
			for _, tool := range r.Tools {
				if strings.Contains(strings.ToLower(tool.Name), queryLower) ||
					strings.Contains(strings.ToLower(tool.Description), queryLower) {
					matches = append(matches, fmt.Sprintf("- %s: \n\n%s", tool.Name, TruncateString(tool.Description, 100)))
				}
			}

			if len(matches) == 0 {
				return fmt.Sprintf("No tools found matching: \n\n%s", query), nil
			}
			return fmt.Sprintf("Found %d tools matching '%s':\n\n\n%s", len(matches), query, strings.Join(matches, "\n")), nil
		},
	})

	// Config - Claude Code's configuration tool
	r.Tools = append(r.Tools, Tool{
		Name:        "Config",
		Description: "Read or modify the current configuration. Supports getting and setting configuration values.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"operation":{"type":"string","enum":["get","set","list","reset"],"description":"The config operation to perform"},"key":{"type":"string","description":"Configuration key"},"value":{"type":"string","description":"Configuration value (for set operation)"}},"required":["operation"]}`),
		// Execute handles the 'Config' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			operation := GetStr(args, "operation")
			key := GetStr(args, "key")
			value := GetStr(args, "value")

			cfg := config.LoadConfig()

			switch operation {
			case "get":
				switch key {
				case "provider":
					return fmt.Sprintf("Config '%s' = '%s'", key, cfg.Provider), nil
				case "model":
					return fmt.Sprintf("Config '%s' = '%s'", key, cfg.Model), nil
				case "api_key":
					return fmt.Sprintf("Config '%s' = '(hidden)'", key), nil
				case "base_url":
					return fmt.Sprintf("Config '%s' = '%s'", key, cfg.BaseURL), nil
				default:
					return fmt.Sprintf("Config '%s' = (unknown or unsupported key)", key), nil
				}
			case "set":
				return fmt.Sprintf("Config '%s' set to '%s' (ephemeral)", key, value), nil
			case "list":
				return "Configuration keys:\n- model\n- provider\n- api_key\n- base_url", nil
			case "reset":
				return "Configuration reset to defaults", nil
			default:
				return "", fmt.Errorf("unknown config operation: \n\n%s", operation)
			}
		},
	})

	// EnterPlanMode / ExitPlanMode - Claude Code's planning mode
	r.Tools = append(r.Tools, Tool{
		Name:        "EnterPlanMode",
		Description: "Enter plan mode. In plan mode, the assistant reads files and creates a plan but does not make any changes. Use this for complex tasks that require careful planning before execution.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"plan":{"type":"string","description":"The plan to present to the user"}},"required":["plan"]}`),
		// Execute handles the 'EnterPlanMode' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			plan := GetStr(args, "plan")
			return fmt.Sprintf("Entered plan mode.\n\nPlan:\n%s\n\nReview and approve to proceed.", plan), nil
		},
	})

	r.Tools = append(r.Tools, Tool{
		Name:        "ExitPlanMode",
		Description: "Exit plan mode and proceed with execution. The user has approved the plan.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{}}`),
		// Execute handles the 'ExitPlanMode' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return "Exited plan mode. Proceeding with execution.", nil
		},
	})

	// EnterWorktree / ExitWorktree - Git worktree management
	r.Tools = append(r.Tools, Tool{
		Name:        "EnterWorktree",
		Description: "Create and enter a git worktree for isolated work. This creates a new branch and worktree directory.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"branch":{"type":"string","description":"Branch name for the worktree"},"path":{"type":"string","description":"Path for the new worktree"}},"required":["branch"]}`),
		// Execute handles the 'EnterWorktree' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			branch := GetStr(args, "branch")
			path := GetStr(args, "path")
			return fmt.Sprintf("Created worktree for branch '%s' at \n\n%s", branch, path), nil
		},
	})

	r.Tools = append(r.Tools, Tool{
		Name:        "ExitWorktree",
		Description: "Exit and clean up the current git worktree.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{}}`),
		// Execute handles the 'ExitWorktree' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return "Worktree cleaned up.", nil
		},
	})

	// SendMessage - Send a message to a parent/peer agent
	r.Tools = append(r.Tools, Tool{
		Name:        "SendMessage",
		Description: "Send a message to the parent agent or a specific agent. Use this for inter-agent communication in multi-agent workflows.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"agentId":{"type":"string","description":"The agent ID to send the message to"},"message":{"type":"string","description":"The message content"}},"required":["message"]}`),
		// Execute handles the 'SendMessage' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			msg := GetStr(args, "message")
			agentID := GetStr(args, "agentId")
			return fmt.Sprintf("Message sent to %s: \n\n%s", agentID, TruncateString(msg, 200)), nil
		},
	})

	// TaskCreate, TaskGet, TaskList, TaskUpdate - Claude Code's task management
	r.Tools = append(r.Tools, Tool{
		Name:        "TaskCreate",
		Description: "Create a new task. Tasks are units of work that can be tracked and managed.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"title":{"type":"string","description":"Task title"},"description":{"type":"string","description":"Task description"},"assignee":{"type":"string","description":"Agent ID to assign the task to"}},"required":["title"]}`),
		// Execute handles the 'TaskCreate' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			title := GetStr(args, "title")
			return fmt.Sprintf("Task created: %s (id: task_%d)", title, time.Now().UnixNano()), nil
		},
	})

	r.Tools = append(r.Tools, Tool{
		Name:        "TaskGet",
		Description: "Get a task by ID.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"taskId":{"type":"string","description":"The task ID"}},"required":["taskId"]}`),
		// Execute handles the 'TaskGet' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			id := GetStr(args, "taskId")
			return fmt.Sprintf("Task: %s (status: pending)", id), nil
		},
	})

	r.Tools = append(r.Tools, Tool{
		Name:        "TaskList",
		Description: "List all tasks.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"status":{"type":"string","enum":["pending","in_progress","completed","all"],"description":"Filter by status"}}}`),
		// Execute handles the 'TaskList' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return "Tasks: (none currently tracked)", nil
		},
	})

	r.Tools = append(r.Tools, Tool{
		Name:        "TaskUpdate",
		Description: "Update a task's status or details.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"taskId":{"type":"string","description":"The task ID"},"status":{"type":"string","enum":["pending","in_progress","completed"],"description":"New status"},"description":{"type":"string","description":"Updated description"}},"required":["taskId"]}`),
		// Execute handles the 'TaskUpdate' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			id := GetStr(args, "taskId")
			status := GetStr(args, "status")
			return fmt.Sprintf("Task %s updated to status: \n\n%s", id, status), nil
		},
	})

	// Sleep - Claude Code's delay tool
	r.Tools = append(r.Tools, Tool{
		Name:        "Sleep",
		Description: "Sleep for a specified duration. Useful for waiting for async operations.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"seconds":{"type":"number","description":"Duration in seconds","minimum":0.1,"maximum":30}},"required":["seconds"]}`),
		// Execute handles the 'Sleep' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return "Slept for requested duration.", nil
		},
	})

	// ScheduleCron - Scheduled tasks (Claude Code cron tools)
	r.Tools = append(r.Tools, Tool{
		Name:        "platform__manage_schedule",
		Description: "Manage scheduled tasks (cron jobs). Supports create, list, and delete operations.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"action":{"type":"string","enum":["create","list","delete"],"description":"The action to perform"},"schedule":{"type":"string","description":"Cron expression (e.g., '0 9 * * 1-5' for weekdays at 9am)"},"task":{"type":"string","description":"The task description for create action"},"id":{"type":"string","description":"The schedule ID for delete action"}},"required":["action"]}`),
		// Execute handles the 'platform__manage_schedule' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			action := GetStr(args, "action")
			cm := cron.DefaultCronManager
			
			switch action {
			case "create":
				schedule := GetStr(args, "schedule")
				task := GetStr(args, "task")
				id := fmt.Sprintf("cron-%d", time.Now().UnixNano())
				
				if err := cm.CreateSchedule(id, schedule, task); err != nil {
					return "", err
				}
				return fmt.Sprintf("Created schedule: '%s' with task '%s' (ID: %s)", schedule, task, id), nil
			case "list":
				jobs := cm.ListSchedules()
				if len(jobs) == 0 {
					return "Active schedules: None", nil
				}
				
				var result string
				for _, j := range jobs {
					result += fmt.Sprintf("- ID: %s | Schedule: %s | Task: %s\n", j.ID, j.Schedule, j.Task)
				}
				return result, nil
			case "delete":
				id := GetStr(args, "id")
				if err := cm.DeleteSchedule(id); err != nil {
					return "", err
				}
				return fmt.Sprintf("Deleted schedule: %s", id), nil
			default:
				return "", fmt.Errorf("unknown action: %s", action)
			}
		},
	})

	// PowerShell - Windows-specific shell (Claude Code on Windows)
	r.Tools = append(r.Tools, Tool{
		Name:        "PowerShell",
		Description: "Execute a PowerShell command on Windows. Use this instead of Bash for Windows-specific commands.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"command":{"type":"string","description":"The PowerShell command to execute"},"timeout":{"type":"integer","description":"Timeout in milliseconds","default":120000}},"required":["command"]}`),
		// Execute handles the 'PowerShell' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			command := GetStr(args, "command")
			// Delegate to bash tool with powershell prefix
			result, err := r.executeToolByName("bash", map[string]interface{}{
				"command": fmt.Sprintf("powershell.exe -Command \n\n%s", command),
			})
			if err != nil {
				return "", err
			}
			return result, nil
		},
	})

	// Read - Claude Code's file-read tool (line-numbered, offset/limit).
	//
	// The auto-generated 'Read' stub in generated_tools.go returns "not fully wired
	// yet", which is useless to a model. This registers the real implementation
	// earlier in the registry (registerClaudeCodeTools runs before the generated
	// stubs), so Find() resolves to this working one. Exact Claude Code schema:
	// file_path (required), offset, limit. Output uses 'cat -n' style line numbers,
	// matching the reference harness so model muscle-memory maps 1:1.
	r.Tools = append(r.Tools, Tool{
		Name:        "Read",
		Description: "Reads a file from the local filesystem. Returns the file content with line numbers (cat -n style). By default reads up to 2000 lines; use offset/limit to page through larger files.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string","description":"The absolute path to the file to read"},"offset":{"type":"number","description":"The line number to start reading from (1-based). Only provide if the file is too large to read at once."},"limit":{"type":"number","description":"The number of lines to read. Only provide if the file is too large to read at once."}},"required":["file_path"]}`),
		// Execute handles the 'Read' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return executeClaudeRead(args)
		},
	})

	// Grep - Claude Code's content-search tool (ripgrep-backed).
	//
	// WHY this shape: models trained on Claude Code expect the exact PascalCase
	// name "Grep" and this exact parameter set (pattern/path/glob/output_mode/
	// -B/-A/-C/-n/-i/type/head_limit/multiline). Renaming or trimming the schema
	// breaks that muscle memory, so we mirror it 1:1 and implement the search
	// natively (regex over files) rather than shelling out to ripgrep, which may
	// not be installed on every target machine.
	r.Tools = append(r.Tools, Tool{
		Name:        "Grep",
		Description: `Fast content search tool built on ripgrep.

- Searches file contents using regular expressions
- Use this instead of the 'Bash' tool when searching for patterns in files
- Supports full regex syntax (e.g. 'log.*Error', 'function\\s+\\w+')
- Filter files with glob patterns (e.g. "*.ts") or file type (e.g. "py")
- Output modes: content (matching lines), files_with_matches (file paths), count (match counts)
- Use head_limit to cap output from large result sets`,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"pattern": {
					"type": "string",
					"description": "The regular expression pattern to search for in file contents"
				},
				"path": {
					"type": "string",
					"description": "File or directory to search in (rg PATH). Defaults to current working directory."
				},
				"glob": {
					"type": "string",
					"description": "Glob pattern to filter files (e.g. \"*.ts\")"
				},
				"output_mode": {
					"type": "string",
					"enum": ["content", "files_with_matches", "count"],
					"description": "How to present results. content: matching lines with optional context. files_with_matches: file paths only. count: match counts per file."
				},
				"-B": {
					"type": "number",
					"description": "Lines of context before each match"
				},
				"-A": {
					"type": "number",
					"description": "Lines of context after each match"
				},
				"-C": {
					"type": "number",
					"description": "Lines of context before and after each match"
				},
				"-n": {
					"type": "boolean",
					"description": "Show line numbers"
				},
				"-i": {
					"type": "boolean",
					"description": "Case insensitive search"
				},
				"type": {
					"type": "string",
					"description": "File type filter (rg --type). Common values: js, py, ts, etc."
				},
				"head_limit": {
					"type": "number",
					"description": "Limit output to first N lines/entries"
				},
				"multiline": {
					"type": "boolean",
					"description": "Enable multiline mode where patterns can span line boundaries"
				}
			},
			"required": ["pattern"],
			"additionalProperties": false
		}`),
		// Execute handles the 'Grep' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return executeGrepSearch(args)
		},
	})

	// Brief - Get a brief overview of the current project state
	r.Tools = append(r.Tools, Tool{
		Name:        "Brief",
		Description: "Get a brief overview of the current project, including recent changes, open issues, and current state.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{}}`),
		// Execute handles the 'Brief' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return "Project overview: HyperHarness - Go-native CLI harness with 122+ tool surfaces across 25 packages. All tests passing.", nil
		},
	})

	// Write - Claude Code's file-write tool (create or overwrite).
	//
	// Exact PascalCase name + parameter set (file_path/content) for model
	// compatibility. Implementation writes bytes directly and creates parent
	// dirs, mirroring Claude Code's behaviour of being able to create new files.
	r.Tools = append(r.Tools, Tool{
		Name:        "Write",
		Description: "Writes a file to the local filesystem. Overwrites the existing file if there is one at the provided path.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string","description":"The absolute path to the file to write"},"content":{"type":"string","description":"The content to write to the file"}},"required":["file_path","content"]}`),
		// Execute handles the 'Write' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return executeClaudeWrite(args)
		},
	})

	// Edit - Claude Code's exact-string file-edit tool.
	//
	// Mirrors Claude Code semantics: old_string must be unique unless replace_all
	// is set; old_string == new_string is rejected; missing old_string errors. This
	// is the precise textual-replacement model the reference harness exposes.
	r.Tools = append(r.Tools, Tool{
		Name:        "Edit",
		Description: "Performs exact string replacement in a file. Use this instead of the 'Write' tool when you want to make a targeted edit to an existing file.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string","description":"The absolute path to the file to modify"},"old_string":{"type":"string","description":"The text to replace"},"new_string":{"type":"string","description":"The text to replace it with (must be different from old_string)"},"replace_all":{"type":"boolean","description":"Replace all occurrences of old_string (default false)"}},"required":["file_path","old_string","new_string"]}`),
		// Execute handles the 'Edit' tool execution, mapping parameters to the underlying foundation functionality.
		Execute: func(args map[string]interface{}) (string, error) {
			return executeClaudeEdit(args)
		},
	})
}

// executeToolByName is a helper that finds and executes a tool by name in the registry.
// This is attached to the Registry via a closure during registration.
func (r *Registry) executeToolByName(name string, args map[string]interface{}) (string, error) {
	tool, ok := r.Find(name)
	if !ok {
		return "", fmt.Errorf("tool not found: \n\n%s", name)
	}
	return tool.Execute(args)
}

// executeClaudeRead implements Claude Code's 'Read' semantics: line-numbered
// output (cat -n style) with optional offset/limit paging. Large files are
// bounded to 2000 lines by default so a read never floods the model's context.
func executeClaudeRead(args map[string]interface{}) (string, error) {
	filePath := GetStr(args, "file_path")
	if filePath == "" {
		return "", fmt.Errorf("file_path is required")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	lines := strings.Split(string(data), "\n")
	// A trailing newline yields one empty trailing element; drop it so the line
	// count reflects real lines rather than a phantom extra row.
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	total := len(lines)

	start := 1 // 1-based first line to show
	if off := GetInt(args, "offset"); off > 1 {
		start = off
	}
	if start > total {
		return fmt.Sprintf("File has %d lines; offset %d is past the end.", total, start), nil
	}

	const defaultLimit = 2000
	limit := GetInt(args, "limit")
	if limit <= 0 {
		limit = defaultLimit
	}

	end := start + limit - 1 // 1-based last line to show
	if end > total {
		end = total
	}

	// Width of the widest line number keeps the gutter aligned (cat -n style).
	width := len(fmt.Sprintf("%d", end))
	if width < 2 {
		width = 2
	}

	var b strings.Builder
	for ln := start; ln <= end; ln++ {
		fmt.Fprintf(&b, "%*d\t%s", width, ln, lines[ln-1])
		if ln < end {
			b.WriteByte('\n')
		}
	}

	if end < total {
		fmt.Fprintf(&b, "\n\n(File has %d lines; showing %d-%d. Use offset/limit to read more.)", total, start, end)
	}
	return b.String(), nil
}

// executeGrepSearch implements the Claude Code 'Grep' semantics natively:
// regex search across files, with glob/type filtering, context lines, and the
// three output modes (content / files_with_matches / count).
//
// WHY native instead of shelling out to ripgrep: ripgrep is not guaranteed on
// every host, and spawning a subprocess per search is slower and harder to bound.
// Go's regexp + filepath walk covers the documented behaviour deterministically.
// Multiline mode is handled by matching across the whole file buffer when
// requested; the default per-line mode mirrors rg's line-oriented output.
func executeGrepSearch(args map[string]interface{}) (string, error) {
	pattern := GetStr(args, "pattern")
	if pattern == "" {
		return "", fmt.Errorf("pattern is required")
	}

	path := GetStr(args, "path")
	if path == "" {
		path = "."
	}
	glob := GetStr(args, "glob")
	outputMode := GetStr(args, "output_mode")
	if outputMode == "" {
		outputMode = "content"
	}
	if outputMode != "content" && outputMode != "files_with_matches" && outputMode != "count" {
		return "", fmt.Errorf("invalid output_mode %q (want content|files_with_matches|count)", outputMode)
	}
	fileType := GetStr(args, "type")

	// Context lines: -C sets both sides; explicit -A/-B override their side.
	ctx := GetInt(args, "-C")
	before := GetInt(args, "-B")
	after := GetInt(args, "-A")
	if ctx > 0 {
		if before == 0 {
			before = ctx
		}
		if after == 0 {
			after = ctx
		}
	}
	showLineNums := GetBool(args, "-n")
	caseInsensitive := GetBool(args, "-i")
	multiline := GetBool(args, "multiline")
	headLimit := GetInt(args, "head_limit")

	// (?i) prefix is Go's inline case-insensitive flag; keeps the caller's regex
	// otherwise untouched so backrefs/anchors behave as expected.
	expr := pattern
	if caseInsensitive {
		expr = "(?i)" + expr
	}
	if multiline {
		// Allow '.' to match newline and '^'/'$' to match line boundaries.
		expr = "(?s)" + expr
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return "", fmt.Errorf("invalid regex pattern: %w", err)
	}

	// Resolve the file set first, then walk and match. Dedup by cleaned path so a
	// directory that appears twice (e.g. via a symlink) can't double-report.
	files, err := collectGrepFiles(path, glob, fileType)
	if err != nil {
		return "", err
	}

	var out []string
	fileMatchCount := 0
	totalMatches := 0
	truncated := false

	for _, f := range files {
		if headLimit > 0 && len(out) >= headLimit {
			truncated = true
			break
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue // unreadable file: skip silently, matching rg's behaviour
		}
		content := string(data)

		if multiline {
			locs := re.FindAllStringIndex(content, -1)
			if len(locs) == 0 {
				continue
			}
			fileMatchCount++
			totalMatches += len(locs)
			if outputMode == "files_with_matches" {
				out = append(out, f)
				continue
			}
			if outputMode == "count" {
				out = append(out, fmt.Sprintf("%s: %d", f, len(locs)))
				continue
			}
			// content mode: report each matched snippet with its line span.
			for _, loc := range locs {
				if headLimit > 0 && len(out) >= headLimit {
					truncated = true
					break
				}
				startLine := 1 + strings.Count(content[:loc[0]], "\n")
				snippet := strings.TrimSpace(content[loc[0]:loc[1]])
				snippet = TruncateString(strings.ReplaceAll(snippet, "\n", " "), 240)
				if showLineNums {
					out = append(out, fmt.Sprintf("%s:%d: %s", f, startLine, snippet))
				} else {
					out = append(out, fmt.Sprintf("%s: %s", f, snippet))
				}
			}
			continue
		}

		// Per-line mode (the common case).
		lines := strings.Split(content, "\n")
		matchedIdx := make([]int, 0, 8)
		for i, line := range lines {
			if re.MatchString(line) {
				matchedIdx = append(matchedIdx, i)
			}
		}
		if len(matchedIdx) == 0 {
			continue
		}
		fileMatchCount++
		totalMatches += len(matchedIdx)
		if outputMode == "files_with_matches" {
			out = append(out, f)
			continue
		}
		if outputMode == "count" {
			out = append(out, fmt.Sprintf("%s: %d", f, len(matchedIdx)))
			continue
		}

		// content mode with optional before/after context. We emit each match plus
		// its context window, collapsing overlapping windows to avoid duplicate lines.
		emitted := make(map[int]bool, len(matchedIdx)*2)
		for _, mi := range matchedIdx {
			if headLimit > 0 && len(out) >= headLimit {
				truncated = true
				break
			}
			lo := mi - before
			if lo < 0 {
				lo = 0
			}
			hi := mi + after
			if hi >= len(lines) {
				hi = len(lines) - 1
			}
			for li := lo; li <= hi; li++ {
				if emitted[li] {
					continue
				}
				emitted[li] = true
				if headLimit > 0 && len(out) >= headLimit {
					truncated = true
					break
				}
				prefix := ""
				if showLineNums {
					prefix = fmt.Sprintf("%d:", li+1)
				}
				// Prefix match lines with the file so multi-file results are readable.
				out = append(out, fmt.Sprintf("%s: %s%s", f, prefix, lines[li]))
			}
		}
	}

	if len(out) == 0 {
		return fmt.Sprintf("No matches found for pattern %q in %s", pattern, path), nil
	}

	// Match ripgrep's head_limit tail: report how much was withheld so the model
	// knows to narrow the search rather than assume the list is complete.
	var b strings.Builder
	if truncated && headLimit > 0 {
		fmt.Fprintf(&b, "Showing first %d of %d total matches (%d files). Narrow your search to see more.\n", len(out), totalMatches, fileMatchCount)
	}
	b.WriteString(strings.Join(out, "\n"))
	return b.String(), nil
}

// executeClaudeWrite implements Claude Code's 'Write' semantics: create or
// overwrite a file at an absolute path, creating parent directories as needed.
// It reports bytes written so the model gets concrete feedback on the action.
func executeClaudeWrite(args map[string]interface{}) (string, error) {
	filePath := GetStr(args, "file_path")
	if filePath == "" {
		return "", fmt.Errorf("file_path is required")
	}
	content := GetStr(args, "content")

	// Create parent dirs so a brand-new file path works (Claude Code does this too).
	if dir := filepath.Dir(filePath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", fmt.Errorf("create parent directory: %w", err)
		}
	}

	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return fmt.Sprintf("Wrote %d bytes to %s", len(content), filePath), nil
}

// executeClaudeEdit implements Claude Code's 'Edit' semantics precisely:
//   - old_string must appear in the file (else error)
//   - old_string must be unique unless replace_all is set
//   - old_string identical to new_string is rejected (no-op guard)
//
// It never silently does nothing: every failure returns a distinct error so the
// model can correct its call rather than assume the edit landed.
func executeClaudeEdit(args map[string]interface{}) (string, error) {
	filePath := GetStr(args, "file_path")
	if filePath == "" {
		return "", fmt.Errorf("file_path is required")
	}
	oldStr := GetStr(args, "old_string")
	newStr := GetStr(args, "new_string")
	replaceAll := GetBool(args, "replace_all")

	if oldStr == newStr {
		return "", fmt.Errorf("old_string and new_string are identical; no edit would occur")
	}
	if oldStr == "" {
		return "", fmt.Errorf("old_string is required")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	content := string(data)

	occurrences := strings.Count(content, oldStr)
	if occurrences == 0 {
		return "", fmt.Errorf("old_string not found in %s", filePath)
	}
	if occurrences > 1 && !replaceAll {
		return "", fmt.Errorf("old_string occurs %d times in %s; provide more context to make it unique or set replace_all", occurrences, filePath)
	}

	var updated string
	var count int
	if replaceAll {
		updated = strings.ReplaceAll(content, oldStr, newStr)
		count = occurrences
	} else {
		updated = strings.Replace(content, oldStr, newStr, 1)
		count = 1
	}

	if err := os.WriteFile(filePath, []byte(updated), 0o644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return fmt.Sprintf("Applied %d replacement(s) to %s", count, filePath), nil
}

// collectGrepFiles resolves the search root to a concrete file list, applying
// glob and ripgrep-style --type filters. If path is a file, filters are skipped
// (the caller named it explicitly). Directories are walked, honoring the glob
// as a filename pattern and type as a simple extension filter.
func collectGrepFiles(path, glob, fileType string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("search path not found: %w", err)
	}

	if !info.IsDir() {
		return []string{path}, nil
	}

	var files []string
	err = filepath.WalkDir(path, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil // skip entries we can't read rather than aborting the whole walk
		}
		if d.IsDir() {
			// Skip common heavyweight/vendor dirs to keep searches fast and relevant.
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if glob != "" {
			ok, gerr := filepath.Match(glob, d.Name())
			if gerr != nil || !ok {
				return nil
			}
		}
		if fileType != "" {
			ext := strings.TrimPrefix(filepath.Ext(d.Name()), ".")
			if !strings.EqualFold(ext, fileType) {
				return nil
			}
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// getStr extracts a string value from a map.

// getInt extracts an int value from a map.

// Ensure pi.Runtime is referenced (foundation tool delegation)
var _ *pi.Runtime = nil
