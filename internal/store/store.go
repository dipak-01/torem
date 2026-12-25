package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dipak/torem/internal/model"
	"gopkg.in/yaml.v3"
)

var ErrNotFound = errors.New("item not found")

// Store manages Markdown + YAML frontmatter files on disk.
// Both humans, AI agents, the CLI, the MCP server, and the TUI read/write this directory.
type Store struct {
	RootDir string
}

// DefaultDataDir resolves TOREM_DATA_DIR, XDG_DATA_HOME/torem, or ~/.local/share/torem.
func DefaultDataDir() (string, error) {
	if env := strings.TrimSpace(os.Getenv("TOREM_DATA_DIR")); env != "" {
		return env, nil
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); xdg != "" {
		return filepath.Join(xdg, "torem"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "torem"), nil
}

// New initializes a Store at rootDir (or DefaultDataDir if empty) and ensures directories exist.
func New(rootDir string) (*Store, error) {
	if rootDir == "" {
		var err error
		rootDir, err = DefaultDataDir()
		if err != nil {
			return nil, err
		}
	}
	for _, sub := range []string{"notes", "todos", "reminders", "alarms"} {
		if err := os.MkdirAll(filepath.Join(rootDir, sub), 0o755); err != nil {
			return nil, fmt.Errorf("create %s dir: %w", sub, err)
		}
	}
	return &Store{RootDir: rootDir}, nil
}

func (s *Store) NotesDir() string     { return filepath.Join(s.RootDir, "notes") }
func (s *Store) TodosDir() string     { return filepath.Join(s.RootDir, "todos") }
func (s *Store) AlarmsDir() string    { return filepath.Join(s.RootDir, "alarms") }
func (s *Store) RemindersDir() string { return filepath.Join(s.RootDir, "reminders") }

// SeedIfEmpty creates a couple of starter items on first launch so the UI feels alive.
func (s *Store) SeedIfEmpty() error {
	notes, err := s.ListNotes()
	if err != nil {
		return err
	}
	todos, err := s.ListTodos()
	if err != nil {
		return err
	}
	if len(notes) > 0 || len(todos) > 0 {
		return nil
	}

	_, err = s.CreateNote(model.Note{
		Title:  "Welcome to Torem",
		Tags:   []string{"guide", "ai"},
		Pinned: true,
		Body: `# Welcome to Torem

Torem is your terminal personal assistant designed for **both you and your AI**.

## How AI Reads & Writes Your Data
Every note and todo is a plain **Markdown file with YAML frontmatter** stored in:
` + "`" + s.RootDir + "`" + `

Your AI can interact in three ways:
1. **Direct file access**: Read or edit ` + "`notes/*.md`" + ` and ` + "`todos/*.md`" + ` directly.
2. **Structured CLI**: Run ` + "`torem context --json`" + `, ` + "`torem todo add ...`" + `, or ` + "`torem note add ...`" + `.
3. **MCP Server**: Connect any MCP-compatible AI client to ` + "`torem mcp`" + `.

## Quick Shortcuts
- **1 / 2 / 3**: Switch between Today, Todos, and Notes
- **a**: Quick-add Todo   |   **n**: Quick-add Note
- **Space**: Toggle Todo done   |   **p**: Cycle priority / Pin note
- **?**: Show all shortcuts
`,
	})
	if err != nil {
		return err
	}

	now := time.Now()
	todayEvening := time.Date(now.Year(), now.Month(), now.Day(), 18, 0, 0, 0, now.Location())
	_, err = s.CreateTodo(model.Todo{
		Title:    "Connect your AI assistant via `torem mcp` or `torem context --json`",
		Priority: model.PriorityHigh,
		Due:      &todayEvening,
		Tags:     []string{"setup", "ai"},
		Project:  "torem",
		Body:     "Run `torem context --json` in your terminal to see the AI-ready snapshot.",
	})
	if err != nil {
		return err
	}
	_, err = s.CreateTodo(model.Todo{
		Title:    "Add your first personal note with `n`",
		Priority: model.PriorityMedium,
		Tags:     []string{"getting-started"},
	})
	return err
}

// --- Notes CRUD ---

func (s *Store) ListNotes() ([]model.Note, error) {
	entries, err := os.ReadDir(s.NotesDir())
	if err != nil {
		return nil, err
	}
	var notes []model.Note
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(s.NotesDir(), entry.Name())
		n, err := readNoteFile(path)
		if err != nil {
			continue
		}
		notes = append(notes, n)
	}
	sort.Slice(notes, func(i, j int) bool {
		if notes[i].Pinned != notes[j].Pinned {
			return notes[i].Pinned
		}
		return notes[i].UpdatedAt.After(notes[j].UpdatedAt)
	})
	return notes, nil
}

