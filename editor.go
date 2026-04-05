package main

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type EditorMode int

const (
	ModeNormal EditorMode = iota
	ModeInsert
	ModeVisual
	ModeCommand
)

func (m EditorMode) String() string {
	switch m {
	case ModeNormal:
		return "NORMAL"
	case ModeInsert:
		return "INSERT"
	case ModeVisual:
		return "VISUAL"
	case ModeCommand:
		return "COMMAND"
	}
	return "NORMAL"
}

type Cursor struct {
	Row, Col int
}

type Editor struct {
	lines    []string
	cursor   Cursor
	mode     EditorMode
	filepath string
	dirty    bool

	// visual selection
	selStart Cursor
	selEnd   Cursor

	// command line
	cmdBuf string

	// scroll offset
	scrollRow int
	scrollCol int

	// dimensions (inner)
	width  int
	height int

	// yank buffer
	yankBuf string

	// search
	searchTerm string
	searchFwd  bool

	// undo/redo stack
	undoStack []EditorState
	redoStack []EditorState

	// syntax highlighting
	ext     *ExtensionManager
	langExt string

	// status message
	statusMsg string
}

type EditorState struct {
	lines  []string
	cursor Cursor
}

func NewEditor(ext *ExtensionManager) *Editor {
	return &Editor{
		lines:  []string{""},
		mode:   ModeNormal,
		width:  80,
		height: 24,
		ext:    ext,
	}
}

func (e *Editor) LoadFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		// New file
		e.lines = []string{""}
		e.filepath = path
		e.dirty = false
		e.langExt = detectLang(path)
		return nil
	}
	content := string(data)
	e.lines = strings.Split(content, "\n")
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	e.filepath = path
	e.dirty = false
	e.cursor = Cursor{}
	e.scrollRow = 0
	e.langExt = detectLang(path)
	return nil
}

func (e *Editor) SaveFile() error {
	if e.filepath == "" {
		return fmt.Errorf("no filename")
	}
	content := strings.Join(e.lines, "\n")
	err := os.WriteFile(e.filepath, []byte(content), 0644)
	if err != nil {
		return err
	}
	e.dirty = false
	return nil
}

func (e *Editor) SetSize(w, h int) {
	e.width = w
	e.height = h
}

func (e *Editor) ModeString() string {
	return e.mode.String()
}

func (e *Editor) Title() string {
	name := e.filepath
	if name == "" {
		name = "[No Name]"
	}
	if e.dirty {
		name += " *"
	}
	return name
}

// --- Key handling ---

type EditorKeyMap struct {
	// normal mode
	MoveUp    key.Binding
	MoveDown  key.Binding
	MoveLeft  key.Binding
	MoveRight key.Binding
	MoveWordF key.Binding
	MoveWordB key.Binding
	MoveSOL   key.Binding
	MoveEOL   key.Binding
	MoveSOF   key.Binding
	MoveEOF   key.Binding
	PageUp    key.Binding
	PageDown  key.Binding

	InsertMode    key.Binding
	InsertAfter   key.Binding
	InsertSOL     key.Binding
	InsertEOL     key.Binding
	InsertNewline key.Binding
	InsertAbove   key.Binding

	Delete      key.Binding
	DeleteLine  key.Binding
	Yank        key.Binding
	YankLine    key.Binding
	Paste       key.Binding
	PasteBefore key.Binding

	Undo key.Binding
	Redo key.Binding

	VisualMode key.Binding
	Search     key.Binding
	SearchBack key.Binding
	NextMatch  key.Binding
	PrevMatch  key.Binding

	Command key.Binding
}

