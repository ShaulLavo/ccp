package todos

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/shaul/ccp/internal/model"
	"github.com/shaul/ccp/internal/ui/styles"
)

// TodoToggledMsg is sent when a todo is toggled
type TodoToggledMsg struct {
	Todo model.Todo
}

// KeyMap defines the keybindings for the todos view
type KeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Toggle key.Binding
	Top    key.Binding
	Bottom key.Binding
}

// DefaultKeyMap returns the default todos keybindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:     key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "up")),
		Down:   key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "down")),
		Toggle: key.NewBinding(key.WithKeys("x", " "), key.WithHelp("x/space", "toggle")),
		Top:    key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "top")),
		Bottom: key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "bottom")),
	}
}

// Model represents the todos list state
type Model struct {
	todos   []model.Todo
	cursor  int
	focused bool
	width   int
	height  int
	offset  int // scroll offset
	styles  styles.Styles
	keyMap  KeyMap
}

// New creates a new todos model
func New(s styles.Styles) Model {
	return Model{
		styles: s,
		keyMap: DefaultKeyMap(),
	}
}

// SetTodos updates the todo list
func (m *Model) SetTodos(todos []model.Todo) {
	m.todos = todos
	if m.cursor >= len(todos) {
		m.cursor = max(0, len(todos)-1)
	}
	m.offset = 0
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

// Init initializes the todos list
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
				m.ensureVisible()
			}
		case key.Matches(msg, m.keyMap.Down):
			if m.cursor < len(m.todos)-1 {
				m.cursor++
				m.ensureVisible()
			}
		case key.Matches(msg, m.keyMap.Top):
			m.cursor = 0
			m.offset = 0
		case key.Matches(msg, m.keyMap.Bottom):
			m.cursor = max(0, len(m.todos)-1)
			m.ensureVisible()
		case key.Matches(msg, m.keyMap.Toggle):
			if m.cursor < len(m.todos) {
				return m, func() tea.Msg {
					return TodoToggledMsg{Todo: m.todos[m.cursor]}
				}
			}
		}
	}

	return m, nil
}

// ensureVisible adjusts scroll offset to keep cursor visible
func (m *Model) ensureVisible() {
	visibleHeight := m.height - 4
	if visibleHeight < 1 {
		visibleHeight = 10
	}

	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visibleHeight {
		m.offset = m.cursor - visibleHeight + 1
	}
}

// View renders the todos list
func (m Model) View() string {
	if len(m.todos) == 0 {
		return m.styles.Muted.Render("No todos in this plan")
	}

	var b strings.Builder

	// Calculate visible range
	visibleHeight := m.height - 4
	if visibleHeight < 1 {
		visibleHeight = 10
	}

	endIdx := min(m.offset+visibleHeight, len(m.todos))

	// Render todos
	for i := m.offset; i < endIdx; i++ {
		todo := m.todos[i]

		// Indent
		indent := strings.Repeat("  ", todo.Indent)

		// Checkbox
		var checkbox string
		if todo.Completed {
			checkbox = m.styles.TodoCheckbox.Render("[x]")
		} else {
			checkbox = m.styles.Muted.Render("[ ]")
		}

		// Text
		var text string
		if todo.Completed {
			text = m.styles.TodoChecked.Render(todo.Text)
		} else {
			text = m.styles.TodoUnchecked.Render(todo.Text)
		}

		// Cursor
		var cursor string
		if i == m.cursor && m.focused {
			cursor = m.styles.TodoCursor.Render("> ")
		} else {
			cursor = "  "
		}

		line := fmt.Sprintf("%s%s%s %s", cursor, indent, checkbox, text)
		b.WriteString(line)

		if i < endIdx-1 {
			b.WriteString("\n")
		}
	}

	// Scroll indicator if needed
	if len(m.todos) > visibleHeight {
		scrollInfo := fmt.Sprintf("\n%s",
			m.styles.Muted.Render(fmt.Sprintf("(%d/%d)", m.cursor+1, len(m.todos))),
		)
		b.WriteString(scrollInfo)
	}

	return b.String()
}

// UpdateTodo updates a todo in the list (after toggle)
func (m *Model) UpdateTodo(todo model.Todo) {
	for i := range m.todos {
		if m.todos[i].Line == todo.Line {
			m.todos[i].Completed = todo.Completed
			break
		}
	}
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