func (s *Store) GetNote(idOrName string) (model.Note, error) {
	notes, err := s.ListNotes()
	if err != nil {
		return model.Note{}, err
	}
	for _, n := range notes {
		if n.ID == idOrName || filepath.Base(n.FilePath) == idOrName || strings.EqualFold(n.Title, idOrName) {
			return n, nil
		}
	}
	return model.Note{}, ErrNotFound
}

func (s *Store) CreateNote(n model.Note) (model.Note, error) {
	now := time.Now().Round(time.Second)
	if n.ID == "" {
		n.ID = newID("n")
	}
	if strings.TrimSpace(n.Title) == "" {
		n.Title = "Untitled Note"
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = now
	}
	n.UpdatedAt = now
	n.FilePath = filepath.Join(s.NotesDir(), makeFilename(n.ID, n.Title))
	if err := writeNoteFile(n); err != nil {
		return model.Note{}, err
	}
	return n, nil
}

func (s *Store) UpdateNote(n model.Note) (model.Note, error) {
	existing, err := s.GetNote(n.ID)
	if err != nil {
		return model.Note{}, err
	}
	if strings.TrimSpace(n.Title) == "" {
		n.Title = existing.Title
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = existing.CreatedAt
	}
	n.UpdatedAt = time.Now().Round(time.Second)
	n.FilePath = existing.FilePath

	// Rename file if title changed significantly, keeping ID stable.
	desiredPath := filepath.Join(s.NotesDir(), makeFilename(n.ID, n.Title))
	if desiredPath != existing.FilePath {
		n.FilePath = desiredPath
		if err := writeNoteFile(n); err != nil {
			return model.Note{}, err
		}
		_ = os.Remove(existing.FilePath)
		return n, nil
	}
	if err := writeNoteFile(n); err != nil {
		return model.Note{}, err
	}
	return n, nil
}

func (s *Store) DeleteNote(id string) error {
	existing, err := s.GetNote(id)
	if err != nil {
		return err
	}
	return os.Remove(existing.FilePath)
}

// --- Todos CRUD ---

func (s *Store) ListTodos() ([]model.Todo, error) {
	entries, err := os.ReadDir(s.TodosDir())
	if err != nil {
		return nil, err
	}
	var todos []model.Todo
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(s.TodosDir(), entry.Name())
		t, err := readTodoFile(path)
		if err != nil {
			continue
		}
		todos = append(todos, t)
	}
	sort.Slice(todos, func(i, j int) bool {
		if todos[i].IsDone() != todos[j].IsDone() {
			return !todos[i].IsDone()
		}
		pi, pj := priorityRank(todos[i].Priority), priorityRank(todos[j].Priority)
		if pi != pj {
			return pi > pj
		}
		if todos[i].Due != nil && todos[j].Due != nil && !todos[i].Due.Equal(*todos[j].Due) {
			return todos[i].Due.Before(*todos[j].Due)
		}
		if (todos[i].Due != nil) != (todos[j].Due != nil) {
			return todos[i].Due != nil
		}
		return todos[i].UpdatedAt.After(todos[j].UpdatedAt)
	})
	return todos, nil
}

func (s *Store) GetTodo(id string) (model.Todo, error) {
	todos, err := s.ListTodos()
	if err != nil {
		return model.Todo{}, err
	}
	for _, t := range todos {
		if t.ID == id || filepath.Base(t.FilePath) == id {
			return t, nil
		}
	}
	return model.Todo{}, ErrNotFound
}

