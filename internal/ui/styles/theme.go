package styles

import "github.com/charmbracelet/lipgloss"

// Theme defines the color palette for the application
type Theme struct {
	// Primary colors
	Primary   lipgloss.AdaptiveColor
	Secondary lipgloss.AdaptiveColor

	// Backgrounds
	BgPrimary   lipgloss.AdaptiveColor
	BgSecondary lipgloss.AdaptiveColor
	BgHighlight lipgloss.AdaptiveColor

	// Text
	TextPrimary   lipgloss.AdaptiveColor
	TextSecondary lipgloss.AdaptiveColor
	TextMuted     lipgloss.AdaptiveColor

	// Semantic
	Success lipgloss.AdaptiveColor
	Warning lipgloss.AdaptiveColor
	Error   lipgloss.AdaptiveColor

	// Borders
	Border       lipgloss.AdaptiveColor
	BorderActive lipgloss.AdaptiveColor
}

// DefaultTheme returns the default Claude-inspired theme
func DefaultTheme() Theme {
	return Theme{
		// Claude coral/orange as primary
		Primary:   lipgloss.AdaptiveColor{Light: "#E07850", Dark: "#FF9770"},
		Secondary: lipgloss.AdaptiveColor{Light: "#5865F2", Dark: "#7AA2F7"},

		// Backgrounds (Tokyo Night inspired)
		BgPrimary:   lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#1A1B26"},
		BgSecondary: lipgloss.AdaptiveColor{Light: "#F5F5F5", Dark: "#24283B"},
		BgHighlight: lipgloss.AdaptiveColor{Light: "#FFF5F0", Dark: "#2F3549"},

		// Text
		TextPrimary:   lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#C0CAF5"},
		TextSecondary: lipgloss.AdaptiveColor{Light: "#666666", Dark: "#9AA5CE"},
		TextMuted:     lipgloss.AdaptiveColor{Light: "#999999", Dark: "#565F89"},

		// Semantic
		Success: lipgloss.AdaptiveColor{Light: "#22C55E", Dark: "#9ECE6A"},
		Warning: lipgloss.AdaptiveColor{Light: "#F59E0B", Dark: "#E0AF68"},
		Error:   lipgloss.AdaptiveColor{Light: "#EF4444", Dark: "#F7768E"},

		// Borders
		Border:       lipgloss.AdaptiveColor{Light: "#E5E5E5", Dark: "#3B4261"},
		BorderActive: lipgloss.AdaptiveColor{Light: "#E07850", Dark: "#FF9770"},
	}
}
