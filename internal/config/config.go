package config

import (
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	PlansDir string
	Editor   string
}

// Default returns the default configuration
func Default() Config {
	home, _ := os.UserHomeDir()

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim"
	}

	return Config{
		PlansDir: filepath.Join(home, ".claude", "plans"),
		Editor:   editor,
	}
}