func defaultEditorKeyMap() EditorKeyMap {
	return EditorKeyMap{
		MoveUp:        key.NewBinding(key.WithKeys("k", "up")),
		MoveDown:      key.NewBinding(key.WithKeys("j", "down")),
		MoveLeft:      key.NewBinding(key.WithKeys("h", "left")),
		MoveRight:     key.NewBinding(key.WithKeys("l", "right")),
		MoveWordF:     key.NewBinding(key.WithKeys("w")),
		MoveWordB:     key.NewBinding(key.WithKeys("b")),
		MoveSOL:       key.NewBinding(key.WithKeys("0")),
		MoveEOL:       key.NewBinding(key.WithKeys("$")),
		MoveSOF:       key.NewBinding(key.WithKeys("g")),
		MoveEOF:       key.NewBinding(key.WithKeys("G")),
		PageUp:        key.NewBinding(key.WithKeys("ctrl+u")),
		PageDown:      key.NewBinding(key.WithKeys("ctrl+d")),
		InsertMode:    key.NewBinding(key.WithKeys("i")),
		InsertAfter:   key.NewBinding(key.WithKeys("a")),
		InsertSOL:     key.NewBinding(key.WithKeys("I")),
		InsertEOL:     key.NewBinding(key.WithKeys("A")),
		InsertNewline: key.NewBinding(key.WithKeys("o")),
		InsertAbove:   key.NewBinding(key.WithKeys("O")),
		Delete:        key.NewBinding(key.WithKeys("x")),
		DeleteLine:    key.NewBinding(key.WithKeys("d")),
		Yank:          key.NewBinding(key.WithKeys("y")),
		YankLine:      key.NewBinding(key.WithKeys("Y")),
		Paste:         key.NewBinding(key.WithKeys("p")),
		PasteBefore:   key.NewBinding(key.WithKeys("P")),
		Undo:          key.NewBinding(key.WithKeys("u")),
		Redo:          key.NewBinding(key.WithKeys("ctrl+r")),
		VisualMode:    key.NewBinding(key.WithKeys("v")),
		Search:        key.NewBinding(key.WithKeys("/")),
		SearchBack:    key.NewBinding(key.WithKeys("?")),
		NextMatch:     key.NewBinding(key.WithKeys("n")),
		PrevMatch:     key.NewBinding(key.WithKeys("N")),
		Command:       key.NewBinding(key.WithKeys(":")),
	}
}

var editorKM = defaultEditorKeyMap()

func (e *Editor) Update(msg tea.Msg) (*Editor, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return e.handleKey(msg)
	}
	return e, nil
}

func (e *Editor) handleKey(msg tea.KeyMsg) (*Editor, tea.Cmd) {
	switch e.mode {
	case ModeNormal:
		return e.handleNormal(msg)
	case ModeInsert:
		return e.handleInsert(msg)
	case ModeVisual:
		return e.handleVisual(msg)
	case ModeCommand:
		return e.handleCommand(msg)
	}
	return e, nil
}

