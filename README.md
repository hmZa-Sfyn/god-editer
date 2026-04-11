# gide — A Fast TUI Code Editor in Go

## Build
```bash
go mod init gide
go get github.com/nsf/termbox-go
go build -o gide .
./gide myfile.go
```

## Keybindings

| Key | Action |
|-----|--------|
| Arrows | Move cursor |
| Shift/Ctrl+Arrows | Select text |
| Alt+Arrows | Move 10x / move line up/down |
| Ctrl+Left/Right | Word jump |
| Ctrl+S | Save |
| Ctrl+Z / Ctrl+Y | Undo / Redo |
| Ctrl+C / Ctrl+X / Ctrl+V | Copy / Cut / Paste |
| Ctrl+D | Delete selection |
| Ctrl+F | Find |
| Ctrl+H | Replace (use :replace <find> <replace>) |
| Ctrl+T | Toggle Terminal tab |
| Ctrl+E | Toggle File Explorer |
| Alt+E | Open Explorer in current file's directory |
| Ctrl+O | Open file (via explorer) |
| Ctrl+N / Ctrl+P | Next / Prev tab |
| Ctrl+W | Close tab |
| Alt+1..9,0 | Jump to tab 1–10 |
| Ctrl+: | Command palette |
| Ctrl+Esc | Parent directory (in explorer) |
| Ctrl+P | Parent directory (in explorer) |

## Commands (in palette)

| Command | Action |
|---------|--------|
| `:w` | Save |
| `:q` | Quit tab |
| `:q!` | Force quit |
| `:wq` / `:x` | Save + quit |
| `:o <path> [line]` | Open file [at line] |
| `:sp <path>` | Open in split (new tab) |
| `:e` | File explorer |
| `:e .` | File explorer in current file's directory |
| `:t` | Terminal tab |
| `:cmd <bash>` | Run shell command |
| `:config` | Edit `~/.gide.conf` |
| `:theme <name>` | Change theme |
| `:tab` | List tabs |
| `:tab <n>` | Switch to tab |
| `:goto <line>` | Go to line |
| `:b <dir>` | Open explorer in directory |
| `:init` | Edit init file `~/.gide-init` |
| `:replace <find> <replace>` | Replace all occurrences |
| `:full` | Load full file (for large files) |
| `:help` | Show help |

## Features

- Syntax highlighting for Go, JS, Python, Shell, Markdown
- Multiple themes (dark, monokai, solarized, light)
- File explorer with navigation
- Terminal integration
- Undo/Redo
- Find and replace
- Large file support (loads in chunks)
- Command history
- Init file for startup commands
- Autocomplete in command palette
- Selection with arrow keys
- Parent directory navigation in explorer

## Init File

Create `~/.gide-init` with commands to run on startup, e.g.:

```
theme monokai
```

## Themes

Available themes: dark, monokai, solarized, light

## Syntax Support

- Go (.go)
- JavaScript (.js)
- Python (.py)
- Shell (.sh)
- Markdown (.md)
