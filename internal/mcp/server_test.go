package mcp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dipak/torem/internal/store"
)

func TestMCPServerInitializeAndToolCalls(t *testing.T) {
	s, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	srv := NewServer(s)

	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_todo","arguments":{"title":"Test MCP todo","priority":"high"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_daily_context","arguments":{}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(requests), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 responses, got %d:\n%s", len(lines), out.String())
	}

	var resp3 rpcResponse
	if err := json.Unmarshal([]byte(lines[2]), &resp3); err != nil {
		t.Fatalf("unmarshal resp3: %v", err)
	}
	if resp3.Error != nil {
		t.Fatalf("unexpected error in create_todo: %+v", resp3.Error)
	}

	todos, err := s.ListTodos()
	if err != nil || len(todos) != 1 || todos[0].Title != "Test MCP todo" {
		t.Fatalf("expected created todo in store, got %+v (err=%v)", todos, err)
	}
}
