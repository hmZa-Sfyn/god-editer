# goed — a lightweight vim-like terminal editor

Built with Go + BubbleTea. Keyboard-driven, extensible, and minimal.

## Build

```bash
go mod tidy
go build
./goed .          # open current directory
./goed myfile.go  # open a specific file
```

## Requirements

- Go 1.21+
- A terminal that supports 256 colors (most modern terminals do)

## Keybindings

### Global (always active)

| Key         | Action                        |
|-------------|-------------------------------|
| `ctrl+b`    | Toggle sidebar                |
| `ctrl+t`    | Toggle terminal               |
| `ctrl+e`    | Focus sidebar                 |
| `ctrl+w`    | Focus editor                  |
| ctrl+\`     | Focus terminal                |
| `ctrl+n`    | New empty tab                 |
| `ctrl+q`    | Close current tab             |
| `alt+l`     | Next tab                      |
| `alt+h`     | Previous tab                  |
| `ctrl+s`    | Toggle split screen           |
| `alt+,`     | Shrink sidebar                |
| `alt+.`     | Grow sidebar                  |
| `alt+[`     | Shrink terminal               |
| `alt+]`     | Grow terminal                 |
| `ctrl+c`    | Quit                          |

### Editor — Normal Mode (vim-style)

| Key         | Action                        |
|-------------|-------------------------------|
| `h/j/k/l`  | Move left/down/up/right       |
| `w`         | Move word forward             |
| `b`         | Move word backward            |
| `0`         | Start of line                 |
| `$`         | End of line                   |
| `g`         | Go to first line              |
| `G`         | Go to last line               |
| `ctrl+u`    | Page up (half screen)         |
| `ctrl+d`    | Page down (half screen)       |
| `i`         | Insert before cursor          |
| `a`         | Insert after cursor           |
| `I`         | Insert at start of line       |
| `A`         | Insert at end of line         |
| `o`         | New line below, insert        |
| `O`         | New line above, insert        |
| `x`         | Delete character              |
| `d`         | Delete (yank) line            |
| `Y`         | Yank line                     |
| `p`         | Paste after                   |
| `P`         | Paste before                  |
| `u`         | Undo                          |
| `ctrl+r`    | Redo                          |
| `v`         | Visual mode                   |
| `/`         | Search forward                |
| `?`         | Search backward               |
| `n`         | Next search match             |
| `N`         | Previous search match         |
| `:`         | Command mode                  |

### Editor — Insert Mode

| Key         | Action                        |
|-------------|-------------------------------|
| `esc`       | Return to Normal mode         |
| `ctrl+s`    | Save file                     |
| Any text    | Type normally                 |
| `tab`       | Insert 4 spaces               |
| `enter`     | New line (with auto-indent)   |
| `backspace` | Delete character              |

### Editor — Visual Mode

| Key     | Action              |
|---------|---------------------|
| `h/j/k/l` | Extend selection  |
| `y`     | Yank selection      |
| `d`     | Delete selection    |
| `esc`   | Cancel              |

### Editor — Command Mode

| Command   | Action                        |
|-----------|-------------------------------|
| `:w`      | Save file                     |
| `:q`      | Quit                          |
| `:wq`/`:x`| Save and quit                 |
| `:q!`     | Quit without saving           |
| `:w path` | Save as path                  |
| `:e path` | Open file                     |
| `/term`   | Search forward for "term"     |
| `?term`   | Search backward for "term"    |

### Sidebar

| Key     | Action                       |
|---------|------------------------------|
| `j/k`   | Navigate up/down             |
| `enter` | Open file / toggle folder    |
| `l`     | Open file / expand folder    |
| `h`     | Collapse folder              |
| `n`     | New file (prompts for name)  |
| `N`     | New directory                |
| `d`     | Delete file (no confirm!)    |
| `r`     | Refresh tree                 |

### Terminal

| Key        | Action                  |
|------------|-------------------------|
| `enter`    | Run command             |
| `backspace`| Delete character        |
| `ctrl+l`   | Clear terminal          |
| `ctrl+k/j` | Scroll up/down          |
| `cd path`  | Change directory        |
| `clear`    | Clear output            |

## Split Screen

Press `ctrl+s` to split the editor into two panes. Each pane can show a different tab.

- `alt+H` — focus left pane  
- `alt+L` — focus right pane  
- `alt+h/l` — cycle tabs in the focused pane  

Press `ctrl+s` again to close the split.

## Syntax Highlighting Extensions

Extensions are `.syntax.ext` files loaded from:
1. The current working directory (where you run goed)
2. `~/.config/goed/`

Built-in support: `go`, `py`, `js`, `ts`, `sh`, `md`, `json`, `rs`, `c`, `cpp`, `html`, `css`, `yaml`

### Extension File Format

```
## Comments start with ##

## Set color for following rules (hex color)
#color = #bb9af7

## Keyword list
keywords = ["def", "class", "return", "if", "else"]

## Named pattern rules
#color = #9ece6a
@string = "(?:[^"\\]|\\.)*"

#color = #565f89
@comment = #.*$

#color = #ff9e64
@number = \b\d+(\.\d+)?\b
```

### Named rule colors (auto-assigned if you use these names)

| Name       | Color         |
|------------|---------------|
| `string`   | green         |
| `comment`  | dark gray     |
| `number`   | orange        |
| `type`     | cyan          |
| `function` | blue          |
| `operator` | light blue    |
| `constant` | purple        |
| `variable` | yellow        |

Patterns in `@rule` lines are standard Go regular expressions.

## Config / Themes

No config file yet — keybindings are defined in `app.go` (`DefaultKeyMap()`) and colors are inline in each component. Easy to change!

## Project Structure

```
main.go        — entry point
app.go         — root model, layout, global keys, status bar
editor.go      — vim-like editor (modes, undo, search, highlight)
tabs.go        — tab manager + split screen
sidebar.go     — directory explorer
terminal.go    — integrated bash terminal
extensions.go  — syntax highlight engine + built-in definitions
```

All files are `package main` — just drop them in one directory and run `go build`.