func (e *Editor) handleNormal(msg tea.KeyMsg) (*Editor, tea.Cmd) {
	km := editorKM
	switch {
	case key.Matches(msg, km.MoveUp):
		e.moveCursor(-1, 0)
	case key.Matches(msg, km.MoveDown):
		e.moveCursor(1, 0)
	case key.Matches(msg, km.MoveLeft):
		e.moveCursor(0, -1)
	case key.Matches(msg, km.MoveRight):
		e.moveCursor(0, 1)
	case key.Matches(msg, km.MoveWordF):
		e.moveWordForward()
	case key.Matches(msg, km.MoveWordB):
		e.moveWordBackward()
	case key.Matches(msg, km.MoveSOL):
		e.cursor.Col = 0
	case key.Matches(msg, km.MoveEOL):
		line := e.currentLine()
		if len(line) > 0 {
			e.cursor.Col = len(line) - 1
		}
	case key.Matches(msg, km.MoveSOF):
		e.cursor.Row = 0
		e.cursor.Col = 0
	case key.Matches(msg, km.MoveEOF):
		e.cursor.Row = len(e.lines) - 1
		e.clampCol()
	case key.Matches(msg, km.PageUp):
		e.cursor.Row -= e.height / 2
		if e.cursor.Row < 0 {
			e.cursor.Row = 0
		}
		e.clampCol()
		e.scroll()
	case key.Matches(msg, km.PageDown):
		e.cursor.Row += e.height / 2
		if e.cursor.Row >= len(e.lines) {
			e.cursor.Row = len(e.lines) - 1
		}
		e.clampCol()
		e.scroll()

	case key.Matches(msg, km.InsertMode):
		e.pushUndo()
		e.mode = ModeInsert
	case key.Matches(msg, km.InsertAfter):
		e.pushUndo()
		e.mode = ModeInsert
		e.moveCursor(0, 1)
	case key.Matches(msg, km.InsertSOL):
		e.pushUndo()
		e.mode = ModeInsert
		e.cursor.Col = 0
	case key.Matches(msg, km.InsertEOL):
		e.pushUndo()
		e.mode = ModeInsert
		line := e.currentLine()
		e.cursor.Col = len(line)
	case key.Matches(msg, km.InsertNewline):
		e.pushUndo()
		e.insertLineBelow()
		e.mode = ModeInsert
	case key.Matches(msg, km.InsertAbove):
		e.pushUndo()
		e.insertLineAbove()
		e.mode = ModeInsert

	case key.Matches(msg, km.Delete):
		e.pushUndo()
		e.deleteCharAt()
	case key.Matches(msg, km.DeleteLine):
		e.pushUndo()
		e.yankBuf = e.currentLine() + "\n"
		e.deleteLine()
	case key.Matches(msg, km.YankLine):
		e.yankBuf = e.currentLine() + "\n"
	case key.Matches(msg, km.Paste):
		e.pushUndo()
		e.paste(false)
	case key.Matches(msg, km.PasteBefore):
		e.pushUndo()
		e.paste(true)

	case key.Matches(msg, km.Undo):
		e.undo()
	case key.Matches(msg, km.Redo):
		e.redo()

	case key.Matches(msg, km.VisualMode):
		e.mode = ModeVisual
		e.selStart = e.cursor
		e.selEnd = e.cursor

	case key.Matches(msg, km.Search):
		e.mode = ModeCommand
		e.cmdBuf = "/"
	case key.Matches(msg, km.SearchBack):
		e.mode = ModeCommand
		e.cmdBuf = "?"
	case key.Matches(msg, km.NextMatch):
		e.searchNext(true)
	case key.Matches(msg, km.PrevMatch):
		e.searchNext(false)

	case key.Matches(msg, km.Command):
		e.mode = ModeCommand
		e.cmdBuf = ":"
	}

	e.scroll()
	return e, nil
}

func (e *Editor) handleInsert(msg tea.KeyMsg) (*Editor, tea.Cmd) {
	switch msg.String() {
	case "esc":
		e.mode = ModeNormal
		if e.cursor.Col > 0 {
			e.cursor.Col--
		}
	case "backspace", "ctrl+h":
		e.backspace()
	case "enter":
		e.insertNewline()
	case "tab":
		e.insertStr("    ")
	case "ctrl+s":
		// save shortcut in insert
		if err := e.SaveFile(); err != nil {
			e.statusMsg = "Error: " + err.Error()
		} else {
			e.statusMsg = "Saved!"
		}
	default:
		if msg.Type == tea.KeyRunes {
			e.insertStr(string(msg.Runes))
		}
	}
	e.scroll()
	return e, nil
}

func (e *Editor) handleVisual(msg tea.KeyMsg) (*Editor, tea.Cmd) {
	km := editorKM
	switch {
	case msg.String() == "esc":
		e.mode = ModeNormal
	case key.Matches(msg, km.MoveUp):
		e.moveCursor(-1, 0)
		e.selEnd = e.cursor
	case key.Matches(msg, km.MoveDown):
		e.moveCursor(1, 0)
		e.selEnd = e.cursor
	case key.Matches(msg, km.MoveLeft):
		e.moveCursor(0, -1)
		e.selEnd = e.cursor
	case key.Matches(msg, km.MoveRight):
		e.moveCursor(0, 1)
		e.selEnd = e.cursor
	case msg.String() == "y":
		e.yankSelection()
		e.mode = ModeNormal
	case msg.String() == "d":
		e.pushUndo()
		e.deleteSelection()
		e.mode = ModeNormal
	}
	e.scroll()
	return e, nil
}

