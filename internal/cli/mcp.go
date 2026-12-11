package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/wangshi/scratchpad/internal/store"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func RunMCP(s *store.Store) error {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			})
			continue
		}
		if req.Method == "notifications/initialized" || len(req.ID) == 0 {
			continue
		}
		resp := handleMCP(s, req)
		_ = enc.Encode(resp)
	}
	return scanner.Err()
}

func handleMCP(s *store.Store, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "scratchpad", "version": "0.1.0"},
			},
		}

	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": mcpTools()},
		}

	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: err.Error()}}
		}
		text, isErr := callMCPTool(s, p.Name, p.Arguments)
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
				"isError": isErr,
			},
		}

	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func callMCPTool(s *store.Store, name string, args map[string]any) (string, bool) {
	note := strArg(args, "note", store.DefaultNote)
	switch name {
	case "list_notes":
		notes, err := s.ListNotes()
		if err != nil {
			return err.Error(), true
		}
		return strings.Join(notes, "\n"), false

	case "read_note":
		content, err := s.Read(note)
		if err != nil {
			return err.Error(), true
		}
		return content, false

	case "write_note":
		raw, ok := args["content"]
		if !ok {
			return "content is required", true
		}
		content, ok := raw.(string)
		if !ok {
			return "content must be a string", true
		}
		if err := s.Write(note, content); err != nil {
			return err.Error(), true
		}
		_ = s.GitCommit("mcp: update " + note)
		return "saved " + note, false

	case "append_note":
		raw, ok := args["text"]
		if !ok {
			return "text is required", true
		}
		text, ok := raw.(string)
		if !ok {
			return "text must be a string", true
		}
		if err := s.Update(note, func(cur string) (string, error) {
			if cur != "" && !strings.HasSuffix(cur, "\n") {
				cur += "\n"
			}
			return cur + text + "\n", nil
		}); err != nil {
			return err.Error(), true
		}
		_ = s.GitCommit("mcp: append " + note)
		return "appended to " + note, false

	case "list_tasks":
		content, err := s.Read(note)
		if err != nil {
			return err.Error(), true
		}
		b, _ := json.MarshalIndent(store.ParseTasks(content), "", "  ")
		return string(b), false

	case "add_task":
		text := strArg(args, "text", "")
		if strings.TrimSpace(text) == "" {
			return "text is required", true
		}
		if err := s.Update(note, func(cur string) (string, error) {
			return store.AddTask(cur, text), nil
		}); err != nil {
			return err.Error(), true
		}
		_ = s.GitCommit("mcp: add task " + text)
		return "added task: " + text, false

	case "complete_task", "uncomplete_task":
		idx := intArg(args, "index")
		if idx <= 0 {
			return "positive 1-based index is required", true
		}
		done := name == "complete_task"
		var updatedTask store.Task
		if err := s.Update(note, func(cur string) (string, error) {
			updated, task, err := store.SetTaskDone(cur, idx, done)
			if err != nil {
				return "", err
			}
			updatedTask = task
			return updated, nil
		}); err != nil {
			return err.Error(), true
		}
		_ = s.GitCommit(fmt.Sprintf("mcp: %s #%d %s", name, idx, updatedTask.Text))
		return updatedTask.Raw, false

	default:
		return "unknown tool: " + name, true
	}
}

func strArg(args map[string]any, key, def string) string {
	if args == nil {
		return def
	}
	if v, ok := args[key].(string); ok && v != "" {
		return v
	}
	return def
}

func intArg(args map[string]any, key string) int {
	if args == nil {
		return 0
	}
	if v, ok := args[key].(float64); ok {
		return int(v)
	}
	return 0
}

func mcpTools() []map[string]any {
	noteProp := map[string]any{"type": "string", "description": "Note name without .md (default: inbox)"}
	return []map[string]any{
		{
			"name":        "list_notes",
			"description": "List all Markdown scratchpad notes",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "read_note",
			"description": "Read the full Markdown content of a scratchpad note",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"note": noteProp}},
		},
		{
			"name":        "write_note",
			"description": "Overwrite a scratchpad note with new Markdown content (auto-committed to Git)",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"content"},
				"properties": map[string]any{
					"note":    noteProp,
					"content": map[string]any{"type": "string", "description": "Full Markdown content"},
				},
			},
		},
		{
			"name":        "append_note",
			"description": "Append a line or block of text to a scratchpad note",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"text"},
				"properties": map[string]any{
					"note": noteProp,
					"text": map[string]any{"type": "string", "description": "Text to append"},
				},
			},
		},
		{
			"name":        "list_tasks",
			"description": "List all Markdown checklist tasks (- [ ] / - [x]) with their 1-based indices",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"note": noteProp}},
		},
		{
			"name":        "add_task",
			"description": "Add a new unchecked Markdown task (- [ ] ...) to a note",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"text"},
				"properties": map[string]any{
					"note": noteProp,
					"text": map[string]any{"type": "string", "description": "Task description"},
				},
			},
		},
		{
			"name":        "complete_task",
			"description": "Mark a task done by 1-based index (- [x] ~~text~~)",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"index"},
				"properties": map[string]any{
					"note":  noteProp,
					"index": map[string]any{"type": "integer", "description": "1-based task index from list_tasks"},
				},
			},
		},
		{
			"name":        "uncomplete_task",
			"description": "Reopen a completed task by 1-based index",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"index"},
				"properties": map[string]any{
					"note":  noteProp,
					"index": map[string]any{"type": "integer", "description": "1-based task index from list_tasks"},
				},
			},
		},
	}
}
