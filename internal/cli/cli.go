package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/dipak/torem/internal/config"
	"github.com/dipak/torem/internal/model"
	"github.com/dipak/torem/internal/notify"
	"github.com/dipak/torem/internal/store"
	"github.com/dipak/torem/internal/tui"
)

// Run executes CLI subcommands (todo, note, context, search, notify).
func Run(s *store.Store, args []string) int {
	if len(args) == 0 {
		PrintHelp(os.Stdout)
		return 0
	}

	switch args[0] {
	case "context":
		return runContext(s, args[1:])
	case "todo", "todos":
		return runTodo(s, args[1:])
	case "note", "notes":
		return runNote(s, args[1:])
	case "search":
		return runSearch(s, args[1:])
	case "alarm", "alarms":
		return runAlarm(s, args[1:])
	case "reminder", "reminders":
		return runReminder(s, args[1:])
	case "daemon":
		return runDaemon(s)
	case "banner":
		return runBanner(s)
	case "theme":
		return runTheme(args[1:])
	case "notify":
		return runNotify(args[1:])
	case "help", "-h", "--help":
		PrintHelp(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", args[0])
		PrintHelp(os.Stderr)
		return 2
	}
}

func PrintHelp(w io.Writer) {
	fmt.Fprintln(w, `torem — Personal Assistant TUI & AI-Ready Workspace

Usage:
  torem                       Launch interactive TUI
  torem banner                Print compact dashboard (great for ~/.bashrc / ~/.zshrc)
  torem daemon                Run background alarm watcher + desktop notifications
  torem mcp                   Start MCP stdio server for AI assistants
  torem context [--json]      Show today's context (todos, alarms, notes, stats)
  torem theme [list|set ...]  View or change TUI & banner theme / transparency
  torem search <query> [--json]

Alarm commands:
  torem alarm list [--json]
  torem alarm add <HH:MM> <title> [--days mon,tue,...|daily|weekdays|once] [--sound=true|false] [--json]
  torem alarm toggle <id> [--json]
  torem alarm delete <id> [--json]

Reminder commands:
  torem reminder list [--json]
  torem reminder add <when> <title> [--tags a,b] [--sound=true|false] [--json]
                     (when: 'in 30m', '14:30', 'YYYY-MM-DD HH:MM', or RFC3339)
  torem reminder done <id> [--json]
  torem reminder delete <id> [--json]

Todo commands:
  torem todo list [--status todo|in_progress|done] [--priority ...] [--json]
  torem todo add <title> [--priority low|medium|high|urgent] [--due YYYY-MM-DD] [--tags a,b] [--project name] [--body text] [--json]
  torem todo done <id> [--json]
  torem todo update <id> [--title ...] [--status ...] [--priority ...] [--due ...] [--tags ...] [--body ...] [--json]
  torem todo delete <id> [--json]

Note commands:
  torem note list [--pinned] [--tag name] [--json]
  torem note get <id-or-title> [--json]
  torem note add <title> [--tags a,b] [--pinned] [--body text] [--json]
  torem note update <id> [--title ...] [--tags ...] [--pinned=true|false] [--body ...] [--json]
  torem note delete <id> [--json]

Notification test (v2 daemon foundation):
  torem notify <title> <body>`)
}

func runContext(s *store.Store, args []string) int {
	fs := flag.NewFlagSet("context", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	if err := parseFlags(fs, args); err != nil {
		return 2
	}
	ctx, err := s.BuildDailyContext()
	if err != nil {
		return fail(err)
	}
	if *asJSON {
		return printJSON(ctx)
	}
	fmt.Printf("Torem Context (%s)\n", ctx.GeneratedAt.Format("Mon, 02 Jan 2006 15:04"))
	fmt.Printf("Data Dir: %s\n", ctx.DataDir)
	fmt.Printf("Todos: %d active (%d overdue, %d high/urgent) | %d done\n",
		ctx.Stats.ActiveTodos, ctx.Stats.OverdueTodos, ctx.Stats.HighPriority, ctx.Stats.DoneTodos)
	fmt.Printf("Notes: %d total (%d pinned)\n\n", ctx.Stats.TotalNotes, ctx.Stats.PinnedNotes)

	if len(ctx.OverdueTodos) > 0 {
		fmt.Println("Overdue:")
		for _, t := range ctx.OverdueTodos {
			fmt.Printf("  [%s] %s (%s)\n", t.ID, t.Title, t.Priority)
		}
		fmt.Println()
	}
	if len(ctx.TodayTodos) > 0 {
		fmt.Println("Due Today:")
		for _, t := range ctx.TodayTodos {
			fmt.Printf("  [%s] %s (%s)\n", t.ID, t.Title, t.Priority)
		}
		fmt.Println()
	}
	if len(ctx.PinnedNotes) > 0 {
		fmt.Println("Pinned Notes:")
		for _, n := range ctx.PinnedNotes {
			fmt.Printf("  [%s] %s\n", n.ID, n.Title)
		}
	}
	return 0
}

func runTodo(s *store.Store, args []string) int {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("todo list", flag.ContinueOnError)
		status := fs.String("status", "", "filter by status")
		priority := fs.String("priority", "", "filter by priority")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		todos, err := s.ListTodos()
		if err != nil {
			return fail(err)
		}
		var filtered []model.Todo
		for _, t := range todos {
			if *status != "" && string(t.Status) != *status {
				continue
			}
			if *priority != "" && string(t.Priority) != *priority {
				continue
			}
			filtered = append(filtered, t)
		}
		if *asJSON {
			return printJSON(filtered)
		}
		if len(filtered) == 0 {
			fmt.Println("No todos found.")
			return 0
		}
		for _, t := range filtered {
			mark := "[ ]"
			if t.IsDone() {
				mark = "[x]"
			}
			dueStr := ""
			if t.Due != nil {
				dueStr = " due:" + t.Due.Local().Format("2006-01-02")
			}
			fmt.Printf("%s %-9s %-7s %s%s\n", mark, t.ID, t.Priority, t.Title, dueStr)
		}
		return 0

	case "add":
		fs := flag.NewFlagSet("todo add", flag.ContinueOnError)
		priority := fs.String("priority", "medium", "low|medium|high|urgent")
		dueStr := fs.String("due", "", "due date (YYYY-MM-DD or RFC3339)")
		tagsStr := fs.String("tags", "", "comma-separated tags")
		project := fs.String("project", "", "project name")
		body := fs.String("body", "", "markdown body")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		title := strings.TrimSpace(strings.Join(fs.Args(), " "))
		if title == "" {
			return fail(fmt.Errorf("usage: torem todo add <title>"))
		}
		due, err := parseDue(*dueStr)
		if err != nil {
			return fail(err)
		}
		t, err := s.CreateTodo(model.Todo{
			Title:    title,
			Priority: model.Priority(*priority),
			Due:      due,
			Tags:     splitCSV(*tagsStr),
			Project:  *project,
			Body:     *body,
		})
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(t)
		}
		fmt.Printf("Created todo %s: %s (%s)\n", t.ID, t.Title, t.FilePath)
		return 0

	case "done":
		fs := flag.NewFlagSet("todo done", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem todo done <id>"))
		}
		t, err := s.GetTodo(fs.Arg(0))
		if err != nil {
			return fail(err)
		}
		t.Status = model.StatusDone
		updated, err := s.UpdateTodo(t)
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(updated)
		}
		fmt.Printf("Completed todo %s: %s\n", updated.ID, updated.Title)
		return 0

	case "update":
		fs := flag.NewFlagSet("todo update", flag.ContinueOnError)
		title := fs.String("title", "", "new title")
		status := fs.String("status", "", "todo|in_progress|done")
		priority := fs.String("priority", "", "low|medium|high|urgent")
		dueStr := fs.String("due", "", "due date (YYYY-MM-DD, RFC3339, or 'none')")
		tagsStr := fs.String("tags", "", "comma-separated tags")
		body := fs.String("body", "", "markdown body")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem todo update <id> [flags]"))
		}
		t, err := s.GetTodo(fs.Arg(0))
		if err != nil {
			return fail(err)
		}
		if *title != "" {
			t.Title = *title
		}
		if *status != "" {
			t.Status = model.TodoStatus(*status)
		}
		if *priority != "" {
			t.Priority = model.Priority(*priority)
		}
		if *dueStr == "none" {
			t.Due = nil
		} else if *dueStr != "" {
			due, err := parseDue(*dueStr)
			if err != nil {
				return fail(err)
			}
			t.Due = due
		}
		if *tagsStr != "" {
			t.Tags = splitCSV(*tagsStr)
		}
		if *body != "" {
			t.Body = *body
		}
		updated, err := s.UpdateTodo(t)
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(updated)
		}
		fmt.Printf("Updated todo %s: %s\n", updated.ID, updated.Title)
		return 0

	case "delete":
		fs := flag.NewFlagSet("todo delete", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem todo delete <id>"))
		}
		if err := s.DeleteTodo(fs.Arg(0)); err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(map[string]any{"deleted": fs.Arg(0)})
		}
		fmt.Printf("Deleted todo %s\n", fs.Arg(0))
		return 0

	default:
		return fail(fmt.Errorf("unknown todo subcommand: %s", args[0]))
	}
}

