package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	tb "github.com/nsf/termbox-go"
)

// ─── Panels ──────────────────────────────────────────────────────────────────

type PanelKind int

const (
	PanelEditor PanelKind = iota
	PanelTerminal
	PanelExplorer
)

// Tab = one open file/panel
type Tab struct {
	Buffer  *Buffer
	CurRow  int
	CurCol  int
	ScrollY int
	ScrollX int
	Kind    PanelKind
}

// App is the main application
type App struct {
	Tabs           []*Tab
	ActiveTab      int
	Width          int
	Height         int
	StatusMsg      string
	CmdMode        bool
	CmdBuf         string
	CmdHistory     []string
	CmdHistIdx     int
	CmdSuggestions []string
	CmdSugIdx      int
	Clipboard      string
	Selection      *Sel

	ExplorerDir string
	ExplEntries []ExplorerEntry
	ExplCursor  int
	ExplScrollY int

	Theme  *Theme
	Themes map[string]*Theme

	SyntaxCache map[string]*SyntaxDef
}

type Sel struct {
	StartRow, StartCol int
	EndRow, EndCol     int
}

// ─── App init ────────────────────────────────────────────────────────────────

func NewApp(path string) (*App, error) {
	buf, err := NewBuffer(path)
	if err != nil {
		return nil, err
	}
	tab := &Tab{Buffer: buf, Kind: PanelEditor}

	// Setup config dirs
	home, _ := os.UserHomeDir()
	cfgDir := filepath.Join(home, ".config", "gide")
	os.MkdirAll(cfgDir, 0755)
	WriteDefaultThemeFiles(filepath.Join(cfgDir, "themes"))
	WriteDefaultSyntaxFiles(filepath.Join(cfgDir, "syntax"))

	themes := LoadAllThemes()
	activeTheme := themes["dark"]
	if activeTheme == nil {
		for _, t := range themes {
			activeTheme = t
			break
		}
	}

	app := &App{
		Tabs:        []*Tab{tab},
		ExplorerDir: mustCwd(),
		Theme:       activeTheme,
		Themes:      themes,
		SyntaxCache: map[string]*SyntaxDef{},
	}

	// Load command history
	histFile := filepath.Join(cfgDir, "cmd_history.txt")
	if data, err := os.ReadFile(histFile); err == nil {
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		for _, line := range lines {
			if line != "" {
				app.CmdHistory = append(app.CmdHistory, line)
			}
		}
	}

	// Load and execute init file
	initFile := filepath.Join(home, ".gide-init")
	if data, err := os.ReadFile(initFile); err == nil {
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				app.execCmd(line)
			}
		}
	}

	return app, nil
}

func mustCwd() string {
	d, _ := os.Getwd()
	return d
}

// ─── Main loop ───────────────────────────────────────────────────────────────

func (a *App) Run() {
	if err := tb.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "termbox init:", err)
		os.Exit(1)
	}
	defer tb.Close()

	tb.SetInputMode(tb.InputEsc | tb.InputMouse)
	tb.SetOutputMode(tb.Output256)

	a.Width, a.Height = tb.Size()
	a.draw()

	for {
		ev := tb.PollEvent()
		switch ev.Type {
		case tb.EventKey:
			if !a.handleKey(ev) {
				return
			}
		case tb.EventResize:
			a.Width, a.Height = ev.Width, ev.Height
		case tb.EventError:
			a.setStatus("Error: " + ev.Err.Error())
		}
		a.draw()
	}
}

// ─── Key handling ────────────────────────────────────────────────────────────

