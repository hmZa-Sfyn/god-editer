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
	Tabs        []*Tab
	ActiveTab   int
	Width       int
	Height      int
	StatusMsg   string
	CmdMode     bool   // command palette open
	CmdBuf      string // current command input
	CmdHistory  []string
	CmdHistIdx  int
	Clipboard   string // multi-line clipboard
	Selection   *Sel
	ExplorerDir string
	ExplFiles   []string
	ExplCursor  int
	SplitMode   bool // two panels side by side
	SplitFocus  int  // 0=left, 1=right (when split)
	SplitTab    int  // index of right tab
}

type Sel struct {
	StartRow, StartCol int
	EndRow, EndCol     int
}

// ─── Colors ──────────────────────────────────────────────────────────────────

var (
	colorBg     = tb.ColorDefault
	colorFg     = tb.ColorWhite
	colorStatus = tb.ColorBlue
	colorTabAct = tb.ColorCyan
	colorTabIn  = tb.ColorDefault
	colorCurLn  = tb.Attribute(236) // dark gray
	colorKeywd  = tb.ColorYellow
	colorString = tb.ColorGreen
	colorCmd    = tb.ColorMagenta
	colorSel    = tb.ColorBlue
	colorErr    = tb.ColorRed
	colorLineNo = tb.ColorDarkGray
)

// ─── App init ────────────────────────────────────────────────────────────────

