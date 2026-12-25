package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/dipak/torem/internal/model"
)

// Theme defines a complete color palette for Torem (dark or light).
type Theme struct {
	Name     string
	Label    string
	IsLight  bool
	Bg       lipgloss.Color
	Surface  lipgloss.Color
	Overlay  lipgloss.Color
	Text     lipgloss.Color
	Subtext  lipgloss.Color
	Muted    lipgloss.Color
	Lavender lipgloss.Color
	Blue     lipgloss.Color
	Teal     lipgloss.Color
	Green    lipgloss.Color
	Peach    lipgloss.Color
	Yellow   lipgloss.Color
	Red      lipgloss.Color
	Mauve    lipgloss.Color
}

var BuiltinThemes = []Theme{
	{
		Name: "mocha", Label: "Catppuccin Mocha (Dark)", IsLight: false,
		Bg: "#1E1E2E", Surface: "#313244", Overlay: "#45475A",
		Text: "#CDD6F4", Subtext: "#A6ADC8", Muted: "#6C7086",
		Lavender: "#B4BEFE", Blue: "#89B4FA", Teal: "#94E2D5",
		Green: "#A6E3A1", Peach: "#FAB387", Yellow: "#F9E2AF",
		Red: "#F38BA8", Mauve: "#CBA6F7",
	},
	{
		Name: "latte", Label: "Catppuccin Latte (Light)", IsLight: true,
		Bg: "#EFF1F5", Surface: "#CCD0DA", Overlay: "#9CA0B0",
		Text: "#4C4F69", Subtext: "#5C5F77", Muted: "#7C7F93",
		Lavender: "#7287FD", Blue: "#1E66F5", Teal: "#179299",
		Green: "#40A02B", Peach: "#FE640B", Yellow: "#DF8E1D",
		Red: "#D20F39", Mauve: "#8839EF",
	},
	{
		Name: "tokyo-night", Label: "Tokyo Night (Dark)", IsLight: false,
		Bg: "#1A1B26", Surface: "#24283B", Overlay: "#414868",
		Text: "#C0CAF5", Subtext: "#A9B1D6", Muted: "#565F89",
		Lavender: "#7AA2F7", Blue: "#7DCFFF", Teal: "#73DACA",
		Green: "#9ECE6A", Peach: "#FF9E64", Yellow: "#E0AF68",
		Red: "#F7768E", Mauve: "#BB9AF7",
	},
	{
		Name: "nord", Label: "Nord (Dark)", IsLight: false,
		Bg: "#2E3440", Surface: "#3B4252", Overlay: "#4C566A",
		Text: "#ECEFF4", Subtext: "#D8DEE9", Muted: "#7B88A1",
		Lavender: "#88C0D0", Blue: "#81A1C1", Teal: "#8FBCBB",
		Green: "#A3BE8C", Peach: "#D08770", Yellow: "#EBCB8B",
		Red: "#BF616A", Mauve: "#B48EAD",
	},
	{
		Name: "gruvbox", Label: "Gruvbox (Dark)", IsLight: false,
		Bg: "#282828", Surface: "#3C3836", Overlay: "#504945",
		Text: "#EBDBB2", Subtext: "#D5C4A1", Muted: "#928374",
		Lavender: "#83A598", Blue: "#458588", Teal: "#8EC07C",
		Green: "#B8BB26", Peach: "#FE8019", Yellow: "#FABD2F",
		Red: "#FB4934", Mauve: "#D3869B",
	},
	{
		Name: "mono", Label: "Monochrome (Minimal)", IsLight: false,
		Bg: "#121212", Surface: "#262626", Overlay: "#444444",
		Text: "#F5F5F5", Subtext: "#B8B8B8", Muted: "#767676",
		Lavender: "#FFFFFF", Blue: "#D4D4D4", Teal: "#E5E5E5",
		Green: "#D4D4D4", Peach: "#E5E5E5", Yellow: "#F5F5F5",
		Red: "#FFFFFF", Mauve: "#D4D4D4",
	},
}

var (
	activeTheme      = BuiltinThemes[0]
	isTransparentBg  = true
	colBg            = activeTheme.Bg
	colSurface       = activeTheme.Surface
	colOverlay       = activeTheme.Overlay
	colText          = activeTheme.Text
	colSubtext       = activeTheme.Subtext
	colMuted         = activeTheme.Muted
	colLavender      = activeTheme.Lavender
	colBlue          = activeTheme.Blue
	colTeal          = activeTheme.Teal
	colGreen         = activeTheme.Green
	colPeach         = activeTheme.Peach
	colYellow        = activeTheme.Yellow
	colRed           = activeTheme.Red
	colMauve         = activeTheme.Mauve
	styleHeaderBar   lipgloss.Style
	styleBrand       lipgloss.Style
	styleTabActive   lipgloss.Style
	styleTabInactive lipgloss.Style
	styleCard        lipgloss.Style
	styleCardFocused lipgloss.Style
	styleSectionTitle lipgloss.Style
	styleMuted       lipgloss.Style
	styleSubtext     lipgloss.Style
	styleText        lipgloss.Style
	styleSelectedRow lipgloss.Style
	styleCursorBar   string
	styleTag         lipgloss.Style
	styleStatusBar   lipgloss.Style
	styleToast       lipgloss.Style
	styleWarnToast   lipgloss.Style
	styleAlertToast  lipgloss.Style
	styleModal       lipgloss.Style
)

