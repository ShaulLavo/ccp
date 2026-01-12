package statusbar

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/shaul/ccp/internal/model"
	"github.com/shaul/ccp/internal/ui/styles"
)

// ViewMode represents the current view mode
type ViewMode int

const (
	ViewNormal ViewMode = iota
	ViewTodos
)

// Model represents the status bar state
type Model struct {
	plan     *model.Plan
	viewMode ViewMode
	width    int
	styles   styles.Styles
	message  string
	msgTime  time.Time
}

// New creates a new status bar
func New(s styles.Styles) Model {
	return Model{
		styles: s,
	}
}

// SetPlan sets the current plan
func (m *Model) SetPlan(plan *model.Plan) {
	m.plan = plan
}

// SetViewMode sets the current view mode
func (m *Model) SetViewMode(mode ViewMode) {
	m.viewMode = mode
}

// SetWidth sets the status bar width
func (m *Model) SetWidth(width int) {
	m.width = width
}

// SetMessage sets a temporary message
func (m *Model) SetMessage(msg string) {
	m.message = msg
	m.msgTime = time.Now()
}

// View renders the status bar
func (m Model) View() string {
	// Left side: mode indicator
	var mode string
	switch m.viewMode {
	case ViewNormal:
		mode = m.styles.HelpKey.Render(" NORMAL ")
	case ViewTodos:
		mode = m.styles.HelpKey.Render(" TODOS ")
	}

	// Center: message or plan info
	var center string
	if m.message != "" && time.Since(m.msgTime) < 3*time.Second {
		center = m.styles.Subtitle.Render(m.message)
	} else if m.plan != nil {
		center = m.styles.Muted.Render(m.plan.Name + ".md")
	}

	// Right side: key hints
	hints := []string{
		m.styles.HelpKey.Render("?") + m.styles.HelpDesc.Render(" help"),
		m.styles.HelpKey.Render("q") + m.styles.HelpDesc.Render(" quit"),
	}
	right := strings.Join(hints, "  ")

	// Calculate padding
	leftLen := lipgloss.Width(mode)
	centerLen := lipgloss.Width(center)
	rightLen := lipgloss.Width(right)

	availableSpace := m.width - leftLen - rightLen - 4
	if availableSpace < 0 {
		availableSpace = 0
	}

	leftPad := (availableSpace - centerLen) / 2
	if leftPad < 0 {
		leftPad = 0
	}

	rightPad := availableSpace - centerLen - leftPad
	if rightPad < 0 {
		rightPad = 0
	}

	return fmt.Sprintf("%s%s%s%s%s",
		mode,
		strings.Repeat(" ", leftPad),
		center,
		strings.Repeat(" ", rightPad),
		right,
	)
}
