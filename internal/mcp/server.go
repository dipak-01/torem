package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/dipak/torem/internal/model"
	"github.com/dipak/torem/internal/store"
)

// Server implements a lightweight stdio JSON-RPC 2.0 MCP server for AI assistants.
type Server struct {
	store *store.Store
}

func NewServer(s *store.Store) *Server {
	return &Server{store: s}
}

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

type toolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func (srv *Server) ServeStdio() error {
	return srv.Serve(os.Stdin, os.Stdout)
}

func (srv *Server) Serve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(w)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				Error:   &rpcError{Code: -32700, Message: "parse error: " + err.Error()},
			})
			continue
		}
		if len(req.ID) == 0 || string(req.ID) == "null" {
			// Notification; no response expected.
			continue
		}
		resp := srv.handleRequest(req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (srv *Server) handleRequest(req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "torem",
					"version": "0.1.0",
				},
			},
		}
	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": toolDefinitions()},
		}
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "invalid params: " + err.Error()},
			}
		}
		out, isErr := srv.callTool(params.Name, params.Arguments)
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": out},
				},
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

func (srv *Server) callTool(name string, args map[string]any) (string, bool) {
	switch name {
	case "get_daily_context":
		ctx, err := srv.store.BuildDailyContext()
		return toJSONResult(ctx, err)

	case "search_items":
		q, _ := args["query"].(string)
		res, err := srv.store.Search(q)
		return toJSONResult(res, err)

	case "list_todos":
		todos, err := srv.store.ListTodos()
		if err != nil {
			return err.Error(), true
		}
		status, _ := args["status"].(string)
		priority, _ := args["priority"].(string)
		var out []model.Todo
		for _, t := range todos {
			if status != "" && string(t.Status) != status {
				continue
			}
			if priority != "" && string(t.Priority) != priority {
				continue
			}
			out = append(out, t)
		}
		return toJSONResult(out, nil)

	case "create_todo":
		title, _ := args["title"].(string)
		priority, _ := args["priority"].(string)
		project, _ := args["project"].(string)
		body, _ := args["body"].(string)
		dueStr, _ := args["due"].(string)
		due, err := parseOptionalTime(dueStr)
		if err != nil {
			return err.Error(), true
		}
		t, err := srv.store.CreateTodo(model.Todo{
			Title:    title,
			Priority: model.Priority(priority),
			Due:      due,
			Tags:     toStringSlice(args["tags"]),
			Project:  project,
			Body:     body,
		})
		return toJSONResult(t, err)

	case "update_todo":
		id, _ := args["id"].(string)
		t, err := srv.store.GetTodo(id)
		if err != nil {
			return err.Error(), true
		}
		if v, ok := args["title"].(string); ok && v != "" {
			t.Title = v
		}
		if v, ok := args["status"].(string); ok && v != "" {
			t.Status = model.TodoStatus(v)
		}
		if v, ok := args["priority"].(string); ok && v != "" {
			t.Priority = model.Priority(v)
		}
		if v, ok := args["project"].(string); ok {
			t.Project = v
		}
		if v, ok := args["body"].(string); ok {
			t.Body = v
		}
		if _, ok := args["tags"]; ok {
			t.Tags = toStringSlice(args["tags"])
		}
		if v, ok := args["due"].(string); ok {
			if v == "" || v == "none" {
				t.Due = nil
			} else {
				due, err := parseOptionalTime(v)
				if err != nil {
					return err.Error(), true
				}
				t.Due = due
			}
		}
		updated, err := srv.store.UpdateTodo(t)
		return toJSONResult(updated, err)

	case "complete_todo":
		id, _ := args["id"].(string)
		t, err := srv.store.GetTodo(id)
		if err != nil {
			return err.Error(), true
		}
		t.Status = model.StatusDone
		updated, err := srv.store.UpdateTodo(t)
		return toJSONResult(updated, err)

	case "delete_todo":
		id, _ := args["id"].(string)
		err := srv.store.DeleteTodo(id)
		return toJSONResult(map[string]any{"deleted": id}, err)

	case "list_notes":
		notes, err := srv.store.ListNotes()
		if err != nil {
			return err.Error(), true
		}
		pinnedOnly, _ := args["pinned_only"].(bool)
		var out []model.Note
		for _, n := range notes {
			if pinnedOnly && !n.Pinned {
				continue
			}
			out = append(out, n)
		}
		return toJSONResult(out, nil)

	case "read_note":
		idOrTitle, _ := args["id_or_title"].(string)
		n, err := srv.store.GetNote(idOrTitle)
		return toJSONResult(n, err)

	case "create_note":
		title, _ := args["title"].(string)
		body, _ := args["body"].(string)
		pinned, _ := args["pinned"].(bool)
		n, err := srv.store.CreateNote(model.Note{
			Title:  title,
			Body:   body,
			Pinned: pinned,
			Tags:   toStringSlice(args["tags"]),
		})
		return toJSONResult(n, err)

	case "update_note":
		id, _ := args["id"].(string)
		n, err := srv.store.GetNote(id)
		if err != nil {
			return err.Error(), true
		}
		if v, ok := args["title"].(string); ok && v != "" {
			n.Title = v
		}
		if v, ok := args["body"].(string); ok {
			n.Body = v
		}
		if v, ok := args["pinned"].(bool); ok {
			n.Pinned = v
		}
		if _, ok := args["tags"]; ok {
			n.Tags = toStringSlice(args["tags"])
		}
		updated, err := srv.store.UpdateNote(n)
		return toJSONResult(updated, err)

	case "delete_note":
		id, _ := args["id"].(string)
		err := srv.store.DeleteNote(id)
		return toJSONResult(map[string]any{"deleted": id}, err)

	case "list_alarms":
		alarms, err := srv.store.ListAlarms()
		return toJSONResult(alarms, err)

	case "create_alarm":
		title, _ := args["title"].(string)
		tStr, _ := args["time"].(string)
		sound := true
		if v, ok := args["sound"].(bool); ok {
			sound = v
		}
		a, err := srv.store.CreateAlarm(model.Alarm{
			Title:   title,
			Time:    tStr,
			Days:    toStringSlice(args["days"]),
			Enabled: true,
			Sound:   sound,
		})
		return toJSONResult(a, err)

	case "toggle_alarm":
		id, _ := args["id"].(string)
		a, err := srv.store.ToggleAlarm(id)
		return toJSONResult(a, err)

	case "delete_alarm":
		id, _ := args["id"].(string)
		err := srv.store.DeleteAlarm(id)
		return toJSONResult(map[string]any{"deleted": id}, err)

	case "list_reminders":
		reminders, err := srv.store.ListReminders()
		return toJSONResult(reminders, err)

	case "create_reminder":
		title, _ := args["title"].(string)
		whenStr, _ := args["remind_at"].(string)
		when, err := store.ParseReminderTime(whenStr, time.Now())
		if err != nil {
			return err.Error(), true
		}
		sound := true
		if v, ok := args["sound"].(bool); ok {
			sound = v
		}
		r, err := srv.store.CreateReminder(model.Reminder{
			Title:    title,
			RemindAt: when,
			Tags:     toStringSlice(args["tags"]),
			Sound:    sound,
		})
		return toJSONResult(r, err)

	case "complete_reminder":
		id, _ := args["id"].(string)
		r, err := srv.store.GetReminder(id)
		if err != nil {
			return err.Error(), true
		}
		r.Completed = true
		updated, err := srv.store.UpdateReminder(r)
		return toJSONResult(updated, err)

	case "delete_reminder":
		id, _ := args["id"].(string)
		err := srv.store.DeleteReminder(id)
		return toJSONResult(map[string]any{"deleted": id}, err)

	default:
		return fmt.Sprintf("unknown tool: %s", name), true
	}
}