func init() {
	ApplyTheme("mocha", true)
}

// ThemeByName returns a theme by name, falling back to mocha.
func ThemeByName(name string) Theme {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, t := range BuiltinThemes {
		if t.Name == n {
			return t
		}
	}
	return BuiltinThemes[0]
}

// NextThemeName returns the next theme name in BuiltinThemes.
func NextThemeName(current string) string {
	n := strings.ToLower(strings.TrimSpace(current))
	for i, t := range BuiltinThemes {
		if t.Name == n {
			return BuiltinThemes[(i+1)%len(BuiltinThemes)].Name
		}
	}
	return BuiltinThemes[0].Name
}

// CurrentTheme returns the currently active theme and transparency setting.
func CurrentTheme() (Theme, bool) {
	return activeTheme, isTransparentBg
}

// ApplyTheme sets the active color palette and rebuilds all Lip Gloss styles.
func ApplyTheme(name string, transparent bool) Theme {
	activeTheme = ThemeByName(name)
	isTransparentBg = transparent

	colBg = activeTheme.Bg
	colSurface = activeTheme.Surface
	colOverlay = activeTheme.Overlay
	colText = activeTheme.Text
	colSubtext = activeTheme.Subtext
	colMuted = activeTheme.Muted
	colLavender = activeTheme.Lavender
	colBlue = activeTheme.Blue
	colTeal = activeTheme.Teal
	colGreen = activeTheme.Green
	colPeach = activeTheme.Peach
	colYellow = activeTheme.Yellow
	colRed = activeTheme.Red
	colMauve = activeTheme.Mauve

	styleHeaderBar = lipgloss.NewStyle().
		Foreground(colText).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(colOverlay).
		Padding(0, 1)

	styleBrand = lipgloss.NewStyle().
		Background(colSurface).
		Foreground(colLavender).
		Bold(true).
		Padding(0, 2)

	styleTabActive = lipgloss.NewStyle().
		Background(colLavender).
		Foreground(colBg).
		Bold(true).
		Padding(0, 2)

	styleTabInactive = lipgloss.NewStyle().
		Foreground(colSubtext).
		Padding(0, 1)

	styleCard = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colOverlay).
		Padding(1, 2)

	styleCardFocused = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colLavender).
		Padding(1, 2)

	styleModal = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colMauve).
		Padding(1, 2)

	if !transparent {
		styleCard = styleCard.Background(colBg)
		styleCardFocused = styleCardFocused.Background(colBg)
		styleModal = styleModal.Background(colBg)
	}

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

	styleWarnToast = lipgloss.NewStyle().
		Background(colYellow).
		Foreground(colBg).
		Bold(true).
		Padding(0, 2)

	styleAlertToast = lipgloss.NewStyle().
		Background(colRed).
		Foreground(colBg).
		Bold(true).
		Padding(0, 2)

	return activeTheme
}

func renderPriorityBadge(p model.Priority) string {
	switch p {
	case model.PriorityUrgent:
		return lipgloss.NewStyle().Foreground(colBg).Background(colRed).Bold(true).Padding(0, 1).Render("URGENT")
	case model.PriorityHigh:
		return lipgloss.NewStyle().Foreground(colBg).Background(colPeach).Bold(true).Padding(0, 1).Render("HIGH  ")
	case model.PriorityMedium:
		return lipgloss.NewStyle().Foreground(colYellow).Background(colSurface).Padding(0, 1).Render("MED   ")
	case model.PriorityLow:
		return lipgloss.NewStyle().Foreground(colSubtext).Background(colSurface).Padding(0, 1).Render("LOW   ")
	default:
		return lipgloss.NewStyle().Foreground(colSubtext).Padding(0, 1).Render("—     ")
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
	cfg := styles.DarkStyleConfig
	if activeTheme.IsLight {
		cfg = styles.LightStyleConfig
	}
	if isTransparentBg {
		cfg.Document.BackgroundColor = nil
		cfg.CodeBlock.BackgroundColor = nil
		cfg.Code.BackgroundColor = nil
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(cfg),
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

func renderEmptyState(icon, title, hint string, width, height int) string {
	box := lipgloss.JoinVertical(lipgloss.Center,
		lipgloss.NewStyle().Foreground(colLavender).Bold(true).Render(icon),
		styleText.Bold(true).Render(title),
		styleMuted.Render(hint),
	)
	return lipgloss.Place(max(12, width), max(4, height), lipgloss.Center, lipgloss.Center, box)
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