func NewApp(path string) (*App, error) {
	buf, err := NewBuffer(path)
	if err != nil {
		return nil, err
	}
	tab := &Tab{Buffer: buf, Kind: PanelEditor}
	app := &App{
		Tabs:        []*Tab{tab},
		ExplorerDir: mustCwd(),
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
	// Command palette mode
	if a.CmdMode {
		return a.handleCmdKey(ev)
	}

	tab := a.activeTab()

	// Global shortcuts (no modifier combos)
	switch {
	// Exit
	case ev.Key == tb.KeyCtrlBackslash || (ev.Ch == '!' && ev.Mod == tb.ModAlt):
		return a.confirmExit()

	// Save
	case ev.Key == tb.KeyCtrlS:
		a.saveTab(tab)

	// Command palette (: key)
	case ev.Ch == ':':
		a.openCmd()

	// Terminal toggle
	case ev.Key == tb.KeyCtrlT:
		a.toggleTerminal()

	// Explorer toggle
	case ev.Key == tb.KeyCtrlE:
		a.toggleExplorer()

	// Open file in split
	case ev.Key == tb.KeyCtrlO:
		a.openFileExplorer()

	// Tab switching ctrl+1..0
	case ev.Ch >= '1' && ev.Ch <= '9' && ev.Mod == tb.ModAlt:
		idx := int(ev.Ch - '1')
		if idx < len(a.Tabs) {
			a.ActiveTab = idx
		}
	case ev.Ch == '0' && ev.Mod == tb.ModAlt:
		if len(a.Tabs) >= 10 {
			a.ActiveTab = 9
		}

	// Next/prev tab
	case ev.Key == tb.KeyCtrlN:
		a.ActiveTab = (a.ActiveTab + 1) % len(a.Tabs)
	case ev.Key == tb.KeyCtrlP:
		if a.ActiveTab > 0 {
			a.ActiveTab--
		} else {
			a.ActiveTab = len(a.Tabs) - 1
		}

	// Close tab
	case ev.Key == tb.KeyCtrlW:
		a.closeTab()

	// Undo/Redo
	case ev.Key == tb.KeyCtrlZ:
		if tab.Kind == PanelEditor {
			r, c, ok := tab.Buffer.Undo()
			if ok {
				tab.CurRow, tab.CurCol = r, c
				a.clampScroll(tab)
			}
		}
	case ev.Key == tb.KeyCtrlY:
		if tab.Kind == PanelEditor {
			r, c, ok := tab.Buffer.Redo()
			if ok {
				tab.CurRow, tab.CurCol = r, c
				a.clampScroll(tab)
			}
		}

	// Copy/Paste
	case ev.Key == tb.KeyCtrlC:
		a.copySelection(tab)
	case ev.Key == tb.KeyCtrlX:
		a.cutSelection(tab)
	case ev.Key == tb.KeyCtrlV:
		a.paste(tab)

	// Movement
	default:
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
		if ev.Mod == tb.ModAlt {
			tab.CurRow = buf.MoveLineUp(tab.CurRow)
		} else {
			tab.CurRow -= speed
		}
	case tb.KeyArrowDown:
		if ev.Mod == tb.ModAlt {
			tab.CurRow = buf.MoveLineDown(tab.CurRow)
		} else {
			tab.CurRow += speed
		}
	case tb.KeyArrowLeft:
		if ev.Mod == tb.ModAlt { // ctrl+left = word left
			tab.CurCol = WordLeft(buf.Lines[tab.CurRow], tab.CurCol)
		} else {
			tab.CurCol -= speed
		}
	case tb.KeyArrowRight:
		if ev.Mod == tb.ModAlt {
			tab.CurCol = WordRight(buf.Lines[tab.CurRow], tab.CurCol)
		} else {
			tab.CurCol += speed
		}
	case tb.KeyHome:
		tab.CurCol = 0
	case tb.KeyEnd:
		tab.CurCol = buf.LineLen(tab.CurRow)
	case tb.KeyPgup:
		tab.CurRow -= a.editorHeight() - 2
	case tb.KeyPgdn:
		tab.CurRow += a.editorHeight() - 2
	case tb.KeyEnter:
		r, c := buf.NewLine(tab.CurRow, tab.CurCol)
		tab.CurRow, tab.CurCol = r, c
	case tb.KeyBackspace, tb.KeyBackspace2:
		r, c := buf.DeleteChar(tab.CurRow, tab.CurCol)
		tab.CurRow, tab.CurCol = r, c
	case tb.KeyDelete:
		buf.DeleteForward(tab.CurRow, tab.CurCol)
	case tb.KeyTab:
		buf.InsertChar(tab.CurRow, tab.CurCol, '\t')
		tab.CurCol++
	case tb.KeySpace:
		buf.InsertChar(tab.CurRow, tab.CurCol, ' ')
		tab.CurCol++
	default:
		if ev.Ch != 0 {
			buf.InsertChar(tab.CurRow, tab.CurCol, ev.Ch)
			tab.CurCol++
		}
	}

	// Clamp cursor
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
}

func (a *App) handleCmdKey(ev tb.Event) bool {
	switch ev.Key {
	case tb.KeyEsc:
		a.CmdMode = false
		a.CmdBuf = ""
	case tb.KeyEnter:
		a.execCmd(a.CmdBuf)
		if a.CmdBuf != "" {
			a.CmdHistory = append(a.CmdHistory, a.CmdBuf)
		}
		a.CmdMode = false
		a.CmdBuf = ""
	case tb.KeyBackspace, tb.KeyBackspace2:
		if len(a.CmdBuf) > 0 {
			_, size := utf8.DecodeLastRuneInString(a.CmdBuf)
			a.CmdBuf = a.CmdBuf[:len(a.CmdBuf)-size]
		}
	case tb.KeyArrowUp:
		if a.CmdHistIdx > 0 {
			a.CmdHistIdx--
			a.CmdBuf = a.CmdHistory[a.CmdHistIdx]
		}
	case tb.KeyArrowDown:
		if a.CmdHistIdx < len(a.CmdHistory)-1 {
			a.CmdHistIdx++
			a.CmdBuf = a.CmdHistory[a.CmdHistIdx]
		} else {
			a.CmdBuf = ""
		}
	default:
		if ev.Ch != 0 {
			a.CmdBuf += string(ev.Ch)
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
	case "w": // write/save
		a.saveTab(a.activeTab())
	case "q": // quit
		a.closeTab()
	case "exit": // exit
		a.closeTab()
	case "wq", "x": // save + quit
		a.saveTab(a.activeTab())
		a.closeTab()
	case "e": // open file explorer
		a.toggleExplorer()
	case "t": // terminal
		a.toggleTerminal()
	case "o": // open file
		if len(args) > 0 {
			a.openFile(args[0])
		} else {
			a.openFileExplorer()
		}
	case "sp": // split
		if len(args) > 0 {
			a.splitFile(args[0])
		} else {
			a.openFileExplorer()
		}
	case "config":
		cfgPath := filepath.Join(os.Getenv("HOME"), ".gide.conf")
		a.openFile(cfgPath)
	case "cmd": // run bash command
		if len(args) > 0 {
			a.runShellCmd(strings.Join(args, " "))
		}
	default:
		// try as bash command if starts with !
		if strings.HasPrefix(raw, "!") {
			a.runShellCmd(raw[1:])
		} else {
			a.setStatus("Unknown command: " + cmd)
		}
	}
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
			a.setStatus("Unsaved changes! :wq to save+quit or :q! to force quit")
			return true
		}
	}
	return false // exit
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

func (a *App) openFile(path string) {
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
	a.SplitMode = true
	a.SplitTab = a.ActiveTab
}

func (a *App) openFileExplorer() {
	// Switch to or open explorer tab
	for i, t := range a.Tabs {
		if t.Kind == PanelExplorer {
			a.ActiveTab = i
			return
		}
	}
	a.loadExplorer(a.ExplorerDir)
}

func (a *App) toggleTerminal() {
	for i, t := range a.Tabs {
		if t.Kind == PanelTerminal {
			a.ActiveTab = i
			return
		}
	}
	// Create terminal tab
	buf, _ := NewBuffer("")
	buf.Lines = []string{"# Terminal (interactive shell not supported in TUI)", "# Use :cmd <bash_command> to run commands", ""}
	tab := &Tab{Buffer: buf, Kind: PanelTerminal}
	a.Tabs = append(a.Tabs, tab)
	a.ActiveTab = len(a.Tabs) - 1
}

func (a *App) toggleExplorer() {
	for i, t := range a.Tabs {
		if t.Kind == PanelExplorer {
			a.ActiveTab = i
			return
		}
	}
	a.loadExplorer(a.ExplorerDir)
}

func (a *App) loadExplorer(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		a.setStatus("Explorer error: " + err.Error())
		return
	}
	a.ExplorerDir = dir
	a.ExplFiles = []string{".."}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		a.ExplFiles = append(a.ExplFiles, name)
	}
	buf, _ := NewBuffer("")
	buf.Lines = a.ExplFiles
	tab := &Tab{Buffer: buf, Kind: PanelExplorer}
	a.Tabs = append(a.Tabs, tab)
	a.ActiveTab = len(a.Tabs) - 1
}

