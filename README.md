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
| Alt+Arrows | Move 10x / move line up/down |
| Ctrl+Left/Right | Word jump |
| Ctrl+S | Save |
| Ctrl+Z / Ctrl+Y | Undo / Redo |
| Ctrl+C / Ctrl+X / Ctrl+V | Copy / Cut / Paste |
| Ctrl+T | Toggle Terminal tab |
| Ctrl+E | Toggle File Explorer |
| Ctrl+O | Open file (via explorer) |
| Ctrl+N / Ctrl+P | Next / Prev tab |
| Ctrl+W | Close tab |
| Alt+1..9,0 | Jump to tab 1–10 |
| Ctrl+: | Command palette |

## Commands (in palette)

| Command | Action |
|---------|--------|
| `:w` | Save |
| `:q` | Quit tab |
| `:wq` / `:x` | Save + quit |
| `:o <path>` | Open file |
| `:sp <path>` | Open in split (new tab) |
| `:e` | File explorer |
| `:t` | Terminal tab |
| `:cmd <bash>` | Run shell command |
| `:config` | Edit `~/.gide.conf` |