func (a *App) handleKey(ev tb.Event) bool {
	if a.CmdMode {
		return a.handleCmdKey(ev)
	}

	tab := a.activeTab()

	switch {
	case ev.Key == tb.KeyCtrlBackslash || (ev.Ch == '!' && ev.Mod == tb.ModAlt):
		return a.confirmExit()
	case ev.Key == tb.KeyCtrlS:
		a.saveTab(tab)
	case ev.Ch == ':' && ev.Mod == 4:
		a.openCmd()
	case ev.Key == tb.KeyCtrlT:
		a.toggleTerminal()
	case ev.Key == tb.KeyCtrlE:
		a.OpenExplorerTab()
	case ev.Key == tb.KeyCtrlO:
		a.OpenExplorerTab()
	case ev.Ch >= '1' && ev.Ch <= '9' && ev.Mod == tb.ModAlt:
		idx := int(ev.Ch - '1')
		if idx < len(a.Tabs) {
			a.ActiveTab = idx
		}
	case ev.Ch == '0' && ev.Mod == tb.ModAlt:
		if len(a.Tabs) >= 10 {
			a.ActiveTab = 9
		}
	case ev.Key == tb.KeyCtrlN:
		a.ActiveTab = (a.ActiveTab + 1) % len(a.Tabs)
	case ev.Key == tb.KeyCtrlP:
		if a.ActiveTab > 0 {
			a.ActiveTab--
		} else {
			a.ActiveTab = len(a.Tabs) - 1
		}
	case ev.Key == tb.KeyCtrlW:
		a.closeTab()
	case ev.Key == tb.KeyCtrlZ:
		if tab != nil && tab.Kind == PanelEditor {
			r, c, ok := tab.Buffer.Undo()
			if ok {
				tab.CurRow, tab.CurCol = r, c
				a.clampScroll(tab)
			}
		}
	case ev.Key == tb.KeyCtrlY:
		if tab != nil && tab.Kind == PanelEditor {
			r, c, ok := tab.Buffer.Redo()
			if ok {
				tab.CurRow, tab.CurCol = r, c
				a.clampScroll(tab)
			}
		}
	case ev.Key == tb.KeyCtrlC:
		if tab != nil {
			a.copySelection(tab)
		}
	case ev.Key == tb.KeyCtrlX:
		if tab != nil {
			a.cutSelection(tab)
		}
	case ev.Key == tb.KeyCtrlV:
		if tab != nil {
			a.paste(tab)
		}
	case ev.Key == tb.KeyCtrlD:
		if tab != nil {
			a.deleteSelection(tab)
		}
		if tab == nil {
			break
		}
		if tab.Kind == PanelEditor {
			a.handleEditorKey(tab, ev)
		} else if tab.Kind == PanelExplorer {
			a.handleExplorerKey(tab, ev)
		}
	}
	return true
}