func toJSONResult(v any, err error) (string, bool) {
	if err != nil {
		return err.Error(), true
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err.Error(), true
	}
	return string(b), false
}

func toStringSlice(raw any) []string {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, item := range arr {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func parseOptionalTime(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local); err == nil {
		return &t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		eod := time.Date(t.Year(), t.Month(), t.Day(), 18, 0, 0, 0, time.Local)
		return &eod, nil
	}
	return nil, fmt.Errorf("invalid time %q (use YYYY-MM-DD, 'YYYY-MM-DD HH:MM', or RFC3339)", s)
}

func toolDefinitions() []toolDef {
	return []toolDef{
		{
			Name:        "get_daily_context",
			Description: "Get a compact snapshot of the user's overdue todos, today's todos, active todos, pinned/recent notes, and workspace stats.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "search_items",
			Description: "Search across all todos and notes by title, body, tags, or project.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Search query"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "list_todos",
			Description: "List todos, optionally filtered by status (todo, in_progress, done) or priority (low, medium, high, urgent).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"status":   map[string]any{"type": "string"},
					"priority": map[string]any{"type": "string"},
				},
			},
		},
		{
			Name:        "create_todo",
			Description: "Create a new todo item stored as a Markdown + YAML frontmatter file.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":    map[string]any{"type": "string"},
					"priority": map[string]any{"type": "string", "enum": []string{"low", "medium", "high", "urgent"}},
					"due":      map[string]any{"type": "string", "description": "YYYY-MM-DD or RFC3339"},
					"tags":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"project":  map[string]any{"type": "string"},
					"body":     map[string]any{"type": "string"},
				},
				"required": []string{"title"},
			},
		},
		{
			Name:        "update_todo",
			Description: "Update an existing todo by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id":       map[string]any{"type": "string"},
					"title":    map[string]any{"type": "string"},
					"status":   map[string]any{"type": "string", "enum": []string{"todo", "in_progress", "done"}},
					"priority": map[string]any{"type": "string", "enum": []string{"low", "medium", "high", "urgent"}},
					"due":      map[string]any{"type": "string"},
					"tags":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"project":  map[string]any{"type": "string"},
					"body":     map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "complete_todo",
			Description: "Mark a todo as done by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "delete_todo",
			Description: "Delete a todo by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "list_notes",
			Description: "List all notes (optionally only pinned notes).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"pinned_only": map[string]any{"type": "boolean"},
				},
			},
		},
		{
			Name:        "read_note",
			Description: "Read a single note by ID or exact title.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id_or_title": map[string]any{"type": "string"},
				},
				"required": []string{"id_or_title"},
			},
		},
		{
			Name:        "create_note",
			Description: "Create a new Markdown note.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":  map[string]any{"type": "string"},
					"body":   map[string]any{"type": "string"},
					"tags":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"pinned": map[string]any{"type": "boolean"},
				},
				"required": []string{"title"},
			},
		},
		{
			Name:        "update_note",
			Description: "Update an existing note by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id":     map[string]any{"type": "string"},
					"title":  map[string]any{"type": "string"},
					"body":   map[string]any{"type": "string"},
					"tags":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"pinned": map[string]any{"type": "boolean"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "delete_note",
			Description: "Delete a note by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "list_alarms",
			Description: "List all configured alarms.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "create_alarm",
			Description: "Create a new scheduled alarm (24h HH:MM).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title": map[string]any{"type": "string"},
					"time":  map[string]any{"type": "string", "description": "24h HH:MM, e.g. 07:30"},
					"days":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"sound": map[string]any{"type": "boolean"},
				},
				"required": []string{"title", "time"},
			},
		},
		{
			Name:        "toggle_alarm",
			Description: "Enable or disable an alarm by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "delete_alarm",
			Description: "Delete an alarm by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "list_reminders",
			Description: "List all scheduled reminders.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "create_reminder",
			Description: "Create a one-off reminder. remind_at accepts 'in 30m', '14:30', 'YYYY-MM-DD HH:MM', or RFC3339.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":     map[string]any{"type": "string"},
					"remind_at": map[string]any{"type": "string"},
					"tags":      map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"sound":     map[string]any{"type": "boolean"},
				},
				"required": []string{"title", "remind_at"},
			},
		},
		{
			Name:        "complete_reminder",
			Description: "Mark a reminder as completed by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "delete_reminder",
			Description: "Delete a reminder by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "string"},
				},
				"required": []string{"id"},
			},
		},
	}
}
