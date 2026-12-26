package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/model"
)

func renderRemindersView(reminders []model.Reminder, cursor int, width, height int) string {
	topHint := styleMuted.Render("Space/x: toggle done   •   a/r: new reminder   •   e: edit   •   E: $EDITOR   •   d: delete   •   daemon: `torem daemon &`")

	stacked := width < 90
	leftW := max(34, width*52/100)
	rightW := max(28, width-leftW-4)
	paneH := max(10, height-9)
	if stacked {
		leftW = max(32, width-2)
		rightW = leftW
		paneH = max(7, (height-10)/2)
	}

	now := time.Now()
	var listLines []string
	listLines = append(listLines, styleSectionTitle.Render(fmt.Sprintf("🔔 Reminders (%d)", len(reminders))))
	listLines = append(listLines, "")
	if len(reminders) == 0 {
		listLines = append(listLines, renderEmptyState("🔔", "No reminders yet", "Press 'a' or 'r' to set a one-off reminder", leftW-6, paneH-5))
	} else {
		maxRows := max(4, paneH-4)
		start := 0
		if cursor >= maxRows {
			start = cursor - maxRows + 1
		}
		end := min(len(reminders), start+maxRows)
		for i := start; i < end; i++ {
			r := reminders[i]
			icon := lipgloss.NewStyle().Foreground(colSubtext).Render("○")
			if r.Completed {
				icon = lipgloss.NewStyle().Foreground(colGreen).Bold(true).Render("●")
			} else if r.IsOverdue(now) {
				icon = lipgloss.NewStyle().Foreground(colRed).Bold(true).Render("!")
			}

			whenStr := r.RemindAt.Local().Format("Jan 02 15:04")
			whenBadge := styleMuted.Render(whenStr)
			if !r.Completed {
				if r.IsOverdue(now) {
					whenBadge = lipgloss.NewStyle().Foreground(colRed).Render(whenStr)
				} else {
					whenBadge = lipgloss.NewStyle().Foreground(colTeal).Render(formatCountdown(r.RemindAt.Sub(now)))
				}
			}

			title := truncate(r.Title, max(10, leftW-26))
			if r.Completed {
				title = lipgloss.NewStyle().Foreground(colMuted).Strikethrough(true).Render(title)
			}
			prefix := " "
			if i == cursor {
				prefix = styleCursorBar
				if !r.Completed {
					title = styleSelectedRow.Render(title)
				}
			}
			row := fmt.Sprintf("%s %s %s  %s", prefix, icon, title, whenBadge)
			listLines = append(listLines, row)
		}
	}
	leftPane := styleCardFocused.Width(leftW).Height(paneH).Render(strings.Join(listLines, "\n"))

	var detailLines []string
	if len(reminders) > 0 && cursor >= 0 && cursor < len(reminders) {
		r := reminders[cursor]
		detailLines = append(detailLines, styleSectionTitle.Render("🔔 "+r.Title))
		detailLines = append(detailLines, "")
		status := lipgloss.NewStyle().Foreground(colBlue).Render("Pending")
		if r.Completed {
			status = lipgloss.NewStyle().Foreground(colGreen).Bold(true).Render("Completed")
		} else if r.IsOverdue(now) {
			status = lipgloss.NewStyle().Foreground(colRed).Bold(true).Render("Overdue")
		}
		detailLines = append(detailLines, "Status:  "+status)
		detailLines = append(detailLines, styleSubtext.Render("When:    "+r.RemindAt.Local().Format("Mon, 02 Jan 2006 15:04")))
		if !r.Completed && r.RemindAt.After(now) {
			detailLines = append(detailLines, styleSubtext.Render("In:      "+formatCountdown(r.RemindAt.Sub(now))))
		}
		if len(r.Tags) > 0 {
			detailLines = append(detailLines, "Tags:    "+renderTags(r.Tags))
		}
		soundLabel := "Off"
		if r.Sound {
			soundLabel = "On (critical notification + sound)"
		}
		detailLines = append(detailLines, styleSubtext.Render("Sound:   "+soundLabel))
		detailLines = append(detailLines, styleMuted.Render("ID:      "+r.ID))
		detailLines = append(detailLines, styleMuted.Render("File:    "+truncate(r.FilePath, max(16, rightW-14))))
		detailLines = append(detailLines, "")
		detailLines = append(detailLines, lipgloss.NewStyle().Foreground(colOverlay).Render(strings.Repeat("─", max(10, rightW-6))))
		if strings.TrimSpace(r.Body) != "" {
			detailLines = append(detailLines, renderMarkdown(r.Body, rightW-6))
		} else {
			detailLines = append(detailLines, styleMuted.Render("Tip: Run `torem daemon &` so reminders notify you even when TUI is closed."))
		}
	} else {
		detailLines = append(detailLines, styleMuted.Render("Select a reminder to inspect details, or press 'R' to create one."))
	}
	rightPane := styleCard.Width(rightW).Height(paneH).Render(strings.Join(detailLines, "\n"))

	if stacked {
		return lipgloss.JoinVertical(lipgloss.Left, topHint, "", leftPane, rightPane)
	}
	return lipgloss.JoinVertical(lipgloss.Left, topHint, "", lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane))
}