func (a *App) handleEditorKey(tab *Tab, ev tb.Event) {
	buf := tab.Buffer
	speed := 1
	if ev.Mod == tb.ModAlt {
		speed = 10
	}

	switch ev.Key {
	case tb.KeyArrowUp:
		if ev.Mod == 4 || ev.Mod == 1 {
			// Ctrl/Shift+Up: select up
			if a.Selection == nil {
				a.Selection = &Sel{StartRow: tab.CurRow, StartCol: tab.CurCol, EndRow: tab.CurRow, EndCol: tab.CurCol}
			}
			tab.CurRow -= 1
			a.Selection.EndRow = tab.CurRow
			a.Selection.EndCol = tab.CurCol
		} else if ev.Mod == tb.ModAlt {
			tab.CurRow = buf.MoveLineUp(tab.CurRow)
		} else {
			tab.CurRow -= speed
			a.Selection = nil // Clear selection on normal movement
		}

	case tb.KeyArrowDown:
		if ev.Mod == 4 || ev.Mod == 1 {
			// Ctrl/Shift+Down: select down
			if a.Selection == nil {
				a.Selection = &Sel{StartRow: tab.CurRow, StartCol: tab.CurCol, EndRow: tab.CurRow, EndCol: tab.CurCol}
			}
			tab.CurRow += 1
			a.Selection.EndRow = tab.CurRow
			a.Selection.EndCol = tab.CurCol
		} else if ev.Mod == tb.ModAlt {
			tab.CurRow = buf.MoveLineDown(tab.CurRow)
		} else {
			tab.CurRow += speed
			a.Selection = nil
		}

	case tb.KeyArrowLeft:
		if ev.Mod == 4 || ev.Mod == 1 {
			// Ctrl/Shift+Left: select left
			if a.Selection == nil {
				a.Selection = &Sel{StartRow: tab.CurRow, StartCol: tab.CurCol, EndRow: tab.CurRow, EndCol: tab.CurCol}
			}
			if tab.CurCol > 0 {
				tab.CurCol--
			} else if tab.CurRow > 0 {
				tab.CurRow--
				tab.CurCol = buf.LineLen(tab.CurRow)
			}
			a.Selection.EndRow = tab.CurRow
			a.Selection.EndCol = tab.CurCol
		} else if ev.Mod == tb.ModAlt {
			tab.CurCol = WordLeft(buf.Lines[tab.CurRow], tab.CurCol)
		} else {
			if tab.CurCol > 0 {
				tab.CurCol--
			} else if tab.CurRow > 0 {
				tab.CurRow--
				tab.CurCol = buf.LineLen(tab.CurRow)
			}
			a.Selection = nil
		}

	case tb.KeyArrowRight:
		if ev.Mod == 4 || ev.Mod == 1 {
			// Ctrl/Shift+Right: select right
			if a.Selection == nil {
				a.Selection = &Sel{StartRow: tab.CurRow, StartCol: tab.CurCol, EndRow: tab.CurRow, EndCol: tab.CurCol}
			}
			ll := buf.LineLen(tab.CurRow)
			if tab.CurCol < ll {
				tab.CurCol++
			} else if tab.CurRow < len(buf.Lines)-1 {
				tab.CurRow++
				tab.CurCol = 0
			}
			a.Selection.EndRow = tab.CurRow
			a.Selection.EndCol = tab.CurCol
		} else if ev.Mod == tb.ModAlt {
			tab.CurCol = WordRight(buf.Lines[tab.CurRow], tab.CurCol)
		} else {
			ll := buf.LineLen(tab.CurRow)
			if tab.CurCol < ll {
				tab.CurCol++
			} else if tab.CurRow < len(buf.Lines)-1 {
				tab.CurRow++
				tab.CurCol = 0
			}
			a.Selection = nil
		}

	case tb.KeyHome:
		tab.CurCol = 0
		a.Selection = nil

	case tb.KeyEnd:
		tab.CurCol = buf.LineLen(tab.CurRow)
		a.Selection = nil

	case tb.KeyPgup:
		tab.CurRow -= a.editorHeight() - 2
		a.Selection = nil

	case tb.KeyPgdn:
		tab.CurRow += a.editorHeight() - 2
		a.Selection = nil

	case tb.KeyEnter:
		r, c := buf.NewLine(tab.CurRow, tab.CurCol)
		tab.CurRow, tab.CurCol = r, c
		a.Selection = nil

	case tb.KeyBackspace, tb.KeyBackspace2:
		r, c := buf.DeleteChar(tab.CurRow, tab.CurCol)
		tab.CurRow, tab.CurCol = r, c
		a.Selection = nil

	case tb.KeyDelete:
		buf.DeleteForward(tab.CurRow, tab.CurCol)
		a.Selection = nil

	case tb.KeyTab:
		// Insert 4 spaces instead of a tab character
		for i := 0; i < 4; i++ {
			buf.InsertChar(tab.CurRow, tab.CurCol, ' ')
			tab.CurCol++
		}
		a.Selection = nil

	case tb.KeySpace:
		buf.InsertChar(tab.CurRow, tab.CurCol, ' ')
		tab.CurCol++
		a.Selection = nil

	default:
		if ev.Ch != 0 {
			buf.InsertChar(tab.CurRow, tab.CurCol, ev.Ch)
			tab.CurCol++
			a.Selection = nil
		}
	}

	// Clamp cursor position
	if tab.CurRow < 0 {
		tab.CurRow = 0
	}
	if tab.CurRow >= len(buf.Lines) {
		tab.CurRow = len(buf.Lines) - 1
	}
	ll := buf.LineLen(tab.CurRow)
	if tab.CurCol < 0 {
		tab.CurCol = 0
	}
	if tab.CurCol > ll {
		tab.CurCol = ll
	}

	a.clampScroll(tab)
}

// ─── Command palette ─────────────────────────────────────────────────────────

func (a *App) openCmd() {
	a.CmdMode = true
	a.CmdBuf = ""
	a.CmdHistIdx = len(a.CmdHistory)
	a.CmdSuggestions = nil
	a.CmdSugIdx = 0
}