func (s *Store) CreateTodo(t model.Todo) (model.Todo, error) {
	now := time.Now().Round(time.Second)
	if t.ID == "" {
		t.ID = newID("t")
	}
	if strings.TrimSpace(t.Title) == "" {
		return model.Todo{}, errors.New("todo title cannot be empty")
	}
	if t.Status == "" {
		t.Status = model.StatusTodo
	}
	if t.Priority == "" {
		t.Priority = model.PriorityMedium
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	if t.Status == model.StatusDone && t.CompletedAt == nil {
		t.CompletedAt = &now
	}
	t.FilePath = filepath.Join(s.TodosDir(), makeFilename(t.ID, t.Title))
	if err := writeTodoFile(t); err != nil {
		return model.Todo{}, err
	}
	return t, nil
}

func (s *Store) UpdateTodo(t model.Todo) (model.Todo, error) {
	existing, err := s.GetTodo(t.ID)
	if err != nil {
		return model.Todo{}, err
	}
	if strings.TrimSpace(t.Title) == "" {
		t.Title = existing.Title
	}
	if t.Status == "" {
		t.Status = existing.Status
	}
	if t.Priority == "" {
		t.Priority = existing.Priority
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = existing.CreatedAt
	}
	now := time.Now().Round(time.Second)
	t.UpdatedAt = now
	if t.Status == model.StatusDone && t.CompletedAt == nil {
		t.CompletedAt = &now
	} else if t.Status != model.StatusDone {
		t.CompletedAt = nil
	}

	desiredPath := filepath.Join(s.TodosDir(), makeFilename(t.ID, t.Title))
	t.FilePath = desiredPath
	if err := writeTodoFile(t); err != nil {
		return model.Todo{}, err
	}
	if desiredPath != existing.FilePath {
		_ = os.Remove(existing.FilePath)
	}
	return t, nil
}

func (s *Store) ToggleTodoDone(id string) (model.Todo, error) {
	t, err := s.GetTodo(id)
	if err != nil {
		return model.Todo{}, err
	}
	if t.IsDone() {
		t.Status = model.StatusTodo
		t.CompletedAt = nil
	} else {
		t.Status = model.StatusDone
		now := time.Now().Round(time.Second)
		t.CompletedAt = &now
	}
	return s.UpdateTodo(t)
}

func (s *Store) DeleteTodo(id string) error {
	existing, err := s.GetTodo(id)
	if err != nil {
		return err
	}
	return os.Remove(existing.FilePath)
}

// --- Alarms CRUD ---

func (s *Store) ListAlarms() ([]model.Alarm, error) {
	entries, err := os.ReadDir(s.AlarmsDir())
	if err != nil {
		return nil, err
	}
	var alarms []model.Alarm
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(s.AlarmsDir(), entry.Name())
		a, err := readAlarmFile(path)
		if err != nil {
			continue
		}
		alarms = append(alarms, a)
	}
	now := time.Now()
	sort.Slice(alarms, func(i, j int) bool {
		if alarms[i].Enabled != alarms[j].Enabled {
			return alarms[i].Enabled
		}
		ni, oki := alarms[i].NextFireTime(now)
		nj, okj := alarms[j].NextFireTime(now)
		if oki && okj && !ni.Equal(nj) {
			return ni.Before(nj)
		}
		return alarms[i].Time < alarms[j].Time
	})
	return alarms, nil
}

func (s *Store) GetAlarm(id string) (model.Alarm, error) {
	alarms, err := s.ListAlarms()
	if err != nil {
		return model.Alarm{}, err
	}
	for _, a := range alarms {
		if a.ID == id || filepath.Base(a.FilePath) == id {
			return a, nil
		}
	}
	return model.Alarm{}, ErrNotFound
}

