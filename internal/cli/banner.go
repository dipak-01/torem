package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/config"
	"github.com/dipak/torem/internal/model"
	"github.com/dipak/torem/internal/store"
	"github.com/dipak/torem/internal/tui"
	"golang.org/x/term"
)

func runBanner(s *store.Store) int {
	ctx, err := s.BuildDailyContext()
	if err != nil {
		return fail(err)
	}

	width := 88
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w >= 44 {
		width = min(104, w-2)
	}
	compact := width < 76

	now := time.Now()
	greeting := "Good evening"
	switch h := now.Hour(); {
	case h < 12:
		greeting = "Good morning"
	case h < 17:
		greeting = "Good afternoon"
	}

	cfg := config.Load()
	th := tui.ThemeByName(cfg.Theme)
	colLavender := th.Lavender
	colTeal := th.Teal
	colPeach := th.Peach
	colRed := th.Red
	colBlue := th.Blue
	colYellow := th.Yellow
	colMauve := th.Mauve
	colSubtext := th.Subtext
	colMuted := th.Muted
	colOverlay := th.Overlay
	colBg := th.Bg

	titleLeft := lipgloss.NewStyle().Foreground(colLavender).Bold(true).Render("✦ " + greeting) +
		lipgloss.NewStyle().Foreground(colSubtext).Render("  •  "+now.Format("Mon, Jan 2"))
	clockRight := lipgloss.NewStyle().Foreground(colTeal).Bold(true).Render("⏰ " + now.Format("15:04"))
	gap := max(2, width-lipgloss.Width(titleLeft)-lipgloss.Width(clockRight)-6)
	headerLine := titleLeft + strings.Repeat(" ", gap) + clockRight

	statsLine := strings.Join([]string{
		lipgloss.NewStyle().Foreground(colBlue).Bold(true).Render(fmt.Sprintf("%d", ctx.Stats.ActiveTodos)) + lipgloss.NewStyle().Foreground(colSubtext).Render(" active todos"),
		lipgloss.NewStyle().Foreground(colRed).Bold(true).Render(fmt.Sprintf("%d", ctx.Stats.OverdueTodos)) + lipgloss.NewStyle().Foreground(colSubtext).Render(" overdue"),
		lipgloss.NewStyle().Foreground(colYellow).Bold(true).Render(fmt.Sprintf("%d", ctx.Stats.EnabledAlarms)) + lipgloss.NewStyle().Foreground(colSubtext).Render(" alarms"),
		lipgloss.NewStyle().Foreground(colMauve).Bold(true).Render(fmt.Sprintf("%d", ctx.Stats.PendingReminders)) + lipgloss.NewStyle().Foreground(colSubtext).Render(" reminders"),
		lipgloss.NewStyle().Foreground(colTeal).Bold(true).Render(fmt.Sprintf("%d", ctx.Stats.TotalNotes)) + lipgloss.NewStyle().Foreground(colSubtext).Render(" notes"),
	}, lipgloss.NewStyle().Foreground(colMuted).Render("   •   "))

	paneW := max(28, (width-7)/2)
	if compact {
		paneW = max(28, width-6)
	}

	// Left: Alarms & Reminders
	var alarmLines []string
	alarmLines = append(alarmLines, lipgloss.NewStyle().Foreground(colYellow).Bold(true).Render("⏰ Alarms & 🔔 Reminders"))
	if len(ctx.NextAlarms) == 0 && len(ctx.UpcomingReminders) == 0 {
		alarmLines = append(alarmLines, lipgloss.NewStyle().Foreground(colMuted).Render("None scheduled. Try: torem alarm add / reminder add"))
	} else {
		for i, a := range ctx.NextAlarms {
			if i >= 2 {
				break
			}
			cd := ""
			if next, ok := a.NextFireTime(now); ok {
				cd = " " + lipgloss.NewStyle().Foreground(colTeal).Render("("+formatDurationShort(next.Sub(now))+")")
			}
			timePill := lipgloss.NewStyle().Foreground(colBg).Background(colYellow).Bold(true).Padding(0, 1).Render(a.Time)
			alarmLines = append(alarmLines, fmt.Sprintf("%s %s%s", timePill, truncateBanner(a.Title, paneW-18), cd))
		}
		for i, r := range ctx.UpcomingReminders {
			if i >= 2 {
				break
			}
			cd := " " + lipgloss.NewStyle().Foreground(colTeal).Render("("+formatDurationShort(r.RemindAt.Sub(now))+")")
			if r.IsOverdue(now) {
				cd = " " + lipgloss.NewStyle().Foreground(colRed).Render("(overdue)")
			}
			timePill := lipgloss.NewStyle().Foreground(colBg).Background(colMauve).Bold(true).Padding(0, 1).Render(r.RemindAt.Local().Format("15:04"))
			alarmLines = append(alarmLines, fmt.Sprintf("%s %s%s", timePill, truncateBanner(r.Title, paneW-18), cd))
		}
	}

	// Right: Todos
	var todoLines []string
	todoLines = append(todoLines, lipgloss.NewStyle().Foreground(colLavender).Bold(true).Render("✓ Focus Todos"))
	focus := append([]model.Todo{}, ctx.OverdueTodos...)
	focus = append(focus, ctx.TodayTodos...)
	if len(focus) == 0 {
		focus = ctx.ActiveTodos
	}
	if len(focus) == 0 {
		todoLines = append(todoLines, lipgloss.NewStyle().Foreground(colMuted).Render("All caught up!"))
	} else {
		seen := map[string]bool{}
		shown := 0
		for _, t := range focus {
			if seen[t.ID] {
				continue
			}
			seen[t.ID] = true
			if shown >= 4 {
				break
			}
			shown++
			badgeColor := colBlue
			if t.Priority == model.PriorityUrgent {
				badgeColor = colRed
			} else if t.Priority == model.PriorityHigh {
				badgeColor = colPeach
			}
			dot := lipgloss.NewStyle().Foreground(badgeColor).Bold(true).Render("●")
			todoLines = append(todoLines, fmt.Sprintf("%s %s", dot, truncateBanner(t.Title, paneW-6)))
		}
	}

	leftBox := lipgloss.NewStyle().Width(paneW).Render(strings.Join(alarmLines, "\n"))
	rightBox := lipgloss.NewStyle().Width(paneW).Render(strings.Join(todoLines, "\n"))
	var columns string
	if compact {
		columns = lipgloss.JoinVertical(lipgloss.Left, leftBox, "", rightBox)
	} else {
		columns = lipgloss.JoinHorizontal(lipgloss.Top, leftBox, "   ", rightBox)
	}

	footer := lipgloss.NewStyle().Foreground(colMuted).Render("Run `torem` for TUI  •  `torem daemon &` for background alarms  •  `torem context --json` for AI")

	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colOverlay).
		Width(width).
		Padding(0, 2)
	if !cfg.Transparent {
		cardStyle = cardStyle.Background(colBg)
	}
	card := cardStyle.Render(lipgloss.JoinVertical(lipgloss.Left,
			headerLine,
			statsLine,
			lipgloss.NewStyle().Foreground(colOverlay).Render(strings.Repeat("─", max(10, width-6))),
			columns,
			"",
			footer,
		))

	fmt.Println(card)
	return 0
}

func formatDurationShort(d time.Duration) string {
	if d < time.Minute {
		return "<1m"
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h >= 24 {
		days := h / 24
		return fmt.Sprintf("in %dd %dh", days, h%24)
	}
	if h > 0 {
		return fmt.Sprintf("in %dh %dm", h, m)
	}
	return fmt.Sprintf("in %dm", m)
}

func truncateBanner(s string, maxLen int) string {
	if maxLen <= 3 {
		return s
	}
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen-1]) + "…"
}