func (a *App) handleCmdKey(ev tb.Event) bool {
	switch ev.Key {
	case tb.KeyEsc:
		a.CmdMode = false
		a.CmdBuf = ""
	case tb.KeyEnter:
		if len(a.CmdSuggestions) > 0 && a.CmdSugIdx < len(a.CmdSuggestions) {
			// Use selected suggestion
			a.CmdBuf = a.CmdSuggestions[a.CmdSugIdx]
		}
		a.execCmd(a.CmdBuf)
		if a.CmdBuf != "" {
			a.CmdHistory = append(a.CmdHistory, a.CmdBuf)
			a.saveCmdHistory()
		}
		a.CmdMode = false
		a.CmdBuf = ""
	case tb.KeyBackspace, tb.KeyBackspace2:
		if len(a.CmdBuf) > 0 {
			_, size := utf8.DecodeLastRuneInString(a.CmdBuf)
			a.CmdBuf = a.CmdBuf[:len(a.CmdBuf)-size]
			a.updateCmdSuggestions()
		}
	case tb.KeyArrowUp:
		if len(a.CmdSuggestions) > 0 {
			if a.CmdSugIdx > 0 {
				a.CmdSugIdx--
			}
		} else {
			if a.CmdHistIdx > 0 {
				a.CmdHistIdx--
				a.CmdBuf = a.CmdHistory[a.CmdHistIdx]
			}
		}
	case tb.KeyArrowDown:
		if len(a.CmdSuggestions) > 0 {
			if a.CmdSugIdx < len(a.CmdSuggestions)-1 {
				a.CmdSugIdx++
			}
		} else {
			if a.CmdHistIdx < len(a.CmdHistory)-1 {
				a.CmdHistIdx++
				a.CmdBuf = a.CmdHistory[a.CmdHistIdx]
			} else {
				a.CmdBuf = ""
			}
		}
	case tb.KeySpace:
		a.CmdBuf += " "
		a.updateCmdSuggestions()
	default:
		if ev.Ch != 0 {
			a.CmdBuf += string(ev.Ch)
			a.updateCmdSuggestions()
		}
	}
	return true
}

// execCmd parses and runs a :command
func (a *App) execCmd(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	parts := strings.Fields(raw)
	cmd := parts[0]
	args := parts[1:]

	switch cmd {
	case "w":
		a.saveTab(a.activeTab())
	case "q":
		a.closeTab()
	case "q!":
		a.forceCloseTab()
	case "exit":
		a.closeTab()
	case "wq", "x":
		a.saveTab(a.activeTab())
		a.closeTab()
	case "e":
		if len(args) > 0 && args[0] == "." {
			tab := a.activeTab()
			if tab != nil && tab.Kind == PanelEditor && tab.Buffer.FilePath != "" {
				dir := filepath.Dir(tab.Buffer.FilePath)
				a.ExplorerDir = dir
				a.ExplCursor = 0
				a.ExplScrollY = 0
				a.reloadExplorer()
			}
		}
		a.OpenExplorerTab()
	case "t":
		a.toggleTerminal()
	case "o":
		if len(args) > 0 {
			path := args[0]
			line := 0
			if len(args) > 1 {
				if l, err := strconv.Atoi(args[1]); err == nil {
					line = l - 1 // 1-based to 0-based
				}
			}
			a.openFile(path)
			if line > 0 {
				tab := a.activeTab()
				if tab != nil && tab.Kind == PanelEditor {
					if line >= len(tab.Buffer.Lines) {
						line = len(tab.Buffer.Lines) - 1
					}
					tab.CurRow = line
					tab.CurCol = 0
					a.clampScroll(tab)
				}
			}
		} else {
			a.OpenExplorerTab()
		}
	case "sp":
		if len(args) > 0 {
			a.splitFile(args[0])
		} else {
			a.OpenExplorerTab()
		}
	case "config":
		cfgPath := filepath.Join(os.Getenv("HOME"), ".gide.conf")
		a.openFile(cfgPath)
	case "init":
		initPath := filepath.Join(os.Getenv("HOME"), ".gide-init")
		a.openFile(initPath)
	case "cmd":
		if len(args) > 0 {
			a.runShellCmd(strings.Join(args, " "))
		}
	case "theme":
		if len(args) > 0 {
			a.switchTheme(args[0])
		} else {
			// List themes
			names := []string{}
			for n := range a.Themes {
				names = append(names, n)
			}
			a.setStatus("Themes: " + strings.Join(names, ", "))
		}
	case "goto":
		if len(args) > 0 {
			if line, err := strconv.Atoi(args[0]); err == nil {
				tab := a.activeTab()
				if tab != nil && tab.Kind == PanelEditor {
					line-- // 1-based to 0-based
					if line < 0 {
						line = 0
					}
					if line >= len(tab.Buffer.Lines) {
						line = len(tab.Buffer.Lines) - 1
					}
					tab.CurRow = line
					tab.CurCol = 0
					a.clampScroll(tab)
				}
			}
		}
	case "b":
		if len(args) > 0 {
			dir := args[0]
			if !filepath.IsAbs(dir) {
				dir = filepath.Join(a.ExplorerDir, dir)
			}
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				a.ExplorerDir = dir
				a.ExplCursor = 0
				a.ExplScrollY = 0
				a.reloadExplorer()
				a.OpenExplorerTab()
			} else {
				a.setStatus("Directory not found: " + dir)
			}
		} else {
			a.setStatus("Usage: b <directory>")
		}
		if strings.HasPrefix(raw, "!") {
			a.runShellCmd(raw[1:])
		} else {
			a.setStatus("Unknown command: " + cmd)
		}
	}
}