func (s *Store) CreateAlarm(a model.Alarm) (model.Alarm, error) {
	if _, _, err := a.ParseTime(); err != nil {
		return model.Alarm{}, err
	}
	if strings.TrimSpace(a.Title) == "" {
		return model.Alarm{}, errors.New("alarm title cannot be empty")
	}
	now := time.Now().Round(time.Second)
	if a.ID == "" {
		a.ID = newID("a")
	}
	if len(a.Days) == 0 {
		a.Days = []string{"daily"}
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	a.FilePath = filepath.Join(s.AlarmsDir(), makeFilename(a.ID, a.Title))
	if err := writeAlarmFile(a); err != nil {
		return model.Alarm{}, err
	}
	return a, nil
}

func (s *Store) UpdateAlarm(a model.Alarm) (model.Alarm, error) {
	existing, err := s.GetAlarm(a.ID)
	if err != nil {
		return model.Alarm{}, err
	}
	if strings.TrimSpace(a.Title) == "" {
		a.Title = existing.Title
	}
	if a.Time == "" {
		a.Time = existing.Time
	}
	if _, _, err := a.ParseTime(); err != nil {
		return model.Alarm{}, err
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = existing.CreatedAt
	}
	a.UpdatedAt = time.Now().Round(time.Second)
	desiredPath := filepath.Join(s.AlarmsDir(), makeFilename(a.ID, a.Title))
	a.FilePath = desiredPath
	if err := writeAlarmFile(a); err != nil {
		return model.Alarm{}, err
	}
	if desiredPath != existing.FilePath {
		_ = os.Remove(existing.FilePath)
	}
	return a, nil
}

func (s *Store) ToggleAlarm(id string) (model.Alarm, error) {
	a, err := s.GetAlarm(id)
	if err != nil {
		return model.Alarm{}, err
	}
	a.Enabled = !a.Enabled
	return s.UpdateAlarm(a)
}

func (s *Store) MarkAlarmFired(id, dateStr string) (model.Alarm, error) {
	a, err := s.GetAlarm(id)
	if err != nil {
		return model.Alarm{}, err
	}
	a.LastFired = dateStr
	// If it's a one-time alarm, disable it after firing.
	if len(a.Days) == 1 && strings.EqualFold(a.Days[0], "once") {
		a.Enabled = false
	}
	return s.UpdateAlarm(a)
}

func (s *Store) DeleteAlarm(id string) error {
	existing, err := s.GetAlarm(id)
	if err != nil {
		return err
	}
	return os.Remove(existing.FilePath)
}

// --- Reminders CRUD ---

// ParseReminderTime parses relative ("in 30m", "1h30m"), clock ("14:30"), or date-time ("2026-12-28 14:30", RFC3339).
func ParseReminderTime(raw string, now time.Time) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, errors.New("reminder time cannot be empty")
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "in ") {
		durStr := strings.TrimSpace(lower[3:])
		if d, err := time.ParseDuration(durStr); err == nil && d > 0 {
			return now.Add(d).Round(time.Second), nil
		}
	}
	if d, err := time.ParseDuration(lower); err == nil && d > 0 {
		return now.Add(d).Round(time.Second), nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04", s, now.Location()); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("15:04", s, now.Location()); err == nil {
		cand := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location())
		if !cand.After(now) {
			cand = cand.AddDate(0, 0, 1)
		}
		return cand, nil
	}
	return time.Time{}, fmt.Errorf("invalid reminder time %q (use 'in 30m', '14:30', 'YYYY-MM-DD HH:MM', or RFC3339)", raw)
}

func (s *Store) ListReminders() ([]model.Reminder, error) {
	entries, err := os.ReadDir(s.RemindersDir())
	if err != nil {
		return nil, err
	}
	var reminders []model.Reminder
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(s.RemindersDir(), entry.Name())
		r, err := readReminderFile(path)
		if err != nil {
			continue
		}
		reminders = append(reminders, r)
	}
	sort.Slice(reminders, func(i, j int) bool {
		if reminders[i].Completed != reminders[j].Completed {
			return !reminders[i].Completed
		}
		return reminders[i].RemindAt.Before(reminders[j].RemindAt)
	})
	return reminders, nil
}

func (s *Store) GetReminder(id string) (model.Reminder, error) {
	reminders, err := s.ListReminders()
	if err != nil {
		return model.Reminder{}, err
	}
	for _, r := range reminders {
		if r.ID == id || filepath.Base(r.FilePath) == id {
			return r, nil
		}
	}
	return model.Reminder{}, ErrNotFound
}

func (s *Store) CreateReminder(r model.Reminder) (model.Reminder, error) {
	if strings.TrimSpace(r.Title) == "" {
		return model.Reminder{}, errors.New("reminder title cannot be empty")
	}
	if r.RemindAt.IsZero() {
		return model.Reminder{}, errors.New("reminder time cannot be empty")
	}
	now := time.Now().Round(time.Second)
	if r.ID == "" {
		r.ID = newID("r")
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = now
	}
	r.UpdatedAt = now
	r.FilePath = filepath.Join(s.RemindersDir(), makeFilename(r.ID, r.Title))
	if err := writeReminderFile(r); err != nil {
		return model.Reminder{}, err
	}
	return r, nil
}