func (e *Editor) handleCommand(msg tea.KeyMsg) (*Editor, tea.Cmd) {
	switch msg.String() {
	case "esc":
		e.mode = ModeNormal
		e.cmdBuf = ""
	case "enter":
		cmd := e.execCommand(e.cmdBuf)
		e.cmdBuf = ""
		e.mode = ModeNormal
		return e, cmd
	case "backspace":
		if len(e.cmdBuf) > 1 {
			e.cmdBuf = e.cmdBuf[:len(e.cmdBuf)-1]
		} else {
			e.cmdBuf = ""
			e.mode = ModeNormal
		}
	default:
		if msg.Type == tea.KeyRunes {
			e.cmdBuf += string(msg.Runes)
		}
	}
	return e, nil
}

func (e *Editor) execCommand(cmd string) tea.Cmd {
	if strings.HasPrefix(cmd, "/") {
		e.searchTerm = cmd[1:]
		e.searchFwd = true
		e.searchNext(true)
		return nil
	}
	if strings.HasPrefix(cmd, "?") {
		e.searchTerm = cmd[1:]
		e.searchFwd = false
		e.searchNext(false)
		return nil
	}
	if strings.HasPrefix(cmd, ":") {
		c := strings.TrimSpace(cmd[1:])
		return e.execExCommand(c)
	}
	return nil
}

func (e *Editor) execExCommand(cmd string) tea.Cmd {
	switch {
	case cmd == "w":
		if err := e.SaveFile(); err != nil {
			e.statusMsg = "Error: " + err.Error()
		} else {
			e.statusMsg = "Saved " + e.filepath
		}
	case cmd == "q":
		return tea.Quit
	case cmd == "wq" || cmd == "x":
		e.SaveFile()
		return tea.Quit
	case cmd == "q!":
		return tea.Quit
	case strings.HasPrefix(cmd, "w "):
		e.filepath = strings.TrimSpace(cmd[2:])
		e.SaveFile()
		e.statusMsg = "Saved as " + e.filepath
	case strings.HasPrefix(cmd, "e "):
		path := strings.TrimSpace(cmd[2:])
		e.LoadFile(path)
	case strings.HasPrefix(cmd, "set "):
		// extensible settings, ignored for now
	default:
		e.statusMsg = "Unknown command: " + cmd
	}
	return nil
}

// --- Cursor movement ---

func (e *Editor) moveCursor(dr, dc int) {
	e.cursor.Row += dr
	if e.cursor.Row < 0 {
		e.cursor.Row = 0
	}
	if e.cursor.Row >= len(e.lines) {
		e.cursor.Row = len(e.lines) - 1
	}
	e.cursor.Col += dc
	e.clampCol()
}

func (e *Editor) clampCol() {
	line := e.currentLine()
	maxCol := len(line) - 1
	if e.mode == ModeInsert {
		maxCol = len(line)
	}
	if maxCol < 0 {
		maxCol = 0
	}
	if e.cursor.Col > maxCol {
		e.cursor.Col = maxCol
	}
	if e.cursor.Col < 0 {
		e.cursor.Col = 0
	}
}

func (e *Editor) moveWordForward() {
	line := e.currentLine()
	col := e.cursor.Col
	runes := []rune(line)
	n := len(runes)
	for col < n && !unicode.IsSpace(runes[col]) {
		col++
	}
	for col < n && unicode.IsSpace(runes[col]) {
		col++
	}
	if col >= n {
		if e.cursor.Row < len(e.lines)-1 {
			e.cursor.Row++
			e.cursor.Col = 0
			return
		}
	}
	e.cursor.Col = col
	e.clampCol()
}