// handleTabCmd handles :tab <n|l|r|ll|rr|...>
func (a *App) handleTabCmd(args []string) {
	if len(args) == 0 {
		if len(a.Tabs) == 0 {
			a.setStatus("No tabs available")
			return
		}
		names := make([]string, 0, len(a.Tabs))
		for i, tab := range a.Tabs {
			names = append(names, fmt.Sprintf("%d:%s", i+1, tabName(tab, i)))
		}
		a.setStatus("Tabs: " + strings.Join(names, ", "))
		return
	}
	arg := strings.TrimSpace(args[0])

	// Try numeric
	if n, err := strconv.Atoi(arg); err == nil {
		idx := n - 1 // 1-based to 0-based
		if idx < 0 {
			idx = 0
		}
		if idx >= len(a.Tabs) {
			idx = len(a.Tabs) - 1
		}
		a.ActiveTab = idx
		a.setStatus(fmt.Sprintf("Switched to tab %d", idx+1))
		return
	}

	// Direction string: l/r/ll/rr/lll/rrr etc.
	for _, ch := range arg {
		switch ch {
		case 'l', 'L':
			if a.ActiveTab > 0 {
				a.ActiveTab--
			}
		case 'r', 'R':
			if a.ActiveTab < len(a.Tabs)-1 {
				a.ActiveTab++
			}
		}
	}
	a.setStatus(fmt.Sprintf("Tab: %d/%d", a.ActiveTab+1, len(a.Tabs)))
}

// switchTheme changes the active theme by name or index
func (a *App) switchTheme(nameOrID string) {
	// Try by name
	if t, ok := a.Themes[nameOrID]; ok {
		a.Theme = t
		a.setStatus("Theme: " + t.Name)
		return
	}
	// Try by number (1-based)
	if n, err := strconv.Atoi(nameOrID); err == nil {
		i := 0
		for _, t := range a.Themes {
			i++
			if i == n {
				a.Theme = t
				a.setStatus("Theme: " + t.Name)
				return
			}
		}
	}
	a.setStatus("Unknown theme: " + nameOrID + " — available: dark, monokai, nord, solarized, light")
}

// ─── Actions ─────────────────────────────────────────────────────────────────

func (a *App) saveTab(tab *Tab) {
	if tab == nil || tab.Kind != PanelEditor {
		return
	}
	if tab.Buffer.FilePath == "" {
		a.setStatus("No filename. Use :w <name>")
		return
	}
	if err := tab.Buffer.Save(); err != nil {
		a.setStatus("Save error: " + err.Error())
	} else {
		a.setStatus("Saved: " + tab.Buffer.FilePath)
	}
}

func (a *App) confirmExit() bool {
	for _, t := range a.Tabs {
		if t.Kind == PanelEditor && t.Buffer.Modified {
			a.setStatus("Unsaved changes! :wq to save+quit, :q! to force quit")
			return true
		}
	}
	return false
}

func (a *App) closeTab() {
	if len(a.Tabs) <= 1 {
		tb.Close()
		os.Exit(0)
	}
	a.Tabs = append(a.Tabs[:a.ActiveTab], a.Tabs[a.ActiveTab+1:]...)
	if a.ActiveTab >= len(a.Tabs) {
		a.ActiveTab = len(a.Tabs) - 1
	}
}

func (a *App) forceCloseTab() {
	if len(a.Tabs) <= 1 {
		tb.Close()
		os.Exit(0)
	}
	a.Tabs = append(a.Tabs[:a.ActiveTab], a.Tabs[a.ActiveTab+1:]...)
	if a.ActiveTab >= len(a.Tabs) {
		a.ActiveTab = len(a.Tabs) - 1
	}
}

