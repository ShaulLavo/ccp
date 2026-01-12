package app

import "github.com/shaul/ccp/internal/model"

// PlansLoadedMsg is sent when plans are loaded from disk
type PlansLoadedMsg struct {
	Plans []model.Plan
	Err   error
}

// PlanSelectedMsg is sent when a plan is selected
type PlanSelectedMsg struct {
	Plan *model.Plan
}

// TodoToggledMsg is sent when a todo is toggled
type TodoToggledMsg struct {
	Plan *model.Plan
	Todo model.Todo
	Err  error
}

// ErrorMsg represents an error
type ErrorMsg struct {
	Err error
}

// EditorFinishedMsg is sent when the editor closes
type EditorFinishedMsg struct {
	Err error
}