func (e *Editor) moveWordBackward() {
	line := e.currentLine()
	col := e.cursor.Col
	runes := []rune(line)
	if col > 0 {
		col--
	}
	for col > 0 && unicode.IsSpace(runes[col]) {
		col--
	}
	for col > 0 && !unicode.IsSpace(runes[col-1]) {
		col--
	}
	e.cursor.Col = col
}

// --- Text operations ---

func (e *Editor) currentLine() string {
	if e.cursor.Row >= len(e.lines) {
		return ""
	}
	return e.lines[e.cursor.Row]
}

func (e *Editor) insertStr(s string) {
	line := e.currentLine()
	runes := []rune(line)
	col := e.cursor.Col
	if col > len(runes) {
		col = len(runes)
	}
	newRunes := make([]rune, 0, len(runes)+len([]rune(s)))
	newRunes = append(newRunes, runes[:col]...)
	newRunes = append(newRunes, []rune(s)...)
	newRunes = append(newRunes, runes[col:]...)
	e.lines[e.cursor.Row] = string(newRunes)
	e.cursor.Col += len([]rune(s))
	e.dirty = true
}

func (e *Editor) backspace() {
	if e.cursor.Col > 0 {
		line := e.currentLine()
		runes := []rune(line)
		col := e.cursor.Col
		newRunes := append(runes[:col-1], runes[col:]...)
		e.lines[e.cursor.Row] = string(newRunes)
		e.cursor.Col--
	} else if e.cursor.Row > 0 {
		// merge with previous line
		prev := e.lines[e.cursor.Row-1]
		curr := e.lines[e.cursor.Row]
		e.cursor.Col = len([]rune(prev))
		e.lines[e.cursor.Row-1] = prev + curr
		e.lines = append(e.lines[:e.cursor.Row], e.lines[e.cursor.Row+1:]...)
		e.cursor.Row--
	}
	e.dirty = true
}

func (e *Editor) insertNewline() {
	line := e.currentLine()
	runes := []rune(line)
	col := e.cursor.Col
	before := string(runes[:col])
	after := string(runes[col:])

	// auto-indent
	indent := ""
	for _, ch := range before {
		if ch == ' ' || ch == '\t' {
			indent += string(ch)
		} else {
			break
		}
	}

	e.lines[e.cursor.Row] = before
	newLines := make([]string, 0, len(e.lines)+1)
	newLines = append(newLines, e.lines[:e.cursor.Row+1]...)
	newLines = append(newLines, indent+after)
	newLines = append(newLines, e.lines[e.cursor.Row+1:]...)
	e.lines = newLines
	e.cursor.Row++
	e.cursor.Col = len(indent)
	e.dirty = true
}

func (e *Editor) insertLineBelow() {
	newLines := make([]string, 0, len(e.lines)+1)
	newLines = append(newLines, e.lines[:e.cursor.Row+1]...)
	// auto-indent from current line
	indent := leadingSpace(e.currentLine())
	newLines = append(newLines, indent)
	newLines = append(newLines, e.lines[e.cursor.Row+1:]...)
	e.lines = newLines
	e.cursor.Row++
	e.cursor.Col = len(indent)
	e.dirty = true
}

func (e *Editor) insertLineAbove() {
	indent := leadingSpace(e.currentLine())
	newLines := make([]string, 0, len(e.lines)+1)
	newLines = append(newLines, e.lines[:e.cursor.Row]...)
	newLines = append(newLines, indent)
	newLines = append(newLines, e.lines[e.cursor.Row:]...)
	e.lines = newLines
	e.cursor.Col = len(indent)
	e.dirty = true
}

func (e *Editor) deleteCharAt() {
	line := e.currentLine()
	runes := []rune(line)
	if len(runes) == 0 {
		return
	}
	col := e.cursor.Col
	if col >= len(runes) {
		col = len(runes) - 1
	}
	e.lines[e.cursor.Row] = string(append(runes[:col], runes[col+1:]...))
	e.clampCol()
	e.dirty = true
}