func (a *App) handleExplorerKey(tab *Tab, ev tb.Event) {
	switch ev.Key {
	case tb.KeyArrowUp:
		if a.ExplCursor > 0 {
			a.ExplCursor--
		}
	case tb.KeyArrowDown:
		if a.ExplCursor < len(a.ExplFiles)-1 {
			a.ExplCursor++
		}
	case tb.KeyEnter:
		selected := a.ExplFiles[a.ExplCursor]
		if selected == ".." {
			a.ExplorerDir = filepath.Dir(a.ExplorerDir)
			a.ExplCursor = 0
			a.loadExplorer(a.ExplorerDir)
			// Remove the old explorer tab
			if a.ActiveTab < len(a.Tabs) && a.Tabs[a.ActiveTab].Kind != PanelExplorer {
				for i := 0; i < len(a.Tabs); i++ {
					if a.Tabs[i].Kind == PanelExplorer {
						a.Tabs = append(a.Tabs[:i], a.Tabs[i+1:]...)
						break
					}
				}
			}
		} else if strings.HasSuffix(selected, "/") {
			newDir := filepath.Join(a.ExplorerDir, strings.TrimSuffix(selected, "/"))
			a.ExplCursor = 0
			a.loadExplorer(newDir)
			// Remove the old explorer tab
			if a.ActiveTab < len(a.Tabs) && a.Tabs[a.ActiveTab].Kind != PanelExplorer {
				for i := 0; i < len(a.Tabs); i++ {
					if a.Tabs[i].Kind == PanelExplorer {
						a.Tabs = append(a.Tabs[:i], a.Tabs[i+1:]...)
						break
					}
				}
			}
		} else {
			path := filepath.Join(a.ExplorerDir, selected)
			a.openFile(path)
			a.ExplCursor = 0
		}
	}
	tab.CurRow = a.ExplCursor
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
		// Copy current line
		if tab.CurRow < len(tab.Buffer.Lines) {
			a.Clipboard = tab.Buffer.Lines[tab.CurRow]
		}
	}
	a.setStatus("Copied")
}

