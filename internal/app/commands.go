package app

import (
	"os"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shaul/ccp/internal/fs"
	"github.com/shaul/ccp/internal/model"
)

// LoadPlansCmd loads all plans from the given directory
func LoadPlansCmd(dir string) tea.Cmd {
	return func() tea.Msg {
		plans, err := fs.LoadAllPlans(dir)
		return PlansLoadedMsg{Plans: plans, Err: err}
	}
}

// ToggleTodoCmd toggles a todo and saves the file
func ToggleTodoCmd(plan *model.Plan, todo model.Todo) tea.Cmd {
	return func() tea.Msg {
		err := fs.ToggleTodo(plan, todo)
		return TodoToggledMsg{Plan: plan, Todo: todo, Err: err}
	}
}

// OpenEditorCmd opens the plan in the external editor
func OpenEditorCmd(path string, editor string) tea.Cmd {
	c := exec.Command(editor, path)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	return tea.ExecProcess(c, func(err error) tea.Msg {
		return EditorFinishedMsg{Err: err}
	})
}

// ReloadPlanCmd reloads a single plan from disk
func ReloadPlanCmd(path string) tea.Cmd {
	return func() tea.Msg {
		plan, err := fs.LoadPlan(path)
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return PlanSelectedMsg{Plan: &plan}
	}
}