func (e *Editor) deleteLine() {
	if len(e.lines) == 1 {
		e.lines[0] = ""
		e.cursor.Col = 0
		return
	}
	e.lines = append(e.lines[:e.cursor.Row], e.lines[e.cursor.Row+1:]...)
	if e.cursor.Row >= len(e.lines) {
		e.cursor.Row = len(e.lines) - 1
	}
	e.clampCol()
	e.dirty = true
}

func (e *Editor) paste(before bool) {
	if e.yankBuf == "" {
		return
	}
	if strings.HasSuffix(e.yankBuf, "\n") {
		// line paste
		lineContent := strings.TrimSuffix(e.yankBuf, "\n")
		insertRow := e.cursor.Row
		if !before {
			insertRow++
		}
		newLines := make([]string, 0, len(e.lines)+1)
		newLines = append(newLines, e.lines[:insertRow]...)
		newLines = append(newLines, lineContent)
		newLines = append(newLines, e.lines[insertRow:]...)
		e.lines = newLines
		e.cursor.Row = insertRow
		e.cursor.Col = 0
	} else {
		if !before {
			e.cursor.Col++
		}
		e.insertStr(e.yankBuf)
	}
	e.dirty = true
}

func (e *Editor) yankSelection() {
	start, end := normalizeSelection(e.selStart, e.selEnd)
	if start.Row == end.Row {
		line := []rune(e.lines[start.Row])
		endCol := end.Col + 1
		if endCol > len(line) {
			endCol = len(line)
		}
		e.yankBuf = string(line[start.Col:endCol])
	} else {
		var buf strings.Builder
		buf.WriteString(e.lines[start.Row][start.Col:])
		buf.WriteString("\n")
		for r := start.Row + 1; r < end.Row; r++ {
			buf.WriteString(e.lines[r])
			buf.WriteString("\n")
		}
		line := []rune(e.lines[end.Row])
		endCol := end.Col + 1
		if endCol > len(line) {
			endCol = len(line)
		}
		buf.WriteString(string(line[:endCol]))
		e.yankBuf = buf.String()
	}
}

func (e *Editor) deleteSelection() {
	start, end := normalizeSelection(e.selStart, e.selEnd)
	e.yankSelection()
	if start.Row == end.Row {
		line := []rune(e.lines[start.Row])
		endCol := end.Col + 1
		if endCol > len(line) {
			endCol = len(line)
		}
		e.lines[start.Row] = string(append(line[:start.Col], line[endCol:]...))
	} else {
		startLine := []rune(e.lines[start.Row])[:start.Col]
		endLine := []rune(e.lines[end.Row])
		endCol := end.Col + 1
		if endCol > len(endLine) {
			endCol = len(endLine)
		}
		merged := string(startLine) + string(endLine[endCol:])
		newLines := make([]string, 0)
		newLines = append(newLines, e.lines[:start.Row]...)
		newLines = append(newLines, merged)
		newLines = append(newLines, e.lines[end.Row+1:]...)
		e.lines = newLines
	}
	e.cursor = start
	e.clampCol()
	e.dirty = true
}

// --- Search ---

func (e *Editor) searchNext(forward bool) {
	if e.searchTerm == "" {
		return
	}
	term := strings.ToLower(e.searchTerm)
	startRow := e.cursor.Row
	startCol := e.cursor.Col + 1

	for i := 0; i < len(e.lines); i++ {
		row := startRow
		if forward {
			row = (startRow + i) % len(e.lines)
		} else {
			row = (startRow - i + len(e.lines)) % len(e.lines)
		}
		line := strings.ToLower(e.lines[row])
		col := -1
		if forward {
			searchFrom := 0
			if i == 0 {
				searchFrom = startCol
			}
			if searchFrom < len(line) {
				idx := strings.Index(line[searchFrom:], term)
				if idx >= 0 {
					col = searchFrom + idx
				}
			}
		} else {
			searchTo := len(line)
			if i == 0 {
				searchTo = startCol - 1
				if searchTo < 0 {
					searchTo = 0
				}
			}
			idx := strings.LastIndex(line[:searchTo], term)
			if idx >= 0 {
				col = idx
			}
		}
		if col >= 0 {
			e.cursor.Row = row
			e.cursor.Col = col
			e.scroll()
			return
		}
	}
	e.statusMsg = "Pattern not found: " + e.searchTerm
}

