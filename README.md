# CCP - Claude Code Plans Viewer

A beautiful terminal UI for viewing and managing Claude Code plans, built with the [Charm](https://charm.sh) ecosystem.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)

## Features

- **List Plans** - Browse all Claude Code plans with completion progress
- **Markdown Rendering** - Beautiful syntax-highlighted plan content
- **Interactive Todos** - Check/uncheck tasks directly in the TUI
- **Vim Keybindings** - Navigate with familiar j/k, g/G commands
- **External Editor** - Edit plans in your `$EDITOR`
- **Dual View Modes** - Switch between markdown and todos-only views

## Installation

```bash
# Clone the repository
git clone https://github.com/shaul/ccp.git
cd ccp

# Build
go build -o ccp ./cmd/ccp

# Install to PATH (optional)
go install ./cmd/ccp
```

## Usage

```bash
# Run the TUI
ccp

# Plans are read from ~/.claude/plans/
```

## Keybindings

| Key | Action |
|-----|--------|
| `j/k` | Navigate up/down |
| `g/G` | Go to top/bottom |
| `tab` | Switch panel focus |
| `enter` | Select plan |
| `1` | Normal view (markdown) |
| `2` | Todos view |
| `x/space` | Toggle todo checkbox |
| `e` | Edit in $EDITOR |
| `r` | Refresh plans |
| `?` | Show help |
| `q` | Quit |

## Built With

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - Components
- [Glamour](https://github.com/charmbracelet/glamour) - Markdown rendering

## License

MIT
