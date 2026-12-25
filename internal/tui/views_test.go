package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/dipak/torem/internal/model"
	"github.com/dipak/torem/internal/store"
)

func TestResponsiveViewsRenderAtNarrowAndWideSizes(t *testing.T) {
	now := time.Now()
	due := now.Add(3 * time.Hour)
	ctx := model.DailyContext{
		GeneratedAt: now,
		DataDir:     "/tmp/torem",
		ActiveTodos: []model.Todo{{ID: "t1", Title: "Ship design polish", Priority: model.PriorityHigh, Due: &due}},
		NextAlarms:  []model.Alarm{{ID: "a1", Title: "Standup", Time: "09:30", Enabled: true}},
		UpcomingReminders: []model.Reminder{
			{ID: "r1", Title: "Hydrate", RemindAt: now.Add(20 * time.Minute)},
		},
		RecentNotes: []model.Note{{ID: "n1", Title: "Design Notes", Pinned: true, UpdatedAt: now, Body: "# Heading\n\nBody text"}},
		Stats:       model.Stats{ActiveTodos: 1, TotalAlarms: 1, EnabledAlarms: 1, PendingReminders: 1, TotalNotes: 1, PinnedNotes: 1},
	}

	vp := viewport.New(40, 12)
	vp.SetContent(renderMarkdown("# Heading\n\nBody text", 40))

	for _, size := range []struct{ w, h int }{{80, 24}, {120, 40}} {
		if out := renderDashboard(ctx, 0, size.w, size.h); !strings.Contains(out, "Ship design polish") {
			t.Fatalf("dashboard missing todo at %dx%d", size.w, size.h)
		}
		if out := renderTodosView(ctx.ActiveTodos, 0, filterAll, "", false, size.w, size.h); !strings.Contains(out, "Ship design polish") {
			t.Fatalf("todos view missing todo at %dx%d", size.w, size.h)
		}
		if out := renderNotesView(ctx.RecentNotes, 0, "", false, false, vp, size.w, size.h); !strings.Contains(out, "Design Notes") {
			t.Fatalf("notes view missing note at %dx%d", size.w, size.h)
		}
		if out := renderAlarmsView(ctx.NextAlarms, 0, size.w, size.h); !strings.Contains(out, "Standup") {
			t.Fatalf("alarms view missing alarm at %dx%d", size.w, size.h)
		}
		if out := renderRemindersView(ctx.UpcomingReminders, 0, size.w, size.h); !strings.Contains(out, "Hydrate") {
			t.Fatalf("reminders view missing reminder at %dx%d", size.w, size.h)
		}
	}

	// Verify calm empty states render cleanly
	if out := renderTodosView(nil, 0, filterAll, "", false, 80, 24); !strings.Contains(out, "No matching todos") {
		t.Fatalf("expected empty state for todos")
	}
	if out := renderAlarmsView(nil, 0, 80, 24); !strings.Contains(out, "No alarms set") {
		t.Fatalf("expected empty state for alarms")
	}
	if out := renderRemindersView(nil, 0, 80, 24); !strings.Contains(out, "No reminders yet") {
		t.Fatalf("expected empty state for reminders")
	}
}

func TestSafeDeleteRequiresDoublePress(t *testing.T) {
	s, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	m := newModel(s)
	if m.confirmDelete("t123") {
		t.Fatalf("first press should arm confirmation, not delete immediately")
	}
	if m.toastKind != toastWarn {
		t.Fatalf("expected warning toast on first delete press")
	}
	if !m.confirmDelete("t123") {
		t.Fatalf("second press on same ID should confirm delete")
	}
}

func TestThemePresetsAndTransparencyModes(t *testing.T) {
	t.Cleanup(func() { ApplyTheme("mocha", true) })

	for _, th := range BuiltinThemes {
		for _, transparent := range []bool{true, false} {
			applied := ApplyTheme(th.Name, transparent)
			if applied.Name != th.Name {
				t.Fatalf("expected theme %s, got %s", th.Name, applied.Name)
			}
			got, isTransp := CurrentTheme()
			if got.Name != th.Name || isTransp != transparent {
				t.Fatalf("CurrentTheme mismatch: got (%s, %v), want (%s, %v)", got.Name, isTransp, th.Name, transparent)
			}
			out := renderMarkdown("# Heading\n\n`code`", 40)
			if !strings.Contains(out, "Heading") {
				t.Fatalf("renderMarkdown failed for theme %s (transparent=%v)", th.Name, transparent)
			}
		}
	}
}
