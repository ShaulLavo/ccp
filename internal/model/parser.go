package model

import (
	"regexp"
	"strings"
)

var (
	// Match markdown headings: # Title, ## Section, etc.
	headingRegex = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)

	// Match todo items: - [ ] task or - [x] task or - [X] task
	todoRegex = regexp.MustCompile(`^(\s*)-\s+\[([ xX])\]\s+(.+)$`)

	// Match phase headings: ## Phase 1: Name or ## Phase: Name
	phaseRegex = regexp.MustCompile(`(?i)^##\s+phase\s*\d*:?\s*(.+)$`)
)

// ParsePlan parses markdown content into a Plan struct
func ParsePlan(content string) *Plan {
	lines := strings.Split(content, "\n")
	plan := &Plan{
		RawContent: content,
		Todos:      make([]Todo, 0),
		Phases:     make([]Phase, 0),
	}

	var overviewLines []string
	foundFirstHeading := false
	foundSecondHeading := false

	for i, line := range lines {
		// Check for headings
		if matches := headingRegex.FindStringSubmatch(line); matches != nil {
			level := len(matches[1])
			title := strings.TrimSpace(matches[2])

			// First # heading is the title
			if level == 1 && !foundFirstHeading {
				plan.DisplayName = title
				foundFirstHeading = true
				continue
			}

			// Mark when we hit a second heading (end of overview)
			if foundFirstHeading && !foundSecondHeading && level >= 2 {
				foundSecondHeading = true
				plan.Overview = strings.TrimSpace(strings.Join(overviewLines, "\n"))
			}

			// Track phases
			if phaseRegex.MatchString(line) {
				plan.Phases = append(plan.Phases, Phase{
					Title:   title,
					Level:   level,
					LineNum: i,
				})
			}
		}

		// Collect overview text (between title and first ## heading)
		if foundFirstHeading && !foundSecondHeading {
			overviewLines = append(overviewLines, line)
		}

		// Check for todos
		if matches := todoRegex.FindStringSubmatch(line); matches != nil {
			indent := len(matches[1]) / 2 // Convert spaces to indent level
			completed := matches[2] == "x" || matches[2] == "X"
			text := strings.TrimSpace(matches[3])

			plan.Todos = append(plan.Todos, Todo{
				Text:      text,
				Completed: completed,
				Line:      i,
				Indent:    indent,
			})
		}
	}

	// If no second heading found, use all collected lines as overview
	if foundFirstHeading && !foundSecondHeading {
		plan.Overview = strings.TrimSpace(strings.Join(overviewLines, "\n"))
	}

	// Calculate stats
	plan.Stats = calculateStats(plan)

	return plan
}

// calculateStats computes plan statistics
func calculateStats(plan *Plan) PlanStats {
	completed := 0
	for _, todo := range plan.Todos {
		if todo.Completed {
			completed++
		}
	}

	return PlanStats{
		TotalTodos:     len(plan.Todos),
		CompletedTodos: completed,
		Phases:         len(plan.Phases),
	}
}

// UpdateTodoInContent toggles a todo checkbox in the content
func UpdateTodoInContent(content string, lineNum int, completed bool) string {
	lines := strings.Split(content, "\n")

	if lineNum < 0 || lineNum >= len(lines) {
		return content
	}

	line := lines[lineNum]

	if completed {
		// Mark as complete: [ ] -> [x]
		line = strings.Replace(line, "[ ]", "[x]", 1)
	} else {
		// Mark as incomplete: [x] or [X] -> [ ]
		line = strings.Replace(line, "[x]", "[ ]", 1)
		line = strings.Replace(line, "[X]", "[ ]", 1)
	}

	lines[lineNum] = line
	return strings.Join(lines, "\n")
}
