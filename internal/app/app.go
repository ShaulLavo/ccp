package app

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/shaul/ccp/internal/config"
	"github.com/shaul/ccp/internal/model"
	"github.com/shaul/ccp/internal/ui/components/content"
	"github.com/shaul/ccp/internal/ui/components/sidebar"
	"github.com/shaul/ccp/internal/ui/components/statusbar"
	"github.com/shaul/ccp/internal/ui/components/todos"
	"github.com/shaul/ccp/internal/ui/styles"
)

// Panel represents a focusable panel
type Panel int

const (
	PanelSidebar Panel = iota
	PanelContent
)

// ViewMode represents the current view mode
type ViewMode int

const (
	ViewNormal ViewMode = iota
	ViewTodos
)

// Model is the main application model
type Model struct {
	// Layout
	width        int
	height       int
	focusedPanel Panel
	sidebarWidth int

	// Components
	sidebar   sidebar.Model
	content   content.Model
	todos     todos.Model
	statusbar statusbar.Model
	help      help.Model

	// State
	plans      []model.Plan
	activePlan *model.Plan
	viewMode   ViewMode
	showHelp   bool
	err        error

	// Config
	config config.Config
	styles styles.Styles
	keyMap KeyMap
}

// New creates a new application model
func New(cfg config.Config) Model {
	s := styles.DefaultStyles()

	return Model{
		sidebarWidth: 30,
		focusedPanel: PanelSidebar,
		viewMode:     ViewNormal,

		sidebar:   sidebar.New(nil, s),
		content:   content.New(s),
		todos:     todos.New(s),
		statusbar: statusbar.New(s),
		help:      help.New(),

		config: cfg,
		styles: s,
		keyMap: DefaultKeyMap(),
	}
}

