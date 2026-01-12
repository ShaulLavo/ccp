package app

import "github.com/charmbracelet/bubbles/key"

// KeyMap defines global application keybindings
type KeyMap struct {
	Quit      key.Binding
	Help      key.Binding
	FocusNext key.Binding
	FocusPrev key.Binding
	Edit      key.Binding
	Refresh   key.Binding
	ViewMode1 key.Binding
	ViewMode2 key.Binding
}

// DefaultKeyMap returns the default application keybindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		FocusNext: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next panel")),
		FocusPrev: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("S-tab", "prev panel")),
		Edit:      key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		Refresh:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		ViewMode1: key.NewBinding(key.WithKeys("1"), key.WithHelp("1", "normal view")),
		ViewMode2: key.NewBinding(key.WithKeys("2"), key.WithHelp("2", "todos view")),
	}
}

// ShortHelp returns keybindings for the mini help view
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

// FullHelp returns keybindings for the expanded help view
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.FocusNext, k.FocusPrev},
		{k.ViewMode1, k.ViewMode2},
		{k.Edit, k.Refresh},
		{k.Help, k.Quit},
	}
}
