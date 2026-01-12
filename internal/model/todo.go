package model

// Todo represents a checkbox item in a plan
type Todo struct {
	Text      string
	Completed bool
	Line      int // line number in file (0-indexed)
	Indent    int // nesting level (number of spaces / 2)
}

// Toggle returns a copy of the todo with Completed flipped
func (t Todo) Toggle() Todo {
	return Todo{
		Text:      t.Text,
		Completed: !t.Completed,
		Line:      t.Line,
		Indent:    t.Indent,
	}
}
