package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dipak/torem/internal/model"
)

func TestStoreCRUDAndAIFriendlyFiles(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New store failed: %v", err)
	}

	// Create a note
	note, err := s.CreateNote(model.Note{
		Title:  "AI Assistant Ideas",
		Tags:   []string{"ai", "torem"},
		Pinned: true,
		Body:   "Use markdown + YAML frontmatter so any AI can read & write.",
	})
	if err != nil {
		t.Fatalf("CreateNote failed: %v", err)
	}
	if _, err := os.Stat(note.FilePath); err != nil {
		t.Fatalf("expected note file at %s: %v", note.FilePath, err)
	}

	// Create a todo
	due := time.Now().Add(2 * time.Hour)
	todo, err := s.CreateTodo(model.Todo{
		Title:    "Ship v1 TUI",
		Priority: model.PriorityHigh,
		Due:      &due,
		Tags:     []string{"release"},
	})
	if err != nil {
		t.Fatalf("CreateTodo failed: %v", err)
	}

	// Drop a raw Markdown file without frontmatter (simulating an AI writing directly)
	rawPath := filepath.Join(s.NotesDir(), "raw-ai-note.md")
	if err := os.WriteFile(rawPath, []byte("# Quick AI Note\n\nWritten directly by an agent."), 0o644); err != nil {
		t.Fatalf("write raw note: %v", err)
	}

	notes, err := s.ListNotes()
	if err != nil {
		t.Fatalf("ListNotes failed: %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("expected 2 notes, got %d", len(notes))
	}
	if !notes[0].Pinned || notes[0].ID != note.ID {
		t.Fatalf("expected pinned note first, got %+v", notes[0])
	}

	// Toggle todo done
	toggled, err := s.ToggleTodoDone(todo.ID)
	if err != nil {
		t.Fatalf("ToggleTodoDone failed: %v", err)
	}
	if !toggled.IsDone() || toggled.CompletedAt == nil {
		t.Fatalf("expected todo to be marked done with CompletedAt")
	}

	// Search
	results, err := s.Search("frontmatter")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) != 1 || results[0].ID != note.ID {
		t.Fatalf("unexpected search results: %+v", results)
	}

	// BuildDailyContext
	ctx, err := s.BuildDailyContext()
	if err != nil {
		t.Fatalf("BuildDailyContext failed: %v", err)
	}
	if ctx.Stats.TotalNotes != 2 || ctx.Stats.DoneTodos != 1 {
		t.Fatalf("unexpected context stats: %+v", ctx.Stats)
	}
}