// --- Undo/Redo ---

func (e *Editor) pushUndo() {
	linesCopy := make([]string, len(e.lines))
	copy(linesCopy, e.lines)
	e.undoStack = append(e.undoStack, EditorState{lines: linesCopy, cursor: e.cursor})
	e.redoStack = nil
}

func (e *Editor) undo() {
	if len(e.undoStack) == 0 {
		e.statusMsg = "Nothing to undo"
		return
	}
	// push current to redo
	linesCopy := make([]string, len(e.lines))
	copy(linesCopy, e.lines)
	e.redoStack = append(e.redoStack, EditorState{lines: linesCopy, cursor: e.cursor})

	state := e.undoStack[len(e.undoStack)-1]
	e.undoStack = e.undoStack[:len(e.undoStack)-1]
	e.lines = state.lines
	e.cursor = state.cursor
	e.dirty = true
}

func (e *Editor) redo() {
	if len(e.redoStack) == 0 {
		e.statusMsg = "Nothing to redo"
		return
	}
	linesCopy := make([]string, len(e.lines))
	copy(linesCopy, e.lines)
	e.undoStack = append(e.undoStack, EditorState{lines: linesCopy, cursor: e.cursor})

	state := e.redoStack[len(e.redoStack)-1]
	e.redoStack = e.redoStack[:len(e.redoStack)-1]
	e.lines = state.lines
	e.cursor = state.cursor
	e.dirty = true
}

// --- Scroll ---

func (e *Editor) scroll() {
	if e.cursor.Row < e.scrollRow {
		e.scrollRow = e.cursor.Row
	}
	if e.cursor.Row >= e.scrollRow+e.height {
		e.scrollRow = e.cursor.Row - e.height + 1
	}
	if e.cursor.Col < e.scrollCol {
		e.scrollCol = e.cursor.Col
	}
	if e.cursor.Col >= e.scrollCol+e.width {
		e.scrollCol = e.cursor.Col - e.width + 1
	}
}

// --- Rendering ---

func (e *Editor) View() string {
	var sb strings.Builder

	totalLines := len(e.lines)
	lineNumWidth := len(fmt.Sprintf("%d", totalLines))

	for screenRow := 0; screenRow < e.height; screenRow++ {
		fileRow := e.scrollRow + screenRow
		if screenRow > 0 {
			sb.WriteString("\n")
		}
		if fileRow >= totalLines {
			// tilde for empty lines
			lineNumStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#3b4261")).Width(lineNumWidth + 1)
			sb.WriteString(lineNumStyle.Render("~"))
			continue
		}

		// line number
		isCursorRow := fileRow == e.cursor.Row
		lineNumColor := "#565f89"
		if isCursorRow {
			lineNumColor = "#7aa2f7"
		}
		lineNumStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color(lineNumColor)).
			Width(lineNumWidth + 1)
		sb.WriteString(lineNumStyle.Render(fmt.Sprintf("%d", fileRow+1)))

		// line content with syntax highlight
		line := e.lines[fileRow]
		runes := []rune(line)

		startCol := e.scrollCol
		endCol := e.scrollCol + e.width - lineNumWidth - 1
		if endCol > len(runes) {
			endCol = len(runes)
		}
		if startCol > len(runes) {
			startCol = len(runes)
		}

		visibleRunes := runes[startCol:endCol]
		visibleLine := string(visibleRunes)

		// Apply syntax highlighting tokens
		var tokens []SyntaxToken
		if e.ext != nil && e.langExt != "" {
			tokens = e.ext.Highlight(e.langExt, visibleLine)
		}

		if len(tokens) == 0 {
			// no highlight, render char by char for cursor/selection
			e.renderLineRaw(&sb, visibleLine, fileRow, startCol, isCursorRow)
		} else {
			e.renderLineTokens(&sb, visibleLine, tokens, fileRow, startCol, isCursorRow)
		}
	}

	// command line at bottom
	if e.mode == ModeCommand {
		sb.WriteString("\n")
		cmdStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#e0af68"))
		sb.WriteString(cmdStyle.Render(e.cmdBuf + "█"))
	} else if e.statusMsg != "" {
		sb.WriteString("\n")
		msgStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#9ece6a"))
		sb.WriteString(msgStyle.Render(e.statusMsg))
	}

	return sb.String()
}

