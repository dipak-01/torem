package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/model"
)

func renderAlarmsView(alarms []model.Alarm, cursor int, width, height int) string {
	topHint := styleMuted.Render("Space/x: toggle ON/OFF   •   A: new alarm   •   e: edit   •   E: $EDITOR   •   d: delete   •   daemon: `torem daemon &`")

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
	listLines = append(listLines, styleSectionTitle.Render(fmt.Sprintf("⏰ Alarms (%d)", len(alarms))))
	listLines = append(listLines, "")
	if len(alarms) == 0 {
		listLines = append(listLines, renderEmptyState("⏰", "No alarms set", "Press 'A' to schedule an alarm", leftW-6, paneH-5))
	} else {
		maxRows := max(4, paneH-4)
		start := 0
		if cursor >= maxRows {
			start = cursor - maxRows + 1
		}
		end := min(len(alarms), start+maxRows)
		for i := start; i < end; i++ {
			a := alarms[i]
			stateBadge := lipgloss.NewStyle().Foreground(colMuted).Background(colSurface).Padding(0, 1).Render("OFF")
			timeBadge := lipgloss.NewStyle().Foreground(colSubtext).Bold(true).Render(a.Time)
			if a.Enabled {
				stateBadge = lipgloss.NewStyle().Foreground(colBg).Background(colGreen).Bold(true).Padding(0, 1).Render("ON ")
				timeBadge = lipgloss.NewStyle().Foreground(colYellow).Bold(true).Render(a.Time)
			}
			cd := ""
			if next, ok := a.NextFireTime(now); ok {
				cd = styleMuted.Render(" (" + formatCountdown(next.Sub(now)) + ")")
			}
			title := truncate(a.Title, max(10, leftW-28))
			prefix := " "
			if i == cursor {
				prefix = styleCursorBar
				title = styleSelectedRow.Render(title)
			}
			row := fmt.Sprintf("%s %s %s %s%s", prefix, stateBadge, timeBadge, title, cd)
			listLines = append(listLines, row)
		}
	}
	leftPane := styleCardFocused.Width(leftW).Height(paneH).Render(strings.Join(listLines, "\n"))

	var detailLines []string
	if len(alarms) > 0 && cursor >= 0 && cursor < len(alarms) {
		a := alarms[cursor]
		detailLines = append(detailLines, styleSectionTitle.Render("⏰ "+a.Title))
		detailLines = append(detailLines, "")
		status := lipgloss.NewStyle().Foreground(colMuted).Render("Disabled")
		if a.Enabled {
			status = lipgloss.NewStyle().Foreground(colGreen).Bold(true).Render("Enabled")
		}
		detailLines = append(detailLines, fmt.Sprintf("Time:    %s   (%s)", lipgloss.NewStyle().Foreground(colYellow).Bold(true).Render(a.Time), status))
		if next, ok := a.NextFireTime(now); ok {
			detailLines = append(detailLines, styleSubtext.Render("Next:    "+next.Local().Format("Mon, Jan 02 at 15:04")+" ("+formatCountdown(next.Sub(now))+")"))
		}
		days := "daily"
		if len(a.Days) > 0 {
			days = strings.Join(a.Days, ", ")
		}
		detailLines = append(detailLines, styleSubtext.Render("Repeat:  "+days))
		soundLabel := "Off"
		if a.Sound {
			soundLabel = "On (critical notification + sound)"
		}
		detailLines = append(detailLines, styleSubtext.Render("Sound:   "+soundLabel))
		if a.LastFired != "" {
			detailLines = append(detailLines, styleMuted.Render("Fired:   "+a.LastFired))
		}
		detailLines = append(detailLines, styleMuted.Render("ID:      "+a.ID))
		detailLines = append(detailLines, styleMuted.Render("File:    "+truncate(a.FilePath, max(16, rightW-14))))
		detailLines = append(detailLines, "")
		detailLines = append(detailLines, lipgloss.NewStyle().Foreground(colOverlay).Render(strings.Repeat("─", max(10, rightW-6))))
		detailLines = append(detailLines, styleMuted.Render("Tip: Run `torem daemon &` so alarms fire even when the TUI is closed."))
	} else {
		detailLines = append(detailLines, styleMuted.Render("Select an alarm to inspect details, or press 'A' to create one."))
	}
	rightPane := styleCard.Width(rightW).Height(paneH).Render(strings.Join(detailLines, "\n"))

	if stacked {
		return lipgloss.JoinVertical(lipgloss.Left, topHint, "", leftPane, rightPane)
	}
	return lipgloss.JoinVertical(lipgloss.Left, topHint, "", lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane))
}

func formatCountdown(d time.Duration) string {
	if d < time.Minute {
		return "<1m"
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h >= 24 {
		return fmt.Sprintf("in %dd %dh", h/24, h%24)
	}
	if h > 0 {
		return fmt.Sprintf("in %dh %dm", h, m)
	}
	return fmt.Sprintf("in %dm", m)
}
