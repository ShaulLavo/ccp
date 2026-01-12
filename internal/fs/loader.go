package fs

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/shaul/ccp/internal/model"
)

// DefaultPlansDir returns the default plans directory
func DefaultPlansDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", "plans")
}

// LoadAllPlans loads all plan files from the given directory
func LoadAllPlans(dir string) ([]model.Plan, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var plans []model.Plan
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		plan, err := LoadPlan(path)
		if err != nil {
			continue // Skip invalid plans
		}
		plans = append(plans, plan)
	}

	// Sort by modification time (most recent first)
	sort.Slice(plans, func(i, j int) bool {
		return plans[i].ModTime.After(plans[j].ModTime)
	})

	return plans, nil
}

// LoadPlan loads a single plan file
func LoadPlan(path string) (model.Plan, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return model.Plan{}, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return model.Plan{}, err
	}

	plan := model.ParsePlan(string(content))
	plan.Path = path
	plan.Name = strings.TrimSuffix(filepath.Base(path), ".md")
	plan.ModTime = info.ModTime()

	return *plan, nil
}
