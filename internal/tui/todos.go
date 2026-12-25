package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/model"
)

type todoFilter int

const (
	filterAll todoFilter = iota
	filterActive
	filterDone
	filterHigh
)

func (f todoFilter) Label() string {
	switch f {
	case filterActive:
		return "Active"
	case filterDone:
		return "Done"
	case filterHigh:
		return "High+"
	default:
		return "All"
	}
}

func filterTodos(todos []model.Todo, f todoFilter, query string) []model.Todo {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []model.Todo
	for _, t := range todos {
		switch f {
		case filterActive:
			if t.IsDone() {
				continue
			}
		case filterDone:
			if !t.IsDone() {
				continue
			}
		case filterHigh:
			if t.IsDone() || (t.Priority != model.PriorityHigh && t.Priority != model.PriorityUrgent) {
				continue
			}
		}
		if q != "" {
			hay := strings.ToLower(t.Title + " " + t.Body + " " + strings.Join(t.Tags, " ") + " " + t.Project)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, t)
	}
	return out
}

func renderTodosView(todos []model.Todo, cursor int, f todoFilter, searchQuery string, searching bool, width, height int) string {
	// Filter pills bar
	var pills []string
	for _, candidate := range []todoFilter{filterAll, filterActive, filterDone, filterHigh} {
		if candidate == f {
			pills = append(pills, styleTabActive.Render(candidate.Label()))
		} else {
			pills = append(pills, styleTabInactive.Render(candidate.Label()))
		}
	}
	searchDisplay := styleMuted.Render("  / search")
	if searching || searchQuery != "" {
		searchDisplay = lipgloss.NewStyle().Foreground(colTeal).Render("  Search: " + searchQuery)
		if searching {
			searchDisplay += lipgloss.NewStyle().Foreground(colLavender).Render("▌")
		}
	}
	topBar := lipgloss.JoinHorizontal(lipgloss.Center, append(pills, searchDisplay)...)

	stacked := width < 90
	leftW := max(34, width*52/100)
	rightW := max(28, width-leftW-4)
	paneH := max(10, height-9)
	if stacked {
		leftW = max(32, width-2)
		rightW = leftW
		paneH = max(7, (height-10)/2)
	}

	// Left: Todo list
	var listLines []string
	listLines = append(listLines, styleSectionTitle.Render(fmt.Sprintf("Todos (%d)", len(todos))))
	listLines = append(listLines, "")
	if len(todos) == 0 {
		listLines = append(listLines, renderEmptyState("✓", "No matching todos", "Press 'a' to create one or 'f' to switch filters", leftW-6, paneH-5))
	} else {
		maxRows := max(4, paneH-4)
		start := 0
		if cursor >= maxRows {
			start = cursor - maxRows + 1
		}
		end := min(len(todos), start+maxRows)
		now := time.Now()
		for i := start; i < end; i++ {
			t := todos[i]
			icon := renderTodoStatusIcon(t)
			badge := renderPriorityBadge(t.Priority)
			titleText := truncate(t.Title, max(12, leftW-28))
			if t.IsDone() {
				titleText = lipgloss.NewStyle().Foreground(colMuted).Strikethrough(true).Render(titleText)
			}
			due := ""
			if t.Due != nil {
				if t.IsOverdue(now) {
					due = lipgloss.NewStyle().Foreground(colRed).Render(" !" + t.Due.Local().Format("Jan 02"))
				} else {
					due = styleMuted.Render(" " + t.Due.Local().Format("Jan 02"))
				}
			}
			prefix := " "
			if i == cursor {
				prefix = styleCursorBar
				if !t.IsDone() {
					titleText = styleSelectedRow.Render(titleText)
				}
			}
			row := fmt.Sprintf("%s %s %s %s%s", prefix, icon, badge, titleText, due)
			listLines = append(listLines, row)
		}
	}
	leftPane := styleCardFocused.Width(leftW).Height(paneH).Render(strings.Join(listLines, "\n"))

	// Right: Selected Todo detail
	var detailLines []string
	if len(todos) > 0 && cursor >= 0 && cursor < len(todos) {
		t := todos[cursor]
		detailLines = append(detailLines, styleSectionTitle.Render(t.Title))
		detailLines = append(detailLines, "")
		detailLines = append(detailLines, fmt.Sprintf("%s  Status: %s", renderPriorityBadge(t.Priority), styleText.Render(string(t.Status))))
		if t.Due != nil {
			detailLines = append(detailLines, styleSubtext.Render("Due:     "+t.Due.Local().Format("Mon, 02 Jan 2006 15:04")))
		}
		if t.Project != "" {
			detailLines = append(detailLines, styleSubtext.Render("Project: "+t.Project))
		}
		if len(t.Tags) > 0 {
			detailLines = append(detailLines, "Tags:    "+renderTags(t.Tags))
		}
		detailLines = append(detailLines, styleMuted.Render("ID:      "+t.ID))
		detailLines = append(detailLines, styleMuted.Render("File:    "+truncate(t.FilePath, max(16, rightW-14))))
		detailLines = append(detailLines, "")
		detailLines = append(detailLines, lipgloss.NewStyle().Foreground(colOverlay).Render(strings.Repeat("─", max(10, rightW-6))))
		if strings.TrimSpace(t.Body) == "" {
			detailLines = append(detailLines, styleMuted.Render("No additional notes. Press 'e' to edit or 'E' for $EDITOR."))
		} else {
			detailLines = append(detailLines, renderMarkdown(t.Body, rightW-6))
		}
	} else {
		detailLines = append(detailLines, styleMuted.Render("Select a todo to inspect details."))
	}
	rightPane := styleCard.Width(rightW).Height(paneH).Render(strings.Join(detailLines, "\n"))

	if stacked {
		return lipgloss.JoinVertical(lipgloss.Left, topBar, "", leftPane, rightPane)
	}
	return lipgloss.JoinVertical(lipgloss.Left, topBar, "", lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane))
}