func runNote(s *store.Store, args []string) int {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("note list", flag.ContinueOnError)
		pinned := fs.Bool("pinned", false, "only pinned notes")
		tag := fs.String("tag", "", "filter by tag")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		notes, err := s.ListNotes()
		if err != nil {
			return fail(err)
		}
		var filtered []model.Note
		for _, n := range notes {
			if *pinned && !n.Pinned {
				continue
			}
			if *tag != "" && !containsFold(n.Tags, *tag) {
				continue
			}
			filtered = append(filtered, n)
		}
		if *asJSON {
			return printJSON(filtered)
		}
		if len(filtered) == 0 {
			fmt.Println("No notes found.")
			return 0
		}
		for _, n := range filtered {
			pin := " "
			if n.Pinned {
				pin = "*"
			}
			fmt.Printf("%s %-9s %-36s [%s]\n", pin, n.ID, n.Title, strings.Join(n.Tags, ", "))
		}
		return 0

	case "get":
		fs := flag.NewFlagSet("note get", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem note get <id-or-title>"))
		}
		n, err := s.GetNote(strings.Join(fs.Args(), " "))
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(n)
		}
		fmt.Printf("# %s (%s)\nTags: %s\nFile: %s\n\n%s\n", n.Title, n.ID, strings.Join(n.Tags, ", "), n.FilePath, n.Body)
		return 0

	case "add":
		fs := flag.NewFlagSet("note add", flag.ContinueOnError)
		tagsStr := fs.String("tags", "", "comma-separated tags")
		pinned := fs.Bool("pinned", false, "pin note")
		body := fs.String("body", "", "markdown body")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		title := strings.TrimSpace(strings.Join(fs.Args(), " "))
		if title == "" {
			return fail(fmt.Errorf("usage: torem note add <title>"))
		}
		n, err := s.CreateNote(model.Note{
			Title:  title,
			Tags:   splitCSV(*tagsStr),
			Pinned: *pinned,
			Body:   *body,
		})
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(n)
		}
		fmt.Printf("Created note %s: %s (%s)\n", n.ID, n.Title, n.FilePath)
		return 0

	case "update":
		fs := flag.NewFlagSet("note update", flag.ContinueOnError)
		title := fs.String("title", "", "new title")
		tagsStr := fs.String("tags", "", "comma-separated tags")
		pinned := fs.String("pinned", "", "true|false")
		body := fs.String("body", "", "markdown body")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem note update <id> [flags]"))
		}
		n, err := s.GetNote(fs.Arg(0))
		if err != nil {
			return fail(err)
		}
		if *title != "" {
			n.Title = *title
		}
		if *tagsStr != "" {
			n.Tags = splitCSV(*tagsStr)
		}
		if *pinned == "true" {
			n.Pinned = true
		} else if *pinned == "false" {
			n.Pinned = false
		}
		if *body != "" {
			n.Body = *body
		}
		updated, err := s.UpdateNote(n)
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(updated)
		}
		fmt.Printf("Updated note %s: %s\n", updated.ID, updated.Title)
		return 0

	case "delete":
		fs := flag.NewFlagSet("note delete", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem note delete <id>"))
		}
		if err := s.DeleteNote(fs.Arg(0)); err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(map[string]any{"deleted": fs.Arg(0)})
		}
		fmt.Printf("Deleted note %s\n", fs.Arg(0))
		return 0

	default:
		return fail(fmt.Errorf("unknown note subcommand: %s", args[0]))
	}
}