func (a *App) cutSelection(tab *Tab) {
	a.copySelection(tab)
	// Delete selection (simplified: delete current line)
	if len(tab.Buffer.Lines) > 1 {
		tab.Buffer.Lines = append(tab.Buffer.Lines[:tab.CurRow], tab.Buffer.Lines[tab.CurRow+1:]...)
	} else {
		tab.Buffer.Lines[0] = ""
	}
	tab.Buffer.Modified = true
	a.Selection = nil
}

func (a *App) paste(tab *Tab) {
	if a.Clipboard == "" {
		return
	}
	lines := strings.Split(a.Clipboard, "\n")
	// Insert at cursor
	for _, l := range lines {
		for _, ch := range l {
			tab.Buffer.InsertChar(tab.CurRow, tab.CurCol, ch)
			tab.CurCol++
		}
		if len(lines) > 1 {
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

func (a *App) setStatus(msg string) {
	a.StatusMsg = msg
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

// ─── Drawing ─────────────────────────────────────────────────────────────────

func (a *App) draw() {
	tb.Clear(colorFg, colorBg)
	a.Width, a.Height = tb.Size()

	a.drawTabs()
	tab := a.activeTab()
	if tab == nil {
		tb.Flush()
		return
	}
	switch tab.Kind {
	case PanelEditor:
		a.drawEditor(tab, 0, a.tabBarHeight(), a.Width, a.editorHeight())
	case PanelTerminal:
		a.drawTerminal(tab)
	case PanelExplorer:
		a.drawExplorer(tab)
	}
	a.drawStatusBar()
	if a.CmdMode {
		a.drawCmdPalette()
	}
	tb.Flush()
}

func (a *App) tabBarHeight() int { return 1 }
func (a *App) editorHeight() int { return a.Height - a.tabBarHeight() - 1 } // -1 for status

func (a *App) drawTabs() {
	x := 0
	for i, tab := range a.Tabs {
		name := tabName(tab, i)
		if tab.Kind == PanelEditor && tab.Buffer.Modified {
			name += "*"
		}
		label := " " + name + " "
		fg := colorFg
		bg := colorTabIn
		if i == a.ActiveTab {
			fg = tb.ColorBlack
			bg = colorTabAct
		}
		for _, ch := range label {
			if x < a.Width {
				tb.SetCell(x, 0, ch, fg, bg)
				x++
			}
		}
		// separator
		if x < a.Width {
			tb.SetCell(x, 0, '│', tb.ColorDarkGray, colorBg)
			x++
		}
	}
	// fill rest
	for ; x < a.Width; x++ {
		tb.SetCell(x, 0, ' ', colorFg, colorTabIn)
	}
}

func tabName(tab *Tab, i int) string {
	switch tab.Kind {
	case PanelTerminal:
		return "terminal"
	case PanelExplorer:
		return "explorer"
	default:
		if tab.Buffer.FilePath == "" {
			return fmt.Sprintf("new%d", i+1)
		}
		return filepath.Base(tab.Buffer.FilePath)
	}
}

func (a *App) drawEditor(tab *Tab, x0, y0, w, h int) {
	buf := tab.Buffer
	lineNoW := len(strconv.Itoa(len(buf.Lines))) + 1

	for screenY := 0; screenY < h; screenY++ {
		lineIdx := tab.ScrollY + screenY
		// line number
		lineNoStr := fmt.Sprintf("%*d ", lineNoW-1, lineIdx+1)
		lineNoFg := colorLineNo
		if lineIdx == tab.CurRow {
			lineNoFg = colorFg
		}
		drawString(x0, y0+screenY, lineNoStr, lineNoFg, colorBg)
		xStart := x0 + lineNoW

		if lineIdx >= len(buf.Lines) {
			// empty area
			for xx := xStart; xx < x0+w; xx++ {
				tb.SetCell(xx, y0+screenY, ' ', colorFg, colorBg)
			}
			continue
		}

		line := buf.Lines[lineIdx]
		runes := []rune(line)
		bgLine := colorBg
		if lineIdx == tab.CurRow {
			bgLine = colorCurLn
		}

		// Draw line content with basic syntax highlight
		col := 0
		for i, ch := range runes {
			if i < tab.ScrollX {
				col++
				continue
			}
			screenX := xStart + (i - tab.ScrollX)
			if screenX >= x0+w {
				break
			}
			fg := syntaxColor(runes, i, buf.FilePath)
			bg := bgLine
			// cursor
			if lineIdx == tab.CurRow && i == tab.CurCol {
				fg, bg = tb.ColorBlack, tb.ColorWhite
			}
			disp := ch
			if ch == '\t' {
				disp = '→'
			}
			tb.SetCell(screenX, y0+screenY, disp, fg, bg)
			col++
		}
		// cursor at end of line
		endX := xStart + (len(runes) - tab.ScrollX)
		if lineIdx == tab.CurRow && tab.CurCol == len(runes) && endX < x0+w {
			tb.SetCell(endX, y0+screenY, ' ', tb.ColorBlack, tb.ColorWhite)
			endX++
		}
		// fill rest
		for xx := max(xStart+len(runes)-tab.ScrollX, xStart); xx < x0+w; xx++ {
			tb.SetCell(xx, y0+screenY, ' ', colorFg, bgLine)
		}
	}
}

func (a *App) drawTerminal(tab *Tab) {
	y0 := a.tabBarHeight()
	drawString(0, y0, " TERMINAL — use :cmd <command> to run bash commands ", colorCmd, colorBg)
	for i, line := range tab.Buffer.Lines {
		if i+1 >= a.editorHeight() {
			break
		}
		drawString(0, y0+1+i, line, colorFg, colorBg)
	}
}

func (a *App) drawExplorer(tab *Tab) {
	y0 := a.tabBarHeight()
	header := fmt.Sprintf(" 📁 %s ", a.ExplorerDir)
	drawString(0, y0, header, colorKeywd, colorBg)
	for i, name := range a.ExplFiles {
		if i+1 >= a.editorHeight() {
			break
		}
		fg := colorFg
		bg := colorBg
		if i == a.ExplCursor {
			fg = tb.ColorBlack
			bg = colorTabAct
		}
		if strings.HasSuffix(name, "/") {
			fg = colorKeywd
		}
		line := fmt.Sprintf(" %-*s", a.Width-2, name)
		drawStringFull(0, y0+1+i, line, fg, bg)
	}
}

func (a *App) drawStatusBar() {
	y := a.Height - 1
	tab := a.activeTab()
	left := ""
	right := ""
	if tab != nil && tab.Kind == PanelEditor {
		mod := ""
		if tab.Buffer.Modified {
			mod = " [+]"
		}
		left = fmt.Sprintf(" %s%s  %d:%d ", tab.Buffer.FilePath, mod, tab.CurRow+1, tab.CurCol+1)
		right = fmt.Sprintf(" : cmd │ Ctrl+T term │ Ctrl+E explorer │ Ctrl+S save ")
	} else {
		left = " gide — " + a.StatusMsg
	}
	if a.StatusMsg != "" {
		left = " " + a.StatusMsg
	}

	drawStringFull(0, y, fmt.Sprintf("%-*s%s", a.Width-len(right), left, right), tb.ColorBlack, colorStatus)
}

func (a *App) drawCmdPalette() {
	y := a.Height - 3
	prompt := ":" + a.CmdBuf + "█"
	w := a.Width
	bg := tb.Attribute(235)
	// Draw background box
	for i := 0; i < w; i++ {
		tb.SetCell(i, y-1, ' ', colorFg, bg)
		tb.SetCell(i, y, ' ', colorFg, bg)
		tb.SetCell(i, y+1, ' ', colorFg, bg)
	}
	drawString(2, y-1, " COMMAND PALETTE — Esc to close, Enter to run ", colorCmd, bg)
	drawString(2, y, prompt, colorFg, bg)
	// autocomplete hints
	hints := a.cmdHints(a.CmdBuf)
	if hints != "" {
		drawString(2, y+1, hints, tb.ColorDarkGray, bg)
	}
}

func (a *App) cmdHints(prefix string) string {
	all := []string{":w — save", ":q — quit", ":wq — save+quit", ":e — explorer",
		":t — terminal", ":o <file> — open", ":sp <file> — split", ":cmd <bash> — shell",
		":config — edit config"}
	var matches []string
	for _, h := range all {
		if strings.HasPrefix(h, ":"+prefix) || prefix == "" {
			matches = append(matches, h)
			if len(matches) >= 4 {
				break
			}
		}
	}
	return strings.Join(matches, "  │  ")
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
	if tab.CurCol < tab.ScrollX {
		tab.ScrollX = tab.CurCol
	}
	if tab.CurCol >= tab.ScrollX+edW {
		tab.ScrollX = tab.CurCol - edW + 1
	}
}

// ─── Syntax Highlight (simple) ────────────────────────────────────────────────

var goKeywords = map[string]bool{
	"func": true, "package": true, "import": true, "var": true, "const": true,
	"type": true, "struct": true, "interface": true, "if": true, "else": true,
	"for": true, "range": true, "return": true, "switch": true, "case": true,
	"default": true, "defer": true, "go": true, "select": true, "chan": true,
	"map": true, "make": true, "new": true, "nil": true, "true": true, "false": true,
	"break": true, "continue": true, "fallthrough": true, "goto": true,
}

func syntaxColor(runes []rune, i int, path string) tb.Attribute {
	if !strings.HasSuffix(path, ".go") {
		return colorFg
	}
	// String detection: simple, just check if inside quotes
	// Check if in string
	inStr := false
	q := rune(0)
	for j := 0; j < i; j++ {
		ch := runes[j]
		if !inStr && (ch == '"' || ch == '\'') {
			inStr = true
			q = ch
		} else if inStr && ch == q && (j == 0 || runes[j-1] != '\\') {
			inStr = false
		}
	}
	if inStr {
		return colorString
	}

	// Comment
	if i+1 < len(runes) && runes[i] == '/' && runes[i+1] == '/' {
		return colorLineNo
	}
	// Check if part of a comment earlier
	for j := 0; j+1 < i; j++ {
		if runes[j] == '/' && runes[j+1] == '/' {
			return colorLineNo
		}
	}

	// Extract word at i
	start := i
	for start > 0 && isIdent(runes[start-1]) {
		start--
	}
	end := i
	for end < len(runes) && isIdent(runes[end]) {
		end++
	}
	word := string(runes[start:end])
	if goKeywords[word] {
		return colorKeywd
	}
	return colorFg
}

func isIdent(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || (ch >= '0' && ch <= '9')
}

// ─── Draw helpers ────────────────────────────────────────────────────────────

func drawString(x, y int, s string, fg, bg tb.Attribute) {
	for _, ch := range s {
		tb.SetCell(x, y, ch, fg, bg)
		x++
	}
}

func drawStringFull(x, y int, s string, fg, bg tb.Attribute) {
	drawString(x, y, s, fg, bg)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
