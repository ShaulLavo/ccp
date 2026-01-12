package content

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/shaul/ccp/internal/model"
	"github.com/shaul/ccp/internal/ui/styles"
)

// KeyMap defines the keybindings for content navigation
type KeyMap struct {
	Up       key.Binding
	Down     key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Top      key.Binding
	Bottom   key.Binding
}

// DefaultKeyMap returns default content keybindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:       key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "scroll up")),
		Down:     key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "scroll down")),
		PageUp:   key.NewBinding(key.WithKeys("ctrl+u", "pgup"), key.WithHelp("C-u", "page up")),
		PageDown: key.NewBinding(key.WithKeys("ctrl+d", "pgdn"), key.WithHelp("C-d", "page down")),
		Top:      key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "top")),
		Bottom:   key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "bottom")),
	}
}

// Model represents the content viewer state
type Model struct {
	viewport viewport.Model
	plan     *model.Plan
	rendered string
	focused  bool
	width    int
	height   int
	styles   styles.Styles
	keyMap   KeyMap
	renderer *glamour.TermRenderer
}

// New creates a new content viewer
func New(s styles.Styles) Model {
	vp := viewport.New(0, 0)
	vp.Style = lipgloss.NewStyle()

	return Model{
		viewport: vp,
		styles:   s,
		keyMap:   DefaultKeyMap(),
	}
}

// SetPlan sets the plan to display
func (m *Model) SetPlan(plan *model.Plan) {
	m.plan = plan
	m.renderContent()
}

// SetFocused sets the focus state
func (m *Model) SetFocused(focused bool) {
	m.focused = focused
}

// SetSize sets the component dimensions
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height

	// Account for borders and padding
	innerWidth := width - 6
	innerHeight := height - 4

	m.viewport.Width = innerWidth
	m.viewport.Height = innerHeight

	// Re-render content with new width
	m.renderContent()
}

// renderContent renders the markdown content
func (m *Model) renderContent() {
	if m.plan == nil {
		m.rendered = ""
		m.viewport.SetContent("")
		return
	}

	// Create renderer with appropriate width
	width := m.viewport.Width
	if width < 20 {
		width = 80
	}

	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		m.rendered = m.plan.RawContent
		m.viewport.SetContent(m.rendered)
		return
	}
	m.renderer = renderer

	rendered, err := renderer.Render(m.plan.RawContent)
	if err != nil {
		m.rendered = m.plan.RawContent
	} else {
		m.rendered = rendered
	}

	m.viewport.SetContent(m.rendered)
	m.viewport.GotoTop()
}

// Init initializes the content viewer
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd

	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keyMap.Up):
			m.viewport.LineUp(1)
		case key.Matches(msg, m.keyMap.Down):
			m.viewport.LineDown(1)
		case key.Matches(msg, m.keyMap.PageUp):
			m.viewport.HalfViewUp()
		case key.Matches(msg, m.keyMap.PageDown):
			m.viewport.HalfViewDown()
		case key.Matches(msg, m.keyMap.Top):
			m.viewport.GotoTop()
		case key.Matches(msg, m.keyMap.Bottom):
			m.viewport.GotoBottom()
		default:
			m.viewport, cmd = m.viewport.Update(msg)
		}
	default:
		m.viewport, cmd = m.viewport.Update(msg)
	}

	return m, cmd
}

// View renders the content viewer
func (m Model) View() string {
	if m.plan == nil {
		empty := m.styles.Muted.Render("Select a plan to view")
		style := m.styles.Content
		if m.focused {
			style = m.styles.ContentActive
		}
		return style.Width(m.width).Height(m.height).
			Align(lipgloss.Center, lipgloss.Center).
			Render(empty)
	}

	// Header with plan info
	header := m.renderHeader()

	// Viewport content
	content := m.viewport.View()

	// Scroll indicator
	scrollPercent := m.viewport.ScrollPercent() * 100
	scrollInfo := m.styles.Muted.Render(fmt.Sprintf("%.0f%%", scrollPercent))

	// Combine
	body := lipgloss.JoinVertical(lipgloss.Left,
		header,
		content,
		scrollInfo,
	)

	// Apply container style
	style := m.styles.Content
	if m.focused {
		style = m.styles.ContentActive
	}

	return style.Width(m.width).Height(m.height).Render(body)
}

// renderHeader renders the plan header with progress
func (m Model) renderHeader() string {
	if m.plan == nil {
		return ""
	}

	// Title
	title := m.plan.DisplayName
	if title == "" {
		title = m.plan.Name
	}
	titleStyled := m.styles.Title.Render(title)

	// Progress bar
	barWidth := 20
	progress := renderProgressBar(
		m.plan.Stats.CompletedTodos,
		m.plan.Stats.TotalTodos,
		barWidth,
		m.styles,
	)

	// Progress text
	progressText := m.styles.Subtitle.Render(fmt.Sprintf(" %d/%d todos",
		m.plan.Stats.CompletedTodos,
		m.plan.Stats.TotalTodos,
	))

	return lipgloss.JoinHorizontal(lipgloss.Center,
		titleStyled,
		"  ",
		progress,
		progressText,
	) + "\n"
}

func renderProgressBar(completed, total, width int, s styles.Styles) string {
	if total == 0 {
		return s.ProgressEmpty.Render(strings.Repeat("░", width))
	}

	filled := int(float64(completed) / float64(total) * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled

	return s.ProgressFilled.Render(strings.Repeat("█", filled)) +
		s.ProgressEmpty.Render(strings.Repeat("░", empty))
}
