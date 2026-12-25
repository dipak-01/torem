package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/model"
)

func filterNotes(notes []model.Note, query string) []model.Note {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return notes
	}
	var out []model.Note
	for _, n := range notes {
		hay := strings.ToLower(n.Title + " " + n.Body + " " + strings.Join(n.Tags, " "))
		if strings.Contains(hay, q) {
			out = append(out, n)
		}
	}
	return out
}

func renderNotesView(notes []model.Note, cursor int, searchQuery string, searching, focusReader bool, vp viewport.Model, width, height int) string {
	searchDisplay := styleMuted.Render("/ search   •   Enter/l: focus reader   •   h/Esc: list   •   n: new   •   e: edit   •   p: pin")
	if searching || searchQuery != "" {
		searchDisplay = lipgloss.NewStyle().Foreground(colTeal).Render("Search: " + searchQuery)
		if searching {
			searchDisplay += lipgloss.NewStyle().Foreground(colLavender).Render("▌")
		}
	}

	stacked := width < 90
	leftW := max(30, width*36/100)
	rightW := max(32, width-leftW-4)
	paneH := max(10, height-9)
	if stacked {
		leftW = max(32, width-2)
		rightW = leftW
		paneH = max(7, (height-10)/2)
	}

	var listLines []string
	listLines = append(listLines, styleSectionTitle.Render(fmt.Sprintf("Notes (%d)", len(notes))))
	listLines = append(listLines, "")
	if len(notes) == 0 {
		listLines = append(listLines, renderEmptyState("✎", "No matching notes", "Press 'n' to write a Markdown note", leftW-6, paneH-5))
	} else {
		maxRows := max(4, paneH-4)
		start := 0
		if cursor >= maxRows {
			start = cursor - maxRows + 1
		}
		end := min(len(notes), start+maxRows)
		for i := start; i < end; i++ {
			n := notes[i]
			pin := "  "
			if n.Pinned {
				pin = lipgloss.NewStyle().Foreground(colYellow).Render("★ ")
			}
			title := truncate(n.Title, max(10, leftW-18))
			age := styleMuted.Render(formatRelativeTime(n.UpdatedAt))
			prefix := " "
			if i == cursor {
				prefix = styleCursorBar
				title = styleSelectedRow.Render(title)
			}
			row := fmt.Sprintf("%s %s%s  %s", prefix, pin, title, age)
			listLines = append(listLines, row)
		}
	}
	leftCard := styleCardFocused
	rightCard := styleCard
	if focusReader {
		leftCard = styleCard
		rightCard = styleCardFocused
	}
	leftPane := leftCard.Width(leftW).Height(paneH).Render(strings.Join(listLines, "\n"))

	var rightContent string
	if len(notes) > 0 && cursor >= 0 && cursor < len(notes) {
		n := notes[cursor]
		pinBadge := ""
		if n.Pinned {
			pinBadge = lipgloss.NewStyle().Foreground(colYellow).Bold(true).Render(" ★ PINNED")
		}
		scrollPct := ""
		if vp.TotalLineCount() > vp.Height {
			scrollPct = styleMuted.Render(fmt.Sprintf("  •  %d%%", int(vp.ScrollPercent()*100)))
		}
		header := lipgloss.JoinVertical(lipgloss.Left,
			styleSectionTitle.Render(n.Title)+pinBadge+scrollPct,
			renderTags(n.Tags)+"  "+styleMuted.Render("Updated "+formatRelativeTime(n.UpdatedAt)),
			styleMuted.Render("File: "+truncate(n.FilePath, max(16, rightW-12))),
			lipgloss.NewStyle().Foreground(colOverlay).Render(strings.Repeat("─", max(10, rightW-6))),
		)
		rightContent = lipgloss.JoinVertical(lipgloss.Left, header, vp.View())
	} else {
		rightContent = styleMuted.Render("Select a note to read it.")
	}
	rightPane := rightCard.Width(rightW).Height(paneH).Render(rightContent)

	if stacked {
		return lipgloss.JoinVertical(lipgloss.Left, searchDisplay, "", leftPane, rightPane)
	}
	return lipgloss.JoinVertical(lipgloss.Left, searchDisplay, "", lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane))
}