func (s *Store) UpdateReminder(r model.Reminder) (model.Reminder, error) {
	existing, err := s.GetReminder(r.ID)
	if err != nil {
		return model.Reminder{}, err
	}
	if strings.TrimSpace(r.Title) == "" {
		r.Title = existing.Title
	}
	if r.RemindAt.IsZero() {
		r.RemindAt = existing.RemindAt
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = existing.CreatedAt
	}
	r.UpdatedAt = time.Now().Round(time.Second)
	desiredPath := filepath.Join(s.RemindersDir(), makeFilename(r.ID, r.Title))
	r.FilePath = desiredPath
	if err := writeReminderFile(r); err != nil {
		return model.Reminder{}, err
	}
	if desiredPath != existing.FilePath {
		_ = os.Remove(existing.FilePath)
	}
	return r, nil
}

func (s *Store) ToggleReminderDone(id string) (model.Reminder, error) {
	r, err := s.GetReminder(id)
	if err != nil {
		return model.Reminder{}, err
	}
	r.Completed = !r.Completed
	return s.UpdateReminder(r)
}

func (s *Store) MarkReminderFired(id string) (model.Reminder, error) {
	r, err := s.GetReminder(id)
	if err != nil {
		return model.Reminder{}, err
	}
	r.Fired = true
	return s.UpdateReminder(r)
}

func (s *Store) DeleteReminder(id string) error {
	existing, err := s.GetReminder(id)
	if err != nil {
		return err
	}
	return os.Remove(existing.FilePath)
}

// --- Search & AI Context ---

func (s *Store) Search(query string) ([]model.SearchResult, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil, nil
	}
	var results []model.SearchResult

	todos, err := s.ListTodos()
	if err != nil {
		return nil, err
	}
	for _, t := range todos {
		haystack := strings.ToLower(t.Title + " " + t.Body + " " + strings.Join(t.Tags, " ") + " " + t.Project)
		if strings.Contains(haystack, q) {
			results = append(results, model.SearchResult{
				Kind:     "todo",
				ID:       t.ID,
				Title:    t.Title,
				Snippet:  firstLine(t.Body),
				FilePath: t.FilePath,
			})
		}
	}

	notes, err := s.ListNotes()
	if err != nil {
		return nil, err
	}
	for _, n := range notes {
		haystack := strings.ToLower(n.Title + " " + n.Body + " " + strings.Join(n.Tags, " "))
		if strings.Contains(haystack, q) {
			results = append(results, model.SearchResult{
				Kind:     "note",
				ID:       n.ID,
				Title:    n.Title,
				Snippet:  firstLine(n.Body),
				FilePath: n.FilePath,
			})
		}
	}
	return results, nil
}

func (s *Store) BuildDailyContext() (model.DailyContext, error) {
	now := time.Now()
	todos, err := s.ListTodos()
	if err != nil {
		return model.DailyContext{}, err
	}
	notes, err := s.ListNotes()
	if err != nil {
		return model.DailyContext{}, err
	}
	alarms, err := s.ListAlarms()
	if err != nil {
		return model.DailyContext{}, err
	}
	reminders, err := s.ListReminders()
	if err != nil {
		return model.DailyContext{}, err
	}

	ctx := model.DailyContext{
		GeneratedAt: now.Round(time.Second),
		DataDir:     s.RootDir,
		Stats: model.Stats{
			TotalTodos:     len(todos),
			TotalNotes:     len(notes),
			TotalAlarms:    len(alarms),
			TotalReminders: len(reminders),
		},
	}

	for _, r := range reminders {
		if !r.Completed {
			ctx.Stats.PendingReminders++
			ctx.UpcomingReminders = append(ctx.UpcomingReminders, r)
		}
	}

	for _, a := range alarms {
		if a.Enabled {
			ctx.Stats.EnabledAlarms++
			ctx.NextAlarms = append(ctx.NextAlarms, a)
		}
	}

	for _, t := range todos {
		if t.IsDone() {
			ctx.Stats.DoneTodos++
			continue
		}
		ctx.Stats.ActiveTodos++
		if t.Priority == model.PriorityHigh || t.Priority == model.PriorityUrgent {
			ctx.Stats.HighPriority++
		}
		if t.IsOverdue(now) {
			ctx.Stats.OverdueTodos++
			ctx.OverdueTodos = append(ctx.OverdueTodos, t)
		} else if t.IsDueToday(now) {
			ctx.TodayTodos = append(ctx.TodayTodos, t)
		}
		ctx.ActiveTodos = append(ctx.ActiveTodos, t)
	}

	for _, n := range notes {
		if n.Pinned {
			ctx.Stats.PinnedNotes++
			ctx.PinnedNotes = append(ctx.PinnedNotes, n)
		}
		if len(ctx.RecentNotes) < 5 {
			ctx.RecentNotes = append(ctx.RecentNotes, n)
		}
	}

	return ctx, nil
}

