package fs

import (
	"os"

	"github.com/shaul/ccp/internal/model"
)

// ToggleTodo toggles a todo item in a plan file and saves it
func ToggleTodo(plan *model.Plan, todo model.Todo) error {
	// Toggle the completion state
	newCompleted := !todo.Completed

	// Update the content
	newContent := model.UpdateTodoInContent(plan.RawContent, todo.Line, newCompleted)

	// Write back to file
	err := os.WriteFile(plan.Path, []byte(newContent), 0644)
	if err != nil {
		return err
	}

	// Update the plan in memory
	plan.RawContent = newContent

	// Update the specific todo
	for i := range plan.Todos {
		if plan.Todos[i].Line == todo.Line {
			plan.Todos[i].Completed = newCompleted
			break
		}
	}

	// Recalculate stats
	completed := 0
	for _, t := range plan.Todos {
		if t.Completed {
			completed++
		}
	}
	plan.Stats.CompletedTodos = completed

	return nil
}

// SavePlan saves the plan content to disk
func SavePlan(plan *model.Plan) error {
	return os.WriteFile(plan.Path, []byte(plan.RawContent), 0644)
}
