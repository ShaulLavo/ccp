# CCP - Claude Code Plans Viewer

A beautiful TUI application for viewing and managing Claude Code plans.

## Project Overview

This is a Go terminal application built with the Charm ecosystem. It provides a friendly interface for:
- Listing all Claude Code plans from `~/.claude/plans/`
- Viewing plan content with rendered markdown
- Interactively checking/unchecking todo items
- Editing plans in external editor

## Tech Stack

| Library | Version | Purpose | Docs |
|---------|---------|---------|------|
| Bubble Tea | v1.3.10 | TUI framework (Elm architecture) | `docs/charm/bubbletea.md` |
| Lip Gloss | v1.1.1 | Styling and layout | `docs/charm/lipgloss.md` |
| Bubbles | v0.21.1 | Pre-built components | `docs/charm/bubbles.md` |
| Glamour | v0.10.0 | Markdown rendering | `docs/charm/glamour.md` |
| Huh | v0.8.0 | Forms and prompts | `docs/charm/huh.md` |
| Log | v0.4.2 | Structured logging | `docs/charm/log.md` |
| Harmonica | v0.2.0 | Animations | `docs/charm/harmonica.md` |

### Additional Charm Tools (Reference)
- **Wish** - SSH app framework (`docs/charm/wish.md`)
- **Gum** - Shell scripting tool (`docs/charm/gum.md`)
- **VHS** - Terminal GIF recorder (`docs/charm/vhs.md`)

## Architecture

```
cmd/ccp/main.go          # Entry point
internal/
├── app/                 # Main application model
│   ├── app.go          # Bubble Tea model (Init, Update, View)
│   ├── messages.go     # Custom message types
│   ├── commands.go     # Async commands (file I/O)
│   └── keymap.go       # Keybinding definitions
├── model/               # Domain models
│   ├── plan.go         # Plan struct
│   ├── todo.go         # Todo item struct
│   └── parser.go       # Markdown parsing
├── ui/                  # UI layer
│   ├── components/     # Reusable components
│   │   ├── sidebar/    # Plan list
│   │   ├── content/    # Markdown viewer
│   │   ├── todos/      # Interactive todos
│   │   └── statusbar/  # Bottom bar
│   └── styles/         # Theme and styling
│       ├── theme.go    # Color definitions
│       └── styles.go   # Lip Gloss styles
├── fs/                  # File operations
│   ├── loader.go       # Load plan files
│   └── writer.go       # Update todo checkboxes
└── config/              # Configuration
    └── config.go       # App settings
```

## Key Patterns

### Bubble Tea (Elm Architecture)
Every component follows the pattern:
```go
type Model struct { /* state */ }
func (m Model) Init() tea.Cmd { /* initial command */ }
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) { /* handle messages */ }
func (m Model) View() string { /* render to string */ }
```

### Message Flow
1. User input becomes `tea.KeyMsg`
2. `Update()` handles the message
3. Returns new model + optional `tea.Cmd`
4. `View()` renders the new state

### Styling with Lip Gloss
```go
style := lipgloss.NewStyle().
    Foreground(lipgloss.Color("#FF9770")).
    Bold(true).
    Padding(1, 2)
```

## Keybindings

| Key | Action |
|-----|--------|
| `j/k` | Navigate up/down |
| `tab` | Switch panel focus |
| `enter` | Select plan |
| `x/space` | Toggle todo checkbox |
| `e` | Edit in $EDITOR |
| `/` | Filter/search |
| `?` | Show help |
| `q` | Quit |

## Plan File Format

Plans are markdown files in `~/.claude/plans/` with:
- `# Title` - Plan name
- `## Phase N: Name` - Phases
- `- [ ] Task` / `- [x] Task` - Todos
- Code blocks, tables, and standard markdown

## Development Commands

```bash
# Build
go build -o ccp ./cmd/ccp

# Run
./ccp

# Run with hot reload (using air)
air

# Test
go test ./...

# Lint
golangci-lint run
```

## Future Expansion

This project is designed for growth:
- **Plan Creation** - Add Huh forms for new plans
- **Templates** - Starter plan templates
- **Git Integration** - Version control for plans
- **SSH Access** - Remote plan viewing with Wish
- **Demo Recording** - Use VHS for documentation

## Resources

- [Charm.land](https://charm.land) - Official Charm ecosystem site
- [Bubble Tea Tutorial](https://github.com/charmbracelet/bubbletea/tree/master/tutorials)
- [Lip Gloss Examples](https://github.com/charmbracelet/lipgloss/tree/master/examples)
- [Bubbles Components](https://github.com/charmbracelet/bubbles)