func (a *App) openFile(path string) {
	// Check if file is already open
	for i, tab := range a.Tabs {
		if tab.Kind == PanelEditor && tab.Buffer.FilePath == path {
			a.ActiveTab = i
			a.setStatus("File already open")
			return
		}
	}
	buf, err := NewBuffer(path)
	if err != nil {
		a.setStatus("Open error: " + err.Error())
		return
	}
	a.Tabs = append(a.Tabs, &Tab{Buffer: buf, Kind: PanelEditor})
	a.ActiveTab = len(a.Tabs) - 1
}

func (a *App) splitFile(path string) {
	a.openFile(path)
}

func (a *App) toggleTerminal() {
	for i, t := range a.Tabs {
		if t.Kind == PanelTerminal {
			a.ActiveTab = i
			return
		}
	}
	buf, _ := NewBuffer("")
	buf.Lines = []string{
		"# Terminal Panel",
		"# Use :cmd <bash_command> to run commands",
		"# Use :!<cmd> as shorthand",
		"",
	}
	tab := &Tab{Buffer: buf, Kind: PanelTerminal}
	a.Tabs = append(a.Tabs, tab)
	a.ActiveTab = len(a.Tabs) - 1
}

func (a *App) runShellCmd(cmd string) {
	tb.Close()
	c := exec.Command("sh", "-c", cmd)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Run()
	fmt.Print("\n[Press Enter to return to gide]")
	var b [1]byte
	os.Stdin.Read(b[:])
	tb.Init()
	tb.SetInputMode(tb.InputEsc | tb.InputMouse)
	tb.SetOutputMode(tb.Output256)
}

func (a *App) copySelection(tab *Tab) {
	if a.Selection != nil {
		a.Clipboard = a.getSelectedText(tab)
	} else {
		if tab.CurRow < len(tab.Buffer.Lines) {
			a.Clipboard = tab.Buffer.Lines[tab.CurRow]
		}
	}
	a.setStatus("Copied")
}

func (a *App) cutSelection(tab *Tab) {
	a.copySelection(tab)
	if a.Selection != nil {
		a.deleteSelection(tab)
	} else {
		// Cut current line if no selection
		if len(tab.Buffer.Lines) > 1 {
			a.Clipboard = tab.Buffer.Lines[tab.CurRow] + "\n"
			tab.Buffer.Lines = append(tab.Buffer.Lines[:tab.CurRow], tab.Buffer.Lines[tab.CurRow+1:]...)
		} else {
			a.Clipboard = tab.Buffer.Lines[0]
			tab.Buffer.Lines[0] = ""
		}
		tab.Buffer.Modified = true
	}
	a.Selection = nil
}

func (a *App) deleteSelection(tab *Tab) {
	if a.Selection == nil {
		return
	}
	sel := a.Selection

	// Normalize selection (start should be before end)
	startRow, startCol, endRow, endCol := sel.StartRow, sel.StartCol, sel.EndRow, sel.EndCol
	if startRow > endRow || (startRow == endRow && startCol > endCol) {
		startRow, startCol, endRow, endCol = endRow, endCol, startRow, startCol
	}

	if startRow == endRow {
		// Single line selection
		line := []rune(tab.Buffer.Lines[startRow])
		if startCol < len(line) && endCol <= len(line) {
			newLine := string(line[:startCol]) + string(line[endCol:])
			tab.Buffer.Lines[startRow] = newLine
			tab.CurRow = startRow
			tab.CurCol = startCol
		}
	} else {
		// Multi-line selection
		// First line: from startCol to end
		firstLine := []rune(tab.Buffer.Lines[startRow])
		newFirstLine := string(firstLine[:startCol])
		tab.Buffer.Lines[startRow] = newFirstLine

		// Last line: from start to endCol
		lastLine := []rune(tab.Buffer.Lines[endRow])
		newLastLine := ""
		if endCol < len(lastLine) {
			newLastLine = string(lastLine[endCol:])
		}

		// Combine first and last lines
		if startRow < endRow {
			tab.Buffer.Lines[startRow] = newFirstLine + newLastLine
			// Remove lines in between
			tab.Buffer.Lines = append(tab.Buffer.Lines[:startRow+1], tab.Buffer.Lines[endRow+1:]...)
		}

		tab.CurRow = startRow
		tab.CurCol = startCol
	}

	tab.Buffer.Modified = true
	a.Selection = nil
}