// --- Frontmatter Helpers ---

func splitFrontmatter(raw string) (fm string, body string, hasFM bool) {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return "", strings.TrimSpace(normalized), false
	}
	rest := normalized[4:]
	idx := strings.Index(rest, "\n---\n")
	if idx == -1 {
		if strings.HasSuffix(rest, "\n---") {
			return rest[:len(rest)-4], "", true
		}
		return "", strings.TrimSpace(normalized), false
	}
	fm = rest[:idx]
	body = strings.TrimSpace(rest[idx+5:])
	return fm, body, true
}

func readNoteFile(path string) (model.Note, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Note{}, err
	}
	info, _ := os.Stat(path)
	fm, body, hasFM := splitFrontmatter(string(data))
	var n model.Note
	if hasFM && strings.TrimSpace(fm) != "" {
		if err := yaml.Unmarshal([]byte(fm), &n); err != nil {
			return model.Note{}, err
		}
	}
	// Graceful fallbacks if an AI or human created a minimal .md file manually
	if n.ID == "" {
		base := strings.TrimSuffix(filepath.Base(path), ".md")
		if parts := strings.SplitN(base, "_", 2); len(parts) == 2 && strings.HasPrefix(parts[0], "n") {
			n.ID = parts[0]
		} else {
			n.ID = base
		}
	}
	if n.Title == "" {
		n.Title = inferTitle(body, filepath.Base(path))
	}
	if n.CreatedAt.IsZero() && info != nil {
		n.CreatedAt = info.ModTime().Round(time.Second)
	}
	if n.UpdatedAt.IsZero() {
		if info != nil {
			n.UpdatedAt = info.ModTime().Round(time.Second)
		} else {
			n.UpdatedAt = n.CreatedAt
		}
	}
	n.Body = body
	n.FilePath = path
	return n, nil
}

func writeNoteFile(n model.Note) error {
	fmBytes, err := yaml.Marshal(n)
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(fmBytes)
	b.WriteString("---\n")
	if strings.TrimSpace(n.Body) != "" {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(n.Body, "\n"))
		b.WriteString("\n")
	}
	return atomicWrite(n.FilePath, []byte(b.String()))
}

func readTodoFile(path string) (model.Todo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Todo{}, err
	}
	info, _ := os.Stat(path)
	fm, body, hasFM := splitFrontmatter(string(data))
	var t model.Todo
	if hasFM && strings.TrimSpace(fm) != "" {
		if err := yaml.Unmarshal([]byte(fm), &t); err != nil {
			return model.Todo{}, err
		}
	}
	if t.ID == "" {
		base := strings.TrimSuffix(filepath.Base(path), ".md")
		if parts := strings.SplitN(base, "_", 2); len(parts) == 2 && strings.HasPrefix(parts[0], "t") {
			t.ID = parts[0]
		} else {
			t.ID = base
		}
	}
	if t.Title == "" {
		t.Title = inferTitle(body, filepath.Base(path))
	}
	if t.Status == "" {
		t.Status = model.StatusTodo
	}
	if t.Priority == "" {
		t.Priority = model.PriorityMedium
	}
	if t.CreatedAt.IsZero() && info != nil {
		t.CreatedAt = info.ModTime().Round(time.Second)
	}
	if t.UpdatedAt.IsZero() {
		if info != nil {
			t.UpdatedAt = info.ModTime().Round(time.Second)
		} else {
			t.UpdatedAt = t.CreatedAt
		}
	}
	t.Body = body
	t.FilePath = path
	return t, nil
}

