package model

import (
	"fmt"
	"strings"
	"time"
)

// Priority represents the urgency/importance of a todo item.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// TodoStatus represents the completion state of a todo item.
type TodoStatus string

const (
	StatusTodo       TodoStatus = "todo"
	StatusInProgress TodoStatus = "in_progress"
	StatusDone       TodoStatus = "done"
)

// Todo represents a task stored as a Markdown file with YAML frontmatter.
type Todo struct {
	ID          string     `yaml:"id" json:"id"`
	Title       string     `yaml:"title" json:"title"`
	Status      TodoStatus `yaml:"status" json:"status"`
	Priority    Priority   `yaml:"priority" json:"priority"`
	Due         *time.Time `yaml:"due,omitempty" json:"due,omitempty"`
	Tags        []string   `yaml:"tags,omitempty" json:"tags,omitempty"`
	Project     string     `yaml:"project,omitempty" json:"project,omitempty"`
	CreatedAt   time.Time  `yaml:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `yaml:"updated_at" json:"updated_at"`
	CompletedAt *time.Time `yaml:"completed_at,omitempty" json:"completed_at,omitempty"`
	Body        string     `yaml:"-" json:"body,omitempty"`
	FilePath    string     `yaml:"-" json:"file_path"`
}

// IsDone returns true if the todo is completed.
func (t Todo) IsDone() bool {
	return t.Status == StatusDone
}

// IsOverdue returns true if the todo is not done and its due time is in the past.
func (t Todo) IsOverdue(now time.Time) bool {
	if t.IsDone() || t.Due == nil {
		return false
	}
	return t.Due.Before(now)
}

// IsDueToday returns true if the todo is due on the same calendar day as now.
func (t Todo) IsDueToday(now time.Time) bool {
	if t.Due == nil {
		return false
	}
	y1, m1, d1 := t.Due.Local().Date()
	y2, m2, d2 := now.Local().Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// Note represents a personal note stored as a Markdown file with YAML frontmatter.
type Note struct {
	ID        string    `yaml:"id" json:"id"`
	Title     string    `yaml:"title" json:"title"`
	Tags      []string  `yaml:"tags,omitempty" json:"tags,omitempty"`
	Pinned    bool      `yaml:"pinned,omitempty" json:"pinned"`
	CreatedAt time.Time `yaml:"created_at" json:"created_at"`
	UpdatedAt time.Time `yaml:"updated_at" json:"updated_at"`
	Body      string    `yaml:"-" json:"body"`
	FilePath  string    `yaml:"-" json:"file_path"`
}

// Alarm represents a scheduled alarm stored as a Markdown file with YAML frontmatter.
type Alarm struct {
	ID        string    `yaml:"id" json:"id"`
	Title     string    `yaml:"title" json:"title"`
	Time      string    `yaml:"time" json:"time"` // 24h "HH:MM"
	Days      []string  `yaml:"days,omitempty" json:"days,omitempty"` // mon,tue,wed,thu,fri,sat,sun or daily/once
	Enabled   bool      `yaml:"enabled" json:"enabled"`
	Sound     bool      `yaml:"sound,omitempty" json:"sound"`
	LastFired string    `yaml:"last_fired,omitempty" json:"last_fired,omitempty"` // YYYY-MM-DD
	CreatedAt time.Time `yaml:"created_at" json:"created_at"`
	UpdatedAt time.Time `yaml:"updated_at" json:"updated_at"`
	Body      string    `yaml:"-" json:"body,omitempty"`
	FilePath  string    `yaml:"-" json:"file_path"`
}

// ParseTime returns the hour and minute of the alarm.
func (a Alarm) ParseTime() (hour, minute int, err error) {
	var h, m int
	if _, err := fmt.Sscanf(strings.TrimSpace(a.Time), "%d:%d", &h, &m); err != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, fmt.Errorf("invalid alarm time %q (expected HH:MM)", a.Time)
	}
	return h, m, nil
}

// MatchesWeekday returns true if the alarm is scheduled to fire on the given weekday.
func (a Alarm) MatchesWeekday(wd time.Weekday) bool {
	if len(a.Days) == 0 {
		return true
	}
	target := strings.ToLower(wd.String()[:3])
	for _, d := range a.Days {
		dl := strings.ToLower(strings.TrimSpace(d))
		if dl == "daily" || dl == "everyday" || dl == "once" || dl == target {
			return true
		}
		if dl == "weekdays" && wd >= time.Monday && wd <= time.Friday {
			return true
		}
		if dl == "weekends" && (wd == time.Saturday || wd == time.Sunday) {
			return true
		}
	}
	return false
}

// NextFireTime computes the next upcoming fire time for an enabled alarm.
func (a Alarm) NextFireTime(now time.Time) (time.Time, bool) {
	if !a.Enabled {
		return time.Time{}, false
	}
	h, m, err := a.ParseTime()
	if err != nil {
		return time.Time{}, false
	}
	loc := now.Location()
	for offset := 0; offset <= 7; offset++ {
		day := now.AddDate(0, 0, offset)
		candidate := time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, loc)
		if !candidate.After(now) {
			continue
		}
		if a.MatchesWeekday(candidate.Weekday()) {
			return candidate, true
		}
	}
	return time.Time{}, false
}

// ShouldFireAt returns true if the alarm should fire at now's minute and hasn't fired today.
func (a Alarm) ShouldFireAt(now time.Time) bool {
	if !a.Enabled {
		return false
	}
	h, m, err := a.ParseTime()
	if err != nil {
		return false
	}
	local := now.Local()
	if local.Hour() != h || local.Minute() != m {
		return false
	}
	if !a.MatchesWeekday(local.Weekday()) {
		return false
	}
	today := local.Format("2006-01-02")
	return a.LastFired != today
}

// Reminder represents a one-off scheduled reminder stored as a Markdown file with YAML frontmatter.
type Reminder struct {
	ID        string    `yaml:"id" json:"id"`
	Title     string    `yaml:"title" json:"title"`
	RemindAt  time.Time `yaml:"remind_at" json:"remind_at"`
	Completed bool      `yaml:"completed" json:"completed"`
	Fired     bool      `yaml:"fired,omitempty" json:"fired,omitempty"`
	Sound     bool      `yaml:"sound,omitempty" json:"sound"`
	Tags      []string  `yaml:"tags,omitempty" json:"tags,omitempty"`
	CreatedAt time.Time `yaml:"created_at" json:"created_at"`
	UpdatedAt time.Time `yaml:"updated_at" json:"updated_at"`
	Body      string    `yaml:"-" json:"body,omitempty"`
	FilePath  string    `yaml:"-" json:"file_path"`
}

// IsOverdue returns true if the reminder is not completed and RemindAt is in the past.
func (r Reminder) IsOverdue(now time.Time) bool {
	return !r.Completed && r.RemindAt.Before(now)
}

// ShouldFireAt returns true if the reminder is due now and hasn't fired or been completed yet.
func (r Reminder) ShouldFireAt(now time.Time) bool {
	return !r.Completed && !r.Fired && !r.RemindAt.After(now)
}

// SearchResult represents a unified search hit across notes and todos.
type SearchResult struct {
	Kind     string `json:"kind"` // "todo" or "note"
	ID       string `json:"id"`
	Title    string `json:"title"`
	Snippet  string `json:"snippet,omitempty"`
	FilePath string `json:"file_path"`
}

// DailyContext provides a compact, AI-friendly snapshot of the user's workspace.
type DailyContext struct {
	GeneratedAt       time.Time  `json:"generated_at"`
	DataDir           string     `json:"data_dir"`
	NextAlarms        []Alarm    `json:"next_alarms"`
	UpcomingReminders []Reminder `json:"upcoming_reminders"`
	OverdueTodos      []Todo     `json:"overdue_todos"`
	TodayTodos        []Todo     `json:"today_todos"`
	ActiveTodos       []Todo     `json:"active_todos"`
	PinnedNotes       []Note     `json:"pinned_notes"`
	RecentNotes       []Note     `json:"recent_notes"`
	Stats             Stats      `json:"stats"`
}

// Stats summarizes counts for the dashboard and AI context.
type Stats struct {
	TotalTodos       int `json:"total_todos"`
	ActiveTodos      int `json:"active_todos"`
	DoneTodos        int `json:"done_todos"`
	OverdueTodos     int `json:"overdue_todos"`
	HighPriority     int `json:"high_priority"`
	TotalNotes       int `json:"total_notes"`
	PinnedNotes      int `json:"pinned_notes"`
	TotalAlarms      int `json:"total_alarms"`
	EnabledAlarms    int `json:"enabled_alarms"`
	TotalReminders   int `json:"total_reminders"`
	PendingReminders int `json:"pending_reminders"`
}