func runSearch(s *store.Store, args []string) int {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	if err := parseFlags(fs, args); err != nil {
		return 2
	}
	q := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if q == "" {
		return fail(fmt.Errorf("usage: torem search <query>"))
	}
	results, err := s.Search(q)
	if err != nil {
		return fail(err)
	}
	if *asJSON {
		return printJSON(results)
	}
	if len(results) == 0 {
		fmt.Println("No matches.")
		return 0
	}
	for _, r := range results {
		fmt.Printf("[%s] %-9s %s\n", r.Kind, r.ID, r.Title)
	}
	return 0
}

func runAlarm(s *store.Store, args []string) int {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("alarm list", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		alarms, err := s.ListAlarms()
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(alarms)
		}
		if len(alarms) == 0 {
			fmt.Println("No alarms configured.")
			return 0
		}
		for _, a := range alarms {
			state := "OFF"
			if a.Enabled {
				state = "ON "
			}
			fmt.Printf("[%s] %-9s %-5s %-22s (%s)\n", state, a.ID, a.Time, a.Title, strings.Join(a.Days, ","))
		}
		return 0

	case "add":
		fs := flag.NewFlagSet("alarm add", flag.ContinueOnError)
		daysStr := fs.String("days", "daily", "comma-separated days (mon,tue,... or daily/weekdays/once)")
		sound := fs.Bool("sound", true, "play sound when firing")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() < 2 {
			return fail(fmt.Errorf("usage: torem alarm add <HH:MM> <title>"))
		}
		timeStr := fs.Arg(0)
		title := strings.TrimSpace(strings.Join(fs.Args()[1:], " "))
		a, err := s.CreateAlarm(model.Alarm{
			Title:   title,
			Time:    timeStr,
			Days:    splitCSV(*daysStr),
			Enabled: true,
			Sound:   *sound,
		})
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(a)
		}
		fmt.Printf("Created alarm %s: %s at %s (%s)\n", a.ID, a.Title, a.Time, a.FilePath)
		return 0

	case "toggle":
		fs := flag.NewFlagSet("alarm toggle", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem alarm toggle <id>"))
		}
		a, err := s.ToggleAlarm(fs.Arg(0))
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(a)
		}
		state := "disabled"
		if a.Enabled {
			state = "enabled"
		}
		fmt.Printf("Alarm %s (%s) %s\n", a.ID, a.Title, state)
		return 0

	case "delete":
		fs := flag.NewFlagSet("alarm delete", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem alarm delete <id>"))
		}
		if err := s.DeleteAlarm(fs.Arg(0)); err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(map[string]any{"deleted": fs.Arg(0)})
		}
		fmt.Printf("Deleted alarm %s\n", fs.Arg(0))
		return 0

	default:
		return fail(fmt.Errorf("unknown alarm subcommand: %s", args[0]))
	}
}

