package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

// Gateway wiring for the agent-facing "mcp" tool (2026-12-28).
// Before this, the tool was a registry stub: search returned a placeholder
// string and tool calls errored with "requires agent runtime integration".
// The manager below lazily connects to the servers in ~/.borg/mcp.json
// (stdio via command, or streamable HTTP via url), caches tools/list, and
// routes search + calls for real.

type gatewayServer struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	URL     string            `json:"url"`
}

type gatewayConfig struct {
	MCPServers map[string]gatewayServer `json:"mcpServers"`
}

type gatewayManager struct {
	mu      sync.Mutex
	cfg     *gatewayConfig
	clients map[string]*client.Client
	tools   map[string][]mcp.Tool
	owner   map[string]string
}

var gateway = &gatewayManager{
	clients: map[string]*client.Client{},
	tools:   map[string][]mcp.Tool{},
	owner:   map[string]string{},
}

func gatewayConfigPath() string {
	if p := os.Getenv("HH_MCP_CONFIG"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".borg", "mcp.json")
}

func (g *gatewayManager) load() (*gatewayConfig, error) {
	if g.cfg != nil {
		return g.cfg, nil
	}
	data, err := os.ReadFile(gatewayConfigPath())
	if err != nil {
		return nil, fmt.Errorf("no MCP servers configured (expected %s): %w", gatewayConfigPath(), err)
	}
	var cfg gatewayConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", gatewayConfigPath(), err)
	}
	if len(cfg.MCPServers) == 0 {
		return nil, fmt.Errorf("no MCP servers configured in %s", gatewayConfigPath())
	}
	g.cfg = &cfg
	return g.cfg, nil
}

func (g *gatewayManager) connect(ctx context.Context, name string) (*client.Client, error) {
	if c, ok := g.clients[name]; ok {
		return c, nil
	}
	cfg, err := g.load()
	if err != nil {
		return nil, err
	}
	srv, ok := cfg.MCPServers[name]
	if !ok {
		names := make([]string, 0, len(cfg.MCPServers))
		for n := range cfg.MCPServers {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("unknown MCP server %q (configured: %s)", name, strings.Join(names, ", "))
	}
	var tr transport.Interface
	if srv.URL != "" {
		tr, err = transport.NewStreamableHTTP(srv.URL)
		if err != nil {
			return nil, fmt.Errorf("http transport for %s: %w", name, err)
		}
	} else if srv.Command != "" {
		env := make([]string, 0, len(srv.Env))
		for k, v := range srv.Env {
			env = append(env, k+"="+v)
		}
		tr = transport.NewStdio(srv.Command, env, srv.Args...)
	} else {
		return nil, fmt.Errorf("MCP server %q has neither url nor command", name)
	}
	c := client.NewClient(tr)
	if err := c.Start(ctx); err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	var initReq mcp.InitializeRequest
	initReq.Params.ProtocolVersion = "2025-03-26"
	initReq.Params.ClientInfo = mcp.Implementation{Name: "hyperharness", Version: "0.5.0"}
	if _, err := c.Initialize(ctx, initReq); err != nil {
		return nil, fmt.Errorf("initialize %s: %w", name, err)
	}
	g.clients[name] = c
	return c, nil
}

func (g *gatewayManager) listTools(ctx context.Context, name string) ([]mcp.Tool, error) {
	if tools, ok := g.tools[name]; ok {
		return tools, nil
	}
	c, err := g.connect(ctx, name)
	if err != nil {
		return nil, err
	}
	var all []mcp.Tool
	cursor := ""
	for page := 0; page < 500; page++ {
		var req mcp.ListToolsRequest
		req.Params.Cursor = mcp.Cursor(cursor)
		res, err := c.ListTools(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("tools/list %s: %w", name, err)
		}
		all = append(all, res.Tools...)
		if res.NextCursor == "" {
			break
		}
		cursor = string(res.NextCursor)
	}
	g.tools[name] = all
	for _, t := range all {
		g.owner[t.Name] = name
	}
	return all, nil
}

func (g *gatewayManager) serverNames() ([]string, error) {
	cfg, err := g.load()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(cfg.MCPServers))
	for n := range cfg.MCPServers {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}

// HandleGateway implements the agent "mcp" tool: connect / search / tool.
func HandleGateway(args map[string]interface{}) (string, error) {
	gateway.mu.Lock()
	defer gateway.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()

	if name, _ := args["connect"].(string); name != "" {
		tools, err := gateway.listTools(ctx, name)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Connected to MCP server %q: %d tools available.", name, len(tools)), nil
	}

	if q, _ := args["search"].(string); q != "" {
		filter, _ := args["server"].(string)
		var targets []string
		if filter != "" {
			targets = []string{filter}
		} else {
			var err error
			targets, err = gateway.serverNames()
			if err != nil {
				return "", err
			}
		}
		ql := strings.ToLower(q)
		var hits []string
		for _, name := range targets {
			tools, err := gateway.listTools(ctx, name)
			if err != nil {
				return "", err
			}
			for _, t := range tools {
				if strings.Contains(strings.ToLower(t.Name), ql) || strings.Contains(strings.ToLower(t.Description), ql) {
					desc := t.Description
					if len(desc) > 140 {
						desc = desc[:140] + "..."
					}
					hits = append(hits, fmt.Sprintf("- [%s] %s - %s", name, t.Name, desc))
					if len(hits) >= 25 {
						break
					}
				}
			}
			if len(hits) >= 25 {
				break
			}
		}
		if len(hits) == 0 {
			return fmt.Sprintf("No MCP tools matched %q.", q), nil
		}
		return fmt.Sprintf("MCP tools matching %q:\n%s", q, strings.Join(hits, "\n")), nil
	}

	if tool, _ := args["tool"].(string); tool != "" {
		// resolve the owning server (listing configured servers if needed)
		owner, ok := gateway.owner[tool]
		if !ok {
			names, err := gateway.serverNames()
			if err != nil {
				return "", err
			}
			for _, name := range names {
				if _, err := gateway.listTools(ctx, name); err != nil {
					return "", err
				}
				if o, found := gateway.owner[tool]; found {
					owner, ok = o, true
					break
				}
			}
		}
		if !ok {
			return "", fmt.Errorf("MCP tool %q not found on any configured server", tool)
		}
		c, err := gateway.connect(ctx, owner)
		if err != nil {
			return "", err
		}
		callArgs, _ := args["arguments"].(map[string]interface{})
		if callArgs == nil {
			callArgs = map[string]interface{}{}
		}
		var req mcp.CallToolRequest
		req.Params.Name = tool
		req.Params.Arguments = callArgs
		res, err := c.CallTool(ctx, req)
		if err != nil {
			return "", fmt.Errorf("call %s on %s: %w", tool, owner, err)
		}
		var parts []string
		for _, content := range res.Content {
			if tc, ok := content.(mcp.TextContent); ok {
				parts = append(parts, tc.Text)
			}
		}
		out := strings.Join(parts, "\n")
		if res.IsError {
			return "", fmt.Errorf("MCP tool %s returned an error: %s", tool, out)
		}
		if out == "" {
			out = "(empty result)"
		}
		return out, nil
	}

	names, err := gateway.serverNames()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("MCP gateway ready. Configured servers: %s. Use connect/search/tool parameters.", strings.Join(names, ", ")), nil
}