func (e *Editor) renderLineRaw(sb *strings.Builder, line string, row, startCol int, isCursorRow bool) {
	runes := []rune(line)
	for i, ch := range runes {
		absCol := startCol + i
		isCursor := isCursorRow && absCol == e.cursor.Col && e.mode != ModeCommand
		isSelected := e.mode == ModeVisual && e.inSelection(row, absCol)

		chStr := string(ch)
		if ch == '\t' {
			chStr = "    "
		}

		switch {
		case isCursor:
			sb.WriteString(lipgloss.NewStyle().
				Background(lipgloss.Color("#c0caf5")).
				Foreground(lipgloss.Color("#1a1b26")).
				Render(chStr))
		case isSelected:
			sb.WriteString(lipgloss.NewStyle().
				Background(lipgloss.Color("#33467c")).
				Render(chStr))
		default:
			sb.WriteString(lipgloss.NewStyle().
				Foreground(lipgloss.Color("#a9b1d6")).
				Render(chStr))
		}
	}
	// cursor at end of line
	if isCursorRow && e.cursor.Col >= startCol+len(runes) && e.mode != ModeCommand {
		sb.WriteString(lipgloss.NewStyle().
			Background(lipgloss.Color("#c0caf5")).
			Foreground(lipgloss.Color("#1a1b26")).
			Render(" "))
	}
}

func (e *Editor) renderLineTokens(sb *strings.Builder, line string, tokens []SyntaxToken, row, startCol int, isCursorRow bool) {
	runes := []rune(line)
	tokenMap := make(map[int]string) // col -> color
	for _, tok := range tokens {
		for i := tok.Start; i < tok.End && i < len(runes); i++ {
			tokenMap[i] = tok.Color
		}
	}
	for i, ch := range runes {
		absCol := startCol + i
		isCursor := isCursorRow && absCol == e.cursor.Col && e.mode != ModeCommand
		isSelected := e.mode == ModeVisual && e.inSelection(row, absCol)
		chStr := string(ch)
		if ch == '\t' {
			chStr = "    "
		}
		color, hasColor := tokenMap[i]
		switch {
		case isCursor:
			sb.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("#c0caf5")).Foreground(lipgloss.Color("#1a1b26")).Render(chStr))
		case isSelected:
			sb.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("#33467c")).Render(chStr))
		case hasColor:
			sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(chStr))
		default:
			sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#a9b1d6")).Render(chStr))
		}
	}
	if isCursorRow && e.cursor.Col >= startCol+len(runes) && e.mode != ModeCommand {
		sb.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("#c0caf5")).Foreground(lipgloss.Color("#1a1b26")).Render(" "))
	}
}

func (e *Editor) inSelection(row, col int) bool {
	start, end := normalizeSelection(e.selStart, e.selEnd)
	if row < start.Row || row > end.Row {
		return false
	}
	if row == start.Row && col < start.Col {
		return false
	}
	if row == end.Row && col > end.Col {
		return false
	}
	return true
}

// --- Helpers ---

func normalizeSelection(a, b Cursor) (Cursor, Cursor) {
	if a.Row < b.Row || (a.Row == b.Row && a.Col <= b.Col) {
		return a, b
	}
	return b, a
}

func leadingSpace(s string) string {
	res := ""
	for _, ch := range s {
		if ch == ' ' || ch == '\t' {
			res += string(ch)
		} else {
			break
		}
	}
	return res
}

func detectLang(path string) string {
	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-1]
}