func runReminder(s *store.Store, args []string) int {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("reminder list", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		reminders, err := s.ListReminders()
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(reminders)
		}
		if len(reminders) == 0 {
			fmt.Println("No reminders found.")
			return 0
		}
		for _, r := range reminders {
			mark := "[ ]"
			if r.Completed {
				mark = "[x]"
			}
			fmt.Printf("%s %-9s %-16s %s\n", mark, r.ID, r.RemindAt.Local().Format("2006-01-02 15:04"), r.Title)
		}
		return 0

	case "add":
		fs := flag.NewFlagSet("reminder add", flag.ContinueOnError)
		tagsStr := fs.String("tags", "", "comma-separated tags")
		sound := fs.Bool("sound", true, "play sound when firing")
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() < 2 {
			return fail(fmt.Errorf("usage: torem reminder add <when> <title>"))
		}
		when, err := store.ParseReminderTime(fs.Arg(0), time.Now())
		if err != nil {
			return fail(err)
		}
		title := strings.TrimSpace(strings.Join(fs.Args()[1:], " "))
		r, err := s.CreateReminder(model.Reminder{
			Title:    title,
			RemindAt: when,
			Tags:     splitCSV(*tagsStr),
			Sound:    *sound,
		})
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(r)
		}
		fmt.Printf("Created reminder %s: %s at %s (%s)\n", r.ID, r.Title, r.RemindAt.Local().Format("2006-01-02 15:04"), r.FilePath)
		return 0

	case "done":
		fs := flag.NewFlagSet("reminder done", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem reminder done <id>"))
		}
		r, err := s.GetReminder(fs.Arg(0))
		if err != nil {
			return fail(err)
		}
		r.Completed = true
		updated, err := s.UpdateReminder(r)
		if err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(updated)
		}
		fmt.Printf("Completed reminder %s: %s\n", updated.ID, updated.Title)
		return 0

	case "delete":
		fs := flag.NewFlagSet("reminder delete", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() == 0 {
			return fail(fmt.Errorf("usage: torem reminder delete <id>"))
		}
		if err := s.DeleteReminder(fs.Arg(0)); err != nil {
			return fail(err)
		}
		if *asJSON {
			return printJSON(map[string]any{"deleted": fs.Arg(0)})
		}
		fmt.Printf("Deleted reminder %s\n", fs.Arg(0))
		return 0

	default:
		return fail(fmt.Errorf("unknown reminder subcommand: %s", args[0]))
	}
}

