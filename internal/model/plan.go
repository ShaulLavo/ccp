package model

import "time"

// Plan represents a Claude Code plan file
type Plan struct {
	Path        string
	Name        string // filename without extension (e.g., "sunny-gathering-kahan")
	DisplayName string // title from # heading
	Overview    string // first paragraph/section
	Phases      []Phase
	Todos       []Todo
	RawContent  string
	ModTime     time.Time
	Stats       PlanStats
}

// Phase represents a plan phase/section
type Phase struct {
	Title    string
	Level    int // heading level (2 for ##, 3 for ###)
	Content  string
	LineNum  int
}

// PlanStats holds computed statistics about a plan
type PlanStats struct {
	TotalTodos     int
	CompletedTodos int
	Phases         int
}

// CompletionPercent returns the percentage of completed todos
func (s PlanStats) CompletionPercent() float64 {
	if s.TotalTodos == 0 {
		return 100.0
	}
	return float64(s.CompletedTodos) / float64(s.TotalTodos) * 100.0
}