func writeTodoFile(t model.Todo) error {
	fmBytes, err := yaml.Marshal(t)
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(fmBytes)
	b.WriteString("---\n")
	if strings.TrimSpace(t.Body) != "" {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(t.Body, "\n"))
		b.WriteString("\n")
	}
	return atomicWrite(t.FilePath, []byte(b.String()))
}

func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

func newID(prefix string) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s%s", prefix, hex.EncodeToString(b))
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnumRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 48 {
		s = strings.TrimRight(s[:48], "-")
	}
	if s == "" {
		return "item"
	}
	return s
}

func readAlarmFile(path string) (model.Alarm, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Alarm{}, err
	}
	info, _ := os.Stat(path)
	fm, body, hasFM := splitFrontmatter(string(data))
	var a model.Alarm
	if hasFM && strings.TrimSpace(fm) != "" {
		if err := yaml.Unmarshal([]byte(fm), &a); err != nil {
			return model.Alarm{}, err
		}
	}
	if a.ID == "" {
		base := strings.TrimSuffix(filepath.Base(path), ".md")
		if parts := strings.SplitN(base, "_", 2); len(parts) == 2 && strings.HasPrefix(parts[0], "a") {
			a.ID = parts[0]
		} else {
			a.ID = base
		}
	}
	if a.Title == "" {
		a.Title = inferTitle(body, filepath.Base(path))
	}
	if a.CreatedAt.IsZero() && info != nil {
		a.CreatedAt = info.ModTime().Round(time.Second)
	}
	if a.UpdatedAt.IsZero() {
		if info != nil {
			a.UpdatedAt = info.ModTime().Round(time.Second)
		} else {
			a.UpdatedAt = a.CreatedAt
		}
	}
	a.Body = body
	a.FilePath = path
	return a, nil
}

func writeAlarmFile(a model.Alarm) error {
	fmBytes, err := yaml.Marshal(a)
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(fmBytes)
	b.WriteString("---\n")
	if strings.TrimSpace(a.Body) != "" {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(a.Body, "\n"))
		b.WriteString("\n")
	}
	return atomicWrite(a.FilePath, []byte(b.String()))
}

func readReminderFile(path string) (model.Reminder, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Reminder{}, err
	}
	info, _ := os.Stat(path)
	fm, body, hasFM := splitFrontmatter(string(data))
	var r model.Reminder
	if hasFM && strings.TrimSpace(fm) != "" {
		if err := yaml.Unmarshal([]byte(fm), &r); err != nil {
			return model.Reminder{}, err
		}
	}
	if r.ID == "" {
		base := strings.TrimSuffix(filepath.Base(path), ".md")
		if parts := strings.SplitN(base, "_", 2); len(parts) == 2 && strings.HasPrefix(parts[0], "r") {
			r.ID = parts[0]
		} else {
			r.ID = base
		}
	}
	if r.Title == "" {
		r.Title = inferTitle(body, filepath.Base(path))
	}
	if r.CreatedAt.IsZero() && info != nil {
		r.CreatedAt = info.ModTime().Round(time.Second)
	}
	if r.UpdatedAt.IsZero() {
		if info != nil {
			r.UpdatedAt = info.ModTime().Round(time.Second)
		} else {
			r.UpdatedAt = r.CreatedAt
		}
	}
	r.Body = body
	r.FilePath = path
	return r, nil
}

func writeReminderFile(r model.Reminder) error {
	fmBytes, err := yaml.Marshal(r)
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(fmBytes)
	b.WriteString("---\n")
	if strings.TrimSpace(r.Body) != "" {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(r.Body, "\n"))
		b.WriteString("\n")
	}
	return atomicWrite(r.FilePath, []byte(b.String()))
}

func makeFilename(id, title string) string {
	return fmt.Sprintf("%s_%s.md", id, slugify(title))
}

func inferTitle(body, fallback string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return strings.TrimSpace(strings.TrimLeft(line, "#"))
		}
	}
	return strings.TrimSuffix(fallback, ".md")
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			if len(line) > 100 {
				return line[:100] + "..."
			}
			return line
		}
	}
	return ""
}

func priorityRank(p model.Priority) int {
	switch p {
	case model.PriorityUrgent:
		return 4
	case model.PriorityHigh:
		return 3
	case model.PriorityMedium:
		return 2
	case model.PriorityLow:
		return 1
	default:
		return 0
	}
}