func runDaemon(s *store.Store) int {
	fmt.Printf("Torem daemon started (watching alarms & reminders in %s)\n", s.RootDir)
	check := func() {
		now := time.Now()
		if alarms, err := s.ListAlarms(); err == nil {
			today := now.Local().Format("2006-01-02")
			for _, a := range alarms {
				if a.ShouldFireAt(now) {
					_ = notify.SendUrgent("⏰ Alarm: "+a.Title, fmt.Sprintf("Scheduled for %s", a.Time), a.Sound)
					_, _ = s.MarkAlarmFired(a.ID, today)
				}
			}
		}
		if reminders, err := s.ListReminders(); err == nil {
			for _, r := range reminders {
				if r.ShouldFireAt(now) {
					_ = notify.SendUrgent("🔔 Reminder: "+r.Title, fmt.Sprintf("Due at %s", r.RemindAt.Local().Format("15:04")), r.Sound)
					_, _ = s.MarkReminderFired(r.ID)
				}
			}
		}
	}
	check()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		check()
	}
	return 0
}

func runTheme(args []string) int {
	cfg := config.Load()
	if len(args) == 0 || args[0] == "list" {
		fs := flag.NewFlagSet("theme list", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "output JSON")
		if err := parseFlags(fs, args); err != nil {
			return 2
		}
		if *asJSON {
			return printJSON(map[string]any{
				"active":      cfg,
				"themes":      tui.BuiltinThemes,
				"config_path": func() string { p, _ := config.FilePath(); return p }(),
			})
		}
		fmt.Printf("Active: %s (transparent=%v)\n\nAvailable themes:\n", cfg.Theme, cfg.Transparent)
		for _, th := range tui.BuiltinThemes {
			mark := " "
			if th.Name == cfg.Theme {
				mark = "*"
			}
			fmt.Printf("  %s %-12s %s\n", mark, th.Name, th.Label)
		}
		fmt.Println("\nUsage: torem theme set <name> [--transparent=true|false]")
		return 0
	}

	if args[0] == "set" {
		fs := flag.NewFlagSet("theme set", flag.ContinueOnError)
		transparent := fs.String("transparent", "", "true|false")
		if err := parseFlags(fs, args[1:]); err != nil {
			return 2
		}
		if fs.NArg() > 0 {
			cfg.Theme = tui.ThemeByName(fs.Arg(0)).Name
		}
		if *transparent == "true" {
			cfg.Transparent = true
		} else if *transparent == "false" {
			cfg.Transparent = false
		}
		if err := config.Save(cfg); err != nil {
			return fail(err)
		}
		fmt.Printf("Saved theme=%s transparent=%v\n", cfg.Theme, cfg.Transparent)
		return 0
	}

	return fail(fmt.Errorf("unknown theme subcommand: %s", args[0]))
}

func runNotify(args []string) int {
	if len(args) < 1 {
		return fail(fmt.Errorf("usage: torem notify <title> [body]"))
	}
	title := args[0]
	body := ""
	if len(args) > 1 {
		body = strings.Join(args[1:], " ")
	}
	if err := notify.Send(title, body); err != nil {
		return fail(err)
	}
	return 0
}

func printJSON(v any) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fail(err)
	}
	return 0
}

func fail(err error) int {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	return 1
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func containsFold(items []string, target string) bool {
	for _, item := range items {
		if strings.EqualFold(item, target) {
			return true
		}
	}
	return false
}

// parseFlags allows flags to appear before or after positional arguments.
func parseFlags(fs *flag.FlagSet, args []string) error {
	var flagArgs, posArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			posArgs = append(posArgs, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flagArgs = append(flagArgs, a)
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq != -1 {
				continue
			}
			if f := fs.Lookup(name); f != nil {
				// Bool flags don't consume the next arg unless using '='
				type boolFlag interface{ IsBoolFlag() bool }
				if bf, ok := f.Value.(boolFlag); ok && bf.IsBoolFlag() {
					continue
				}
				if i+1 < len(args) {
					i++
					flagArgs = append(flagArgs, args[i])
				}
			}
		} else {
			posArgs = append(posArgs, a)
		}
	}
	return fs.Parse(append(flagArgs, posArgs...))
}

func parseDue(s string) (*time.Time, error) {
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
	return nil, fmt.Errorf("invalid due date %q (expected YYYY-MM-DD, 'YYYY-MM-DD HH:MM', or RFC3339)", s)
}
