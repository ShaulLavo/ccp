package styles

import "github.com/charmbracelet/lipgloss"

// Styles contains all the application styles
type Styles struct {
	// Layout
	App           lipgloss.Style
	Sidebar       lipgloss.Style
	SidebarActive lipgloss.Style
	Content       lipgloss.Style
	ContentActive lipgloss.Style
	StatusBar     lipgloss.Style

	// List items
	ListTitle        lipgloss.Style
	ListItem         lipgloss.Style
	ListItemSelected lipgloss.Style

	// Todos
	TodoUnchecked lipgloss.Style
	TodoChecked   lipgloss.Style
	TodoCheckbox  lipgloss.Style
	TodoCursor    lipgloss.Style

	// Text
	Title    lipgloss.Style
	Subtitle lipgloss.Style
	Muted    lipgloss.Style

	// Help
	HelpKey  lipgloss.Style
	HelpDesc lipgloss.Style

	// Progress
	ProgressFilled lipgloss.Style
	ProgressEmpty  lipgloss.Style
}

// NewStyles creates styles from a theme
func NewStyles(theme Theme) Styles {
	return Styles{
		// Layout
		App: lipgloss.NewStyle(),

		Sidebar: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(1, 1),

		SidebarActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.BorderActive).
			Padding(1, 1),

		Content: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(1, 2),

		ContentActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.BorderActive).
			Padding(1, 2),

		StatusBar: lipgloss.NewStyle().
			Foreground(theme.TextSecondary).
			Padding(0, 1),

		// List
		ListTitle: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true).
			Padding(0, 0, 1, 0),

		ListItem: lipgloss.NewStyle().
			Foreground(theme.TextPrimary).
			PaddingLeft(2),

		ListItemSelected: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true).
			PaddingLeft(0),

		// Todos
		TodoUnchecked: lipgloss.NewStyle().
			Foreground(theme.TextPrimary),

		TodoChecked: lipgloss.NewStyle().
			Foreground(theme.TextMuted).
			Strikethrough(true),

		TodoCheckbox: lipgloss.NewStyle().
			Foreground(theme.Success),

		TodoCursor: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true),

		// Text
		Title: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true),

		Subtitle: lipgloss.NewStyle().
			Foreground(theme.TextSecondary),

		Muted: lipgloss.NewStyle().
			Foreground(theme.TextMuted),

		// Help
		HelpKey: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true),

		HelpDesc: lipgloss.NewStyle().
			Foreground(theme.TextMuted),

		// Progress
		ProgressFilled: lipgloss.NewStyle().
			Foreground(theme.Success),

		ProgressEmpty: lipgloss.NewStyle().
			Foreground(theme.TextMuted),
	}
}

// DefaultStyles returns styles with the default theme
func DefaultStyles() Styles {
	return NewStyles(DefaultTheme())
}
