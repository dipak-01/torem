package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/model"
)

func renderDashboard(ctx model.DailyContext, focusCursor int, width, height int) string {
	now := time.Now()
	greeting := "Good evening"
	switch h := now.Hour(); {
	case h < 12:
		greeting = "Good morning"
	case h < 17:
		greeting = "Good afternoon"
	}

	// Visually rich hero banner with live clock
	leftHero := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(colLavender).Bold(true).Render("✦ "+greeting)+
			styleMuted.Render("  •  "+now.Format("Monday, Jan 2, 2006")),
		styleSubtext.Render("Personal assistant dashboard  •  Run `torem banner` in ~/.bashrc for terminal startup"),
	)
	rightClock := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colTeal).
		Padding(0, 2).
		Foreground(colTeal).
		Bold(true).
		Render("⏰ " + now.Format("15:04"))
	heroGap := max(2, width-lipgloss.Width(leftHero)-lipgloss.Width(rightClock)-2)
	hero := lipgloss.JoinHorizontal(lipgloss.Center, leftHero, strings.Repeat(" ", heroGap), rightClock)

	// 4 Stat cards row
	cardW := max(16, (width-10)/4)
	statCards := lipgloss.JoinHorizontal(lipgloss.Top,
		renderStatCard("Active Todos", fmt.Sprintf("%d (%d !)", ctx.Stats.ActiveTodos, ctx.Stats.OverdueTodos), colBlue, cardW),
		" ",
		renderStatCard("Reminders", fmt.Sprintf("%d pending", ctx.Stats.PendingReminders), colMauve, cardW),
		" ",
		renderStatCard("Alarms Active", fmt.Sprintf("%d / %d", ctx.Stats.EnabledAlarms, ctx.Stats.TotalAlarms), colYellow, cardW),
		" ",
		renderStatCard("Notes", fmt.Sprintf("%d (%d ★)", ctx.Stats.TotalNotes, ctx.Stats.PinnedNotes), colTeal, cardW),
	)

	// Split panels: Focus Todos (left) & Upcoming Alarms + Pinned Notes (right)
	stacked := width < 90
	paneW := max(30, (width-6)/2)
	paneH := max(10, height-15)
	if stacked {
		paneW = max(32, width-2)
		paneH = max(6, (height-14)/2)
	}

	var todoLines []string
	todoLines = append(todoLines, styleSectionTitle.Render("✓ Today's Focus"))
	todoLines = append(todoLines, styleMuted.Render("Space: toggle done  •  a: add todo  •  Enter: Todos"))
	todoLines = append(todoLines, "")

	focusList := buildFocusTodos(ctx)
	if len(focusList) == 0 {
		todoLines = append(todoLines, styleMuted.Render("All caught up! Press 'a' to add a todo."))
	} else {
		maxRows := max(3, paneH-5)
		for i, t := range focusList {
			if i >= maxRows {
				todoLines = append(todoLines, styleMuted.Render(fmt.Sprintf("  +%d more in Todos tab...", len(focusList)-maxRows)))
				break
			}
			icon := renderTodoStatusIcon(t)
			badge := renderPriorityBadge(t.Priority)
			due := ""
			if t.Due != nil {
				if t.IsOverdue(now) {
					due = lipgloss.NewStyle().Foreground(colRed).Render(" !" + t.Due.Local().Format("Jan 02"))
				} else {
					due = styleMuted.Render(" " + t.Due.Local().Format("Jan 02"))
				}
			}
			title := truncate(t.Title, max(12, paneW-26))
			prefix := " "
			if i == focusCursor {
				prefix = styleCursorBar
				title = styleSelectedRow.Render(title)
			}
			line := fmt.Sprintf("%s %s %s %s%s", prefix, icon, badge, title, due)
			todoLines = append(todoLines, line)
		}
	}

	leftPane := styleCardFocused.Width(paneW).Height(paneH).Render(strings.Join(todoLines, "\n"))

	// Right pane: Upcoming Alarms + Reminders on top, Pinned/Recent Notes below
	var rightLines []string
	rightLines = append(rightLines, lipgloss.NewStyle().Foreground(colYellow).Bold(true).Render("⏰ Alarms & 🔔 Reminders"))
	rightLines = append(rightLines, styleMuted.Render("A: new alarm (4)  •  R: new reminder (5)"))
	rightLines = append(rightLines, "")
	if len(ctx.NextAlarms) == 0 && len(ctx.UpcomingReminders) == 0 {
		rightLines = append(rightLines, styleMuted.Render("No active alarms or reminders."))
	} else {
		for i, a := range ctx.NextAlarms {
			if i >= 2 {
				break
			}
			cd := ""
			if next, ok := a.NextFireTime(now); ok {
				cd = styleMuted.Render(" (" + formatCountdown(next.Sub(now)) + ")")
			}
			pill := lipgloss.NewStyle().Foreground(colBg).Background(colYellow).Bold(true).Padding(0, 1).Render(a.Time)
			rightLines = append(rightLines, fmt.Sprintf("%s %s%s", pill, truncate(a.Title, max(10, paneW-22)), cd))
		}
		for i, r := range ctx.UpcomingReminders {
			if i >= 2 {
				break
			}
			when := styleMuted.Render(" (" + formatCountdown(r.RemindAt.Sub(now)) + ")")
			if r.IsOverdue(now) {
				when = lipgloss.NewStyle().Foreground(colRed).Render(" (overdue)")
			}
			pill := lipgloss.NewStyle().Foreground(colBg).Background(colMauve).Bold(true).Padding(0, 1).Render(r.RemindAt.Local().Format("15:04"))
			rightLines = append(rightLines, fmt.Sprintf("%s %s%s", pill, truncate(r.Title, max(10, paneW-22)), when))
		}
	}

	rightLines = append(rightLines, "")
	rightLines = append(rightLines, lipgloss.NewStyle().Foreground(colOverlay).Render(strings.Repeat("─", max(10, paneW-6))))
	rightLines = append(rightLines, styleSectionTitle.Render("★ Pinned & Recent Notes"))
	if len(ctx.RecentNotes) == 0 {
		rightLines = append(rightLines, styleMuted.Render("No notes yet. Press 'n' to write one."))
	} else {
		for i, n := range ctx.RecentNotes {
			if i >= 3 {
				break
			}
			pin := "  "
			if n.Pinned {
				pin = lipgloss.NewStyle().Foreground(colYellow).Render("★ ")
			}
			title := truncate(n.Title, max(12, paneW-20))
			meta := styleMuted.Render(formatRelativeTime(n.UpdatedAt))
			rightLines = append(rightLines, fmt.Sprintf("%s%s  %s", pin, styleText.Bold(true).Render(title), meta))
		}
	}

	rightPane := styleCard.Width(paneW).Height(paneH).Render(strings.Join(rightLines, "\n"))

	var panels string
	if stacked {
		panels = lipgloss.JoinVertical(lipgloss.Left, leftPane, rightPane)
	} else {
		panels = lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)
	}
	return lipgloss.JoinVertical(lipgloss.Left, hero, "", statCards, "", panels)
}

func renderStatCard(label, value string, accent lipgloss.Color, width int) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colOverlay).
		Width(width).
		Padding(0, 1).
		Render(
			lipgloss.JoinVertical(lipgloss.Left,
				styleSubtext.Render(label),
				lipgloss.NewStyle().Foreground(accent).Bold(true).Render(value),
			),
		)
}

func buildFocusTodos(ctx model.DailyContext) []model.Todo {
	seen := map[string]bool{}
	var out []model.Todo
	for _, t := range ctx.OverdueTodos {
		if !seen[t.ID] {
			seen[t.ID] = true
			out = append(out, t)
		}
	}
	for _, t := range ctx.TodayTodos {
		if !seen[t.ID] {
			seen[t.ID] = true
			out = append(out, t)
		}
	}
	for _, t := range ctx.ActiveTodos {
		if !seen[t.ID] {
			seen[t.ID] = true
			out = append(out, t)
		}
	}
	return out
}