// Init initializes the application
func (m Model) Init() tea.Cmd {
	return LoadPlansCmd(m.config.PlansDir)
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateSizes()
		return m, nil

	case tea.KeyMsg:
		// Global keybindings
		switch {
		case key.Matches(msg, m.keyMap.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keyMap.Help):
			m.showHelp = !m.showHelp
			return m, nil

		case key.Matches(msg, m.keyMap.FocusNext):
			m.cycleFocus(1)
			return m, nil

		case key.Matches(msg, m.keyMap.FocusPrev):
			m.cycleFocus(-1)
			return m, nil

		case key.Matches(msg, m.keyMap.ViewMode1):
			m.viewMode = ViewNormal
			m.statusbar.SetViewMode(statusbar.ViewNormal)
			return m, nil

		case key.Matches(msg, m.keyMap.ViewMode2):
			m.viewMode = ViewTodos
			m.statusbar.SetViewMode(statusbar.ViewTodos)
			return m, nil

		case key.Matches(msg, m.keyMap.Edit):
			if m.activePlan != nil {
				return m, OpenEditorCmd(m.activePlan.Path, m.config.Editor)
			}

		case key.Matches(msg, m.keyMap.Refresh):
			return m, LoadPlansCmd(m.config.PlansDir)
		}

		// Handle enter key to select plan from sidebar
		if m.focusedPanel == PanelSidebar && msg.String() == "enter" {
			if plan := m.sidebar.SelectedPlan(); plan != nil {
				m.activePlan = plan
				m.content.SetPlan(plan)
				m.todos.SetTodos(plan.Todos)
				m.statusbar.SetPlan(plan)
				// Move focus to content
				m.focusedPanel = PanelContent
				m.updateFocus()
			}
			return m, nil
		}

	case PlansLoadedMsg:
		if msg.Err != nil {
			m.err = msg.Err
			return m, nil
		}
		m.plans = msg.Plans
		m.sidebar.SetPlans(msg.Plans)

		// Auto-select first plan if none selected
		if m.activePlan == nil && len(msg.Plans) > 0 {
			m.activePlan = &msg.Plans[0]
			m.content.SetPlan(m.activePlan)
			m.todos.SetTodos(m.activePlan.Todos)
			m.statusbar.SetPlan(m.activePlan)
		}
		return m, nil

	case todos.TodoToggledMsg:
		if m.activePlan != nil {
			return m, ToggleTodoCmd(m.activePlan, msg.Todo)
		}

	case TodoToggledMsg:
		if msg.Err != nil {
			m.statusbar.SetMessage("Error: " + msg.Err.Error())
		} else {
			// Update the todos component
			newTodo := msg.Todo.Toggle()
			m.todos.UpdateTodo(newTodo)
			m.statusbar.SetMessage("Todo updated")

			// Update sidebar to reflect new completion count
			m.sidebar.SetPlans(m.plans)
		}
		return m, nil

	case EditorFinishedMsg:
		// Reload the plan after editing
		if m.activePlan != nil {
			return m, ReloadPlanCmd(m.activePlan.Path)
		}

	case PlanSelectedMsg:
		if msg.Plan != nil {
			// Update the active plan with reloaded content
			m.activePlan = msg.Plan
			m.content.SetPlan(msg.Plan)
			m.todos.SetTodos(msg.Plan.Todos)
			m.statusbar.SetPlan(msg.Plan)

			// Also update in plans list
			for i := range m.plans {
				if m.plans[i].Path == msg.Plan.Path {
					m.plans[i] = *msg.Plan
					break
				}
			}
			m.sidebar.SetPlans(m.plans)
		}
		return m, nil
	}

	// Delegate to focused component
	switch m.focusedPanel {
	case PanelSidebar:
		var cmd tea.Cmd
		m.sidebar, cmd = m.sidebar.Update(msg)
		cmds = append(cmds, cmd)

	case PanelContent:
		if m.viewMode == ViewTodos {
			var cmd tea.Cmd
			m.todos, cmd = m.todos.Update(msg)
			cmds = append(cmds, cmd)
		} else {
			var cmd tea.Cmd
			m.content, cmd = m.content.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the application
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	// Help overlay
	if m.showHelp {
		return m.renderHelp()
	}

	// Main layout
	sidebarView := m.sidebar.View()

	var contentView string
	if m.viewMode == ViewTodos {
		// Wrap todos in the content style
		style := m.styles.Content
		if m.focusedPanel == PanelContent {
			style = m.styles.ContentActive
		}
		contentView = style.
			Width(m.width - m.sidebarWidth - 4).
			Height(m.height - 3).
			Render(m.todos.View())
	} else {
		contentView = m.content.View()
	}

	// Join sidebar and content
	main := lipgloss.JoinHorizontal(lipgloss.Top, sidebarView, contentView)

	// Add status bar
	m.statusbar.SetWidth(m.width)
	status := m.statusbar.View()

	return lipgloss.JoinVertical(lipgloss.Left, main, status)
}

// updateSizes updates component sizes based on window dimensions
func (m *Model) updateSizes() {
	contentWidth := m.width - m.sidebarWidth - 2
	contentHeight := m.height - 2

	m.sidebar.SetSize(m.sidebarWidth, contentHeight)
	m.content.SetSize(contentWidth, contentHeight)
	m.todos.SetSize(contentWidth-4, contentHeight-4)
	m.statusbar.SetWidth(m.width)

	m.updateFocus()
}

// updateFocus updates focus state on components
func (m *Model) updateFocus() {
	m.sidebar.SetFocused(m.focusedPanel == PanelSidebar)
	m.content.SetFocused(m.focusedPanel == PanelContent)
	m.todos.SetFocused(m.focusedPanel == PanelContent && m.viewMode == ViewTodos)
}

// cycleFocus cycles focus between panels
func (m *Model) cycleFocus(direction int) {
	panels := []Panel{PanelSidebar, PanelContent}
	current := int(m.focusedPanel)
	next := (current + direction + len(panels)) % len(panels)
	m.focusedPanel = panels[next]
	m.updateFocus()
}

// renderHelp renders the help overlay
func (m Model) renderHelp() string {
	helpText := `
  CCP - Claude Code Plans Viewer

  Navigation
  ──────────
  j/k, ↑/↓     Move cursor up/down
  g/G          Go to top/bottom
  tab          Switch panel focus
  enter        Select plan

  Views
  ─────
  1            Normal view (markdown)
  2            Todos view

  Actions
  ───────
  x, space     Toggle todo checkbox
  e            Edit in $EDITOR
  r            Refresh plans

  General
  ───────
  ?            Toggle this help
  q            Quit

  Press any key to close help...
`

	// Use the primary color from theme
	primaryColor := lipgloss.AdaptiveColor{Light: "#E07850", Dark: "#FF9770"}

	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(1, 2).
		Width(50)

	centered := lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		style.Render(helpText),
	)

	return centered
}
