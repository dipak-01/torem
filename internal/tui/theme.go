package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/model"
)

var (
	colBg       = lipgloss.Color("#1E1E2E")
	colSurface  = lipgloss.Color("#313244")
	colOverlay  = lipgloss.Color("#45475A")
	colText     = lipgloss.Color("#CDD6F4")
	colSubtext  = lipgloss.Color("#A6ADC8")
	colMuted    = lipgloss.Color("#6C7086")
	colLavender = lipgloss.Color("#B4BEFE")
	colBlue     = lipgloss.Color("#89B4FA")
	colTeal     = lipgloss.Color("#94E2D5")
	colGreen    = lipgloss.Color("#A6E3A1")
	colPeach    = lipgloss.Color("#FAB387")
	colYellow   = lipgloss.Color("#F9E2AF")
	colRed      = lipgloss.Color("#F38BA8")
	colMauve    = lipgloss.Color("#CBA6F7")
)

var (
	styleHeaderBar = lipgloss.NewStyle().
			Background(colSurface).
			Foreground(colText).
			Padding(0, 2)

	styleBrand = lipgloss.NewStyle().
			Foreground(colLavender).
			Bold(true)

	styleTabActive = lipgloss.NewStyle().
			Background(colLavender).
			Foreground(colBg).
			Bold(true).
			Padding(0, 2)

	styleTabInactive = lipgloss.NewStyle().
				Foreground(colSubtext).
				Padding(0, 2)

	styleCard = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colOverlay).
			Padding(1, 2)

	styleCardFocused = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colLavender).
				Padding(1, 2)

	styleSectionTitle = lipgloss.NewStyle().
				Foreground(colLavender).
				Bold(true)

	styleMuted = lipgloss.NewStyle().
			Foreground(colMuted)

	styleSubtext = lipgloss.NewStyle().
			Foreground(colSubtext)

	styleText = lipgloss.NewStyle().
			Foreground(colText)

	styleSelectedRow = lipgloss.NewStyle().
				Foreground(colLavender).
				Bold(true)

	styleCursorBar = lipgloss.NewStyle().
			Foreground(colLavender).
			Bold(true).
			Render("▌")

	styleTag = lipgloss.NewStyle().
			Foreground(colTeal).
			Background(colSurface).
			Padding(0, 1)

	styleStatusBar = lipgloss.NewStyle().
			Background(colSurface).
			Foreground(colSubtext).
			Padding(0, 2)

	styleToast = lipgloss.NewStyle().
			Background(colTeal).
			Foreground(colBg).
			Bold(true).
			Padding(0, 2)

	styleModal = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colMauve).
			Padding(1, 2)
)

func renderPriorityBadge(p model.Priority) string {
	switch p {
	case model.PriorityUrgent:
		return lipgloss.NewStyle().Foreground(colBg).Background(colRed).Bold(true).Padding(0, 1).Render("URGENT")
	case model.PriorityHigh:
		return lipgloss.NewStyle().Foreground(colBg).Background(colPeach).Bold(true).Padding(0, 1).Render("HIGH")
	case model.PriorityMedium:
		return lipgloss.NewStyle().Foreground(colYellow).Background(colSurface).Padding(0, 1).Render("MED")
	case model.PriorityLow:
		return lipgloss.NewStyle().Foreground(colSubtext).Background(colSurface).Padding(0, 1).Render("LOW")
	default:
		return lipgloss.NewStyle().Foreground(colSubtext).Render("—")
	}
}

func renderTodoStatusIcon(t model.Todo) string {
	switch t.Status {
	case model.StatusDone:
		return lipgloss.NewStyle().Foreground(colGreen).Bold(true).Render("●")
	case model.StatusInProgress:
		return lipgloss.NewStyle().Foreground(colBlue).Bold(true).Render("◐")
	default:
		return lipgloss.NewStyle().Foreground(colSubtext).Render("○")
	}
}

func renderTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	var parts []string
	for _, t := range tags {
		parts = append(parts, styleTag.Render("#"+t))
	}
	return strings.Join(parts, " ")
}

func formatRelativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return t.Local().Format("Jan 02")
	}
}

func renderMarkdown(md string, width int) string {
	w := max(20, width)
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(w),
	)
	if err != nil {
		return lipgloss.NewStyle().Width(w).Render(md)
	}
	out, err := r.Render(md)
	if err != nil {
		return lipgloss.NewStyle().Width(w).Render(md)
	}
	return strings.TrimRight(out, "\n")
}

func truncate(s string, max int) string {
	if max <= 3 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}
