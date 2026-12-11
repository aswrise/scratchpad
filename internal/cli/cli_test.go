package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wangshi/scratchpad/internal/store"
)

func TestCLITasksAndNotesFlow(t *testing.T) {
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if err := Run(s, []string{"new", "work"}); err != nil {
		t.Fatalf("new work: %v", err)
	}
	if err := Run(s, []string{"add", "-n", "work", "写端到端测试"}); err != nil {
		t.Fatalf("add task: %v", err)
	}
	if err := Run(s, []string{"done", "-n", "work", "1"}); err != nil {
		t.Fatalf("done task: %v", err)
	}
	got, err := s.Read("work")
	if err != nil {
		t.Fatalf("Read work: %v", err)
	}
	if !strings.Contains(got, "- [x] ~~写端到端测试~~") {
		t.Fatalf("expected completed task in work.md, got:\n%s", got)
	}

	if err := Run(s, []string{"undone", "-n", "work", "1"}); err != nil {
		t.Fatalf("undone task: %v", err)
	}
	got, _ = s.Read("work")
	if !strings.Contains(got, "- [ ] 写端到端测试") {
		t.Fatalf("expected unchecked task after undone, got:\n%s", got)
	}

	if err := Run(s, []string{"done", "-n", "work", "1"}); err != nil {
		t.Fatalf("re-done task: %v", err)
	}
	if err := Run(s, []string{"clear-done", "-n", "work"}); err != nil {
		t.Fatalf("clear-done: %v", err)
	}
	got, _ = s.Read("work")
	if strings.Contains(got, "写端到端测试") {
		t.Fatalf("expected cleared task to be removed, got:\n%s", got)
	}
}

func TestMCPToolRoundTrip(t *testing.T) {
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// initialize
	initResp := handleMCP(s, rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "initialize"})
	if initResp.Error != nil {
		t.Fatalf("initialize error: %+v", initResp.Error)
	}

	// add_task via MCP
	text, isErr := callMCPTool(s, "add_task", map[string]any{"text": "MCP 任务"})
	if isErr || !strings.Contains(text, "MCP 任务") {
		t.Fatalf("add_task failed: text=%q isErr=%v", text, isErr)
	}

	// list_tasks via MCP
	listJSON, isErr := callMCPTool(s, "list_tasks", nil)
	if isErr {
		t.Fatalf("list_tasks failed: %s", listJSON)
	}
	var tasks []store.Task
	if err := json.Unmarshal([]byte(listJSON), &tasks); err != nil {
		t.Fatalf("unmarshal tasks: %v", err)
	}
	lastIdx := tasks[len(tasks)-1].Index

	// complete_task via MCP
	doneRaw, isErr := callMCPTool(s, "complete_task", map[string]any{"index": float64(lastIdx)})
	if isErr || doneRaw != "- [x] ~~MCP 任务~~" {
		t.Fatalf("complete_task unexpected: raw=%q isErr=%v", doneRaw, isErr)
	}

	// unknown tool returns isErr=true
	_, isErr = callMCPTool(s, "nonexistent", nil)
	if !isErr {
		t.Fatalf("expected error for unknown tool")
	}

	// write_note with missing or non-string content must fail without erasing inbox
	before, _ := s.Read(store.DefaultNote)
	if _, isErr := callMCPTool(s, "write_note", map[string]any{}); !isErr {
		t.Fatalf("expected error for write_note with missing content")
	}
	if _, isErr := callMCPTool(s, "write_note", map[string]any{"content": 123}); !isErr {
		t.Fatalf("expected error for write_note with non-string content")
	}
	after, _ := s.Read(store.DefaultNote)
	if after != before {
		t.Fatalf("failed write_note mutated inbox")
	}

	// CLI dangling -n flag must fail
	if err := Run(s, []string{"write", "-n"}); err == nil {
		t.Fatalf("expected error for dangling -n flag")
	}
}
