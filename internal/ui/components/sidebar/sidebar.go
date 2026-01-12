package sidebar

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/shaul/ccp/internal/model"
	"github.com/shaul/ccp/internal/ui/styles"
)

// KeyMap defines the keybindings for the sidebar
type KeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Top    key.Binding
	Bottom key.Binding
	Select key.Binding
}

// DefaultKeyMap returns the default sidebar keybindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:     key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "up")),
		Down:   key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "down")),
		Top:    key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "top")),
		Bottom: key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "bottom")),
		Select: key.NewBinding(key.WithKeys("enter", "l"), key.WithHelp("enter", "select")),
	}
}

// Model represents the sidebar state
type Model struct {
	plans    []model.Plan
	cursor   int
	focused  bool
	width    int
	height   int
	styles   styles.Styles
	keyMap   KeyMap
}

// New creates a new sidebar model
func New(plans []model.Plan, s styles.Styles) Model {
	return Model{
		plans:  plans,
		cursor: 0,
		styles: s,
		keyMap: DefaultKeyMap(),
	}
}

// SetPlans updates the plan list
func (m *Model) SetPlans(plans []model.Plan) {
	m.plans = plans
	if m.cursor >= len(plans) {
		m.cursor = max(0, len(plans)-1)
	}
}

// SetFocused sets the focus state
func (m *Model) SetFocused(focused bool) {
	m.focused = focused
}

// SetSize sets the component dimensions
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SelectedPlan returns the currently selected plan
func (m Model) SelectedPlan() *model.Plan {
	if len(m.plans) == 0 || m.cursor >= len(m.plans) {
		return nil
	}
	return &m.plans[m.cursor]
}

// SelectedIndex returns the current cursor position
func (m Model) SelectedIndex() int {
	return m.cursor
}

// Init initializes the sidebar
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keyMap.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, m.keyMap.Down):
			if m.cursor < len(m.plans)-1 {
				m.cursor++
			}
		case key.Matches(msg, m.keyMap.Top):
			m.cursor = 0
		case key.Matches(msg, m.keyMap.Bottom):
			m.cursor = max(0, len(m.plans)-1)
		}
	}

	return m, nil
}

// View renders the sidebar
func (m Model) View() string {
	if len(m.plans) == 0 {
		return m.styles.Muted.Render("No plans found")
	}

	var b strings.Builder

	// Title
	title := m.styles.ListTitle.Render("Plans")
	b.WriteString(title)
	b.WriteString("\n")

	// Calculate visible range
	visibleHeight := m.height - 4 // Account for borders and title
	startIdx := 0
	if m.cursor >= visibleHeight {
		startIdx = m.cursor - visibleHeight + 1
	}

	endIdx := min(startIdx+visibleHeight, len(m.plans))

	// Render plan items
	for i := startIdx; i < endIdx; i++ {
		plan := m.plans[i]

		// Progress indicator
		progress := fmt.Sprintf("%d/%d",
			plan.Stats.CompletedTodos,
			plan.Stats.TotalTodos,
		)

		// Plan name (truncate if needed)
		name := plan.DisplayName
		if name == "" {
			name = plan.Name
		}
		maxNameLen := m.width - 12 // Leave room for progress
		if len(name) > maxNameLen {
			name = name[:maxNameLen-3] + "..."
		}

		// Build line
		var line string
		if i == m.cursor {
			cursor := m.styles.TodoCursor.Render("> ")
			nameStyled := m.styles.ListItemSelected.Render(name)
			progressStyled := m.styles.Muted.Render(progress)
			line = cursor + nameStyled + " " + progressStyled
		} else {
			nameStyled := m.styles.ListItem.Render(name)
			progressStyled := m.styles.Muted.Render(progress)
			line = "  " + nameStyled + " " + progressStyled
		}

		b.WriteString(line)
		if i < endIdx-1 {
			b.WriteString("\n")
		}
	}

	// Apply sidebar style based on focus
	content := b.String()
	style := m.styles.Sidebar
	if m.focused {
		style = m.styles.SidebarActive
	}

	return style.Width(m.width).Height(m.height).Render(content)
}

// RenderProgressBar renders a simple progress bar
func RenderProgressBar(completed, total, width int, s styles.Styles) string {
	if total == 0 {
		return s.ProgressEmpty.Render(strings.Repeat("░", width))
	}

	filled := int(float64(completed) / float64(total) * float64(width))
	empty := width - filled

	return s.ProgressFilled.Render(strings.Repeat("█", filled)) +
		s.ProgressEmpty.Render(strings.Repeat("░", empty))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