func (a *App) paste(tab *Tab) {
	if a.Clipboard == "" {
		return
	}
	lines := strings.Split(a.Clipboard, "\n")
	for i, l := range lines {
		for _, ch := range l {
			tab.Buffer.InsertChar(tab.CurRow, tab.CurCol, ch)
			tab.CurCol++
		}
		if i < len(lines)-1 {
			r, c := tab.Buffer.NewLine(tab.CurRow, tab.CurCol)
			tab.CurRow, tab.CurCol = r, c
		}
	}
}

func (a *App) getSelectedText(tab *Tab) string {
	if a.Selection == nil {
		return ""
	}
	sel := a.Selection
	if sel.StartRow == sel.EndRow {
		line := []rune(tab.Buffer.Lines[sel.StartRow])
		end := sel.EndCol
		if end > len(line) {
			end = len(line)
		}
		return string(line[sel.StartCol:end])
	}
	var sb strings.Builder
	for r := sel.StartRow; r <= sel.EndRow; r++ {
		if r >= len(tab.Buffer.Lines) {
			break
		}
		line := tab.Buffer.Lines[r]
		if r == sel.StartRow {
			runes := []rune(line)
			sb.WriteString(string(runes[sel.StartCol:]))
		} else if r == sel.EndRow {
			runes := []rune(line)
			end := sel.EndCol
			if end > len(runes) {
				end = len(runes)
			}
			sb.WriteString(string(runes[:end]))
		} else {
			sb.WriteString(line)
		}
		if r < sel.EndRow {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

func (a *App) updateCmdSuggestions() {
	a.CmdSuggestions = nil
	a.CmdSugIdx = 0
	parts := strings.Fields(a.CmdBuf)
	if len(parts) == 0 {
		return
	}
	cmd := parts[0]
	switch cmd {
	case "theme":
		a.CmdSuggestions = make([]string, 0, len(a.Themes))
		for name := range a.Themes {
			a.CmdSuggestions = append(a.CmdSuggestions, "theme "+name)
		}
	case "tab":
		a.CmdSuggestions = make([]string, 0, len(a.Tabs))
		for i, tab := range a.Tabs {
			name := tabName(tab, i)
			a.CmdSuggestions = append(a.CmdSuggestions, fmt.Sprintf("tab %d", i+1))
		}
	case "o", "open":
		// Suggest files in current explorer dir
		if entries, err := LoadExplorerEntries(a.ExplorerDir); err == nil {
			a.CmdSuggestions = make([]string, 0)
			for _, e := range entries {
				if !e.IsDir && e.Name != "." && e.Name != ".." {
					a.CmdSuggestions = append(a.CmdSuggestions, "open "+e.Name)
				}
			}
		}
	}
}

func (a *App) saveCmdHistory() {
	home, _ := os.UserHomeDir()
	cfgDir := filepath.Join(home, ".config", "gide")
	histFile := filepath.Join(cfgDir, "cmd_history.txt")

	// Keep only last 1000 commands
	hist := a.CmdHistory
	if len(hist) > 1000 {
		hist = hist[len(hist)-1000:]
	}

	content := strings.Join(hist, "\n")
	os.WriteFile(histFile, []byte(content), 0644)
}

func (a *App) activeTab() *Tab {
	if a.ActiveTab < len(a.Tabs) {
		return a.Tabs[a.ActiveTab]
	}
	if len(a.Tabs) > 0 {
		return a.Tabs[0]
	}
	return nil
}

// ─── Scroll ───────────────────────────────────────────────────────────────────

func (a *App) clampScroll(tab *Tab) {
	h := a.editorHeight()
	if tab.CurRow < tab.ScrollY {
		tab.ScrollY = tab.CurRow
	}
	if tab.CurRow >= tab.ScrollY+h {
		tab.ScrollY = tab.CurRow - h + 1
	}
	lineNoW := len(strconv.Itoa(len(tab.Buffer.Lines))) + 1
	edW := a.Width - lineNoW
	if edW < 1 {
		edW = 1
	}
	if tab.CurCol < tab.ScrollX {
		tab.ScrollX = tab.CurCol
	}
	if tab.CurCol >= tab.ScrollX+edW {
		tab.ScrollX = tab.CurCol - edW + 1
	}
}

func (a *App) setStatus(msg string) {
	a.StatusMsg = msg
}
