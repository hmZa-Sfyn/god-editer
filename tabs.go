package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Tab represents one open file
type Tab struct {
	editor *Editor
}

// TabManager manages tabs and optional split view
type TabManager struct {
	tabs       []*Tab
	active     int
	width      int
	height     int
	ext        *ExtensionManager
	split      bool
	splitR     int
	splitL     int
	splitFocus int // 0=left, 1=right
}

func NewTabManager(ext *ExtensionManager) *TabManager {
	tm := &TabManager{ext: ext}
	tm.NewEmptyTab()
	return tm
}

func (tm *TabManager) NewEmptyTab() {
	e := NewEditor(tm.ext)
	e.SetSize(tm.editorWidth(), tm.editorHeight())
	tm.tabs = append(tm.tabs, &Tab{editor: e})
	tm.active = len(tm.tabs) - 1
	if tm.split {
		tm.splitL = tm.active
	}
}

func (tm *TabManager) OpenFile(path string) tea.Cmd {
	for i, t := range tm.tabs {
		if t.editor.filepath == path {
			tm.active = i
			if tm.split {
				tm.splitL = i
			}
			return nil
		}
	}
	e := NewEditor(tm.ext)
	e.SetSize(tm.editorWidth(), tm.editorHeight())
	e.LoadFile(path)
	tm.tabs = append(tm.tabs, &Tab{editor: e})
	tm.active = len(tm.tabs) - 1
	if tm.split {
		tm.splitL = tm.active
	}
	return nil
}

func (tm *TabManager) CloseCurrentTab() {
	if len(tm.tabs) <= 1 {
		return
	}
	tm.tabs = append(tm.tabs[:tm.active], tm.tabs[tm.active+1:]...)
	if tm.active >= len(tm.tabs) {
		tm.active = len(tm.tabs) - 1
	}
	tm.splitL = tm.active
	if tm.splitR >= len(tm.tabs) {
		tm.splitR = len(tm.tabs) - 1
	}
}

func (tm *TabManager) NextTab() {
	if tm.split {
		if tm.splitFocus == 0 {
			tm.splitL = (tm.splitL + 1) % len(tm.tabs)
			tm.active = tm.splitL
		} else {
			tm.splitR = (tm.splitR + 1) % len(tm.tabs)
			tm.active = tm.splitR
		}
	} else {
		tm.active = (tm.active + 1) % len(tm.tabs)
	}
}

func (tm *TabManager) PrevTab() {
	if tm.split {
		if tm.splitFocus == 0 {
			tm.splitL = (tm.splitL - 1 + len(tm.tabs)) % len(tm.tabs)
			tm.active = tm.splitL
		} else {
			tm.splitR = (tm.splitR - 1 + len(tm.tabs)) % len(tm.tabs)
			tm.active = tm.splitR
		}
	} else {
		tm.active = (tm.active - 1 + len(tm.tabs)) % len(tm.tabs)
	}
}

func (tm *TabManager) ToggleSplit() {
	tm.split = !tm.split
	if tm.split {
		tm.splitL = tm.active
		if len(tm.tabs) > 1 {
			tm.splitR = (tm.active + 1) % len(tm.tabs)
		} else {
			tm.NewEmptyTab()
			tm.splitR = tm.active
			tm.active = tm.splitL
		}
		tm.splitFocus = 0
	} else {
		tm.active = tm.splitL
	}
	tm.resizeEditors()
}

func (tm *TabManager) Current() *Tab {
	if len(tm.tabs) == 0 {
		return nil
	}
	return tm.tabs[tm.active]
}

func (tm *TabManager) SetSize(w, h int) {
	tm.width = w
	tm.height = h
	tm.resizeEditors()
}

func (tm *TabManager) resizeEditors() {
	for _, t := range tm.tabs {
		t.editor.SetSize(tm.editorWidth(), tm.editorHeight())
	}
}

func (tm *TabManager) editorWidth() int {
	if tm.split {
		return tm.width/2 - 2
	}
	return tm.width - 2
}

func (tm *TabManager) editorHeight() int {
	h := tm.height - 3
	if h < 1 {
		return 1
	}
	return h
}

func (tm *TabManager) Update(msg tea.Msg) (*TabManager, tea.Cmd) {
	if len(tm.tabs) == 0 {
		return tm, nil
	}

	if key, ok := msg.(tea.KeyMsg); ok {
		if tm.split {
			switch key.String() {
			case "alt+H":
				tm.splitFocus = 0
				tm.active = tm.splitL
				return tm, nil
			case "alt+L":
				tm.splitFocus = 1
				tm.active = tm.splitR
				return tm, nil
			}
		}
	}

	var cmd tea.Cmd
	tab := tm.tabs[tm.active]
	tab.editor, cmd = tab.editor.Update(msg)
	return tm, cmd
}

func (tm *TabManager) TabBarView() string {
	if tm.width == 0 {
		return ""
	}
	var parts []string
	for i, t := range tm.tabs {
		name := t.editor.filepath
		if name == "" {
			name = "[No Name]"
		}
		slashIdx := strings.LastIndex(name, "/")
		if slashIdx >= 0 {
			name = name[slashIdx+1:]
		}
		if t.editor.dirty {
			name += " ●"
		}

		isActive := i == tm.active || (tm.split && (i == tm.splitL || i == tm.splitR))
		var style lipgloss.Style
		if isActive {
			style = lipgloss.NewStyle().
				Background(lipgloss.Color("#7aa2f7")).
				Foreground(lipgloss.Color("#1a1b26")).
				Padding(0, 1).Bold(true)
		} else {
			style = lipgloss.NewStyle().
				Background(lipgloss.Color("#1a1b26")).
				Foreground(lipgloss.Color("#565f89")).
				Padding(0, 1)
		}
		parts = append(parts, style.Render(fmt.Sprintf(" %d:%s ", i+1, name)))
	}

	bar := lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	barStyle := lipgloss.NewStyle().Background(lipgloss.Color("#16161e")).Width(tm.width)
	return barStyle.Render(bar)
}

func (tm *TabManager) View() string {
	if len(tm.tabs) == 0 {
		return ""
	}

	if tm.split && len(tm.tabs) > 1 {
		half := tm.width / 2
		ew := half - 4
		if ew < 5 {
			ew = 5
		}

		leftTab := tm.tabs[tm.splitL]
		leftTab.editor.SetSize(ew, tm.editorHeight())
		leftView := leftTab.editor.View()

		rightTab := tm.tabs[tm.splitR]
		rw := tm.width - half - 4
		if rw < 5 {
			rw = 5
		}
		rightTab.editor.SetSize(rw, tm.editorHeight())
		rightView := rightTab.editor.View()

		dividerLines := make([]string, tm.editorHeight()+2)
		for i := range dividerLines {
			dividerLines[i] = "│"
		}
		divider := strings.Join(dividerLines, "\n")
		dividerStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#3b4261")).Render(divider)

		titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#bb9af7")).Bold(true)
		focusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#9ece6a"))

		lFocus := ""
		rFocus := ""
		if tm.splitFocus == 0 {
			lFocus = focusStyle.Render(" ◀")
		} else {
			rFocus = focusStyle.Render(" ◀")
		}

		header := lipgloss.JoinHorizontal(lipgloss.Top,
			titleStyle.Render(shortName(leftTab.editor))+lFocus,
			strings.Repeat(" ", tm.width-
				lipgloss.Width(titleStyle.Render(shortName(leftTab.editor)))-
				lipgloss.Width(titleStyle.Render(shortName(rightTab.editor)))-4),
			titleStyle.Render(shortName(rightTab.editor))+rFocus,
		)

		content := lipgloss.JoinHorizontal(lipgloss.Top, leftView, dividerStyled, rightView)
		return header + "\n" + content
	}

	tab := tm.tabs[tm.active]
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#bb9af7")).Bold(true)
	cursor := fmt.Sprintf("Ln %d Col %d / %d", tab.editor.cursor.Row+1, tab.editor.cursor.Col+1, len(tab.editor.lines))
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#565f89"))
	gap := tm.width - lipgloss.Width(titleStyle.Render(tab.editor.Title())) - lipgloss.Width(cursorStyle.Render(cursor)) - 4
	if gap < 0 {
		gap = 0
	}
	header := titleStyle.Render(tab.editor.Title()) + strings.Repeat(" ", gap) + cursorStyle.Render(cursor)
	return header + "\n" + tab.editor.View()
}

func shortName(e *Editor) string {
	name := e.filepath
	if name == "" {
		name = "[No Name]"
	}
	i := strings.LastIndex(name, "/")
	if i >= 0 {
		name = name[i+1:]
	}
	if e.dirty {
		name += " ●"
	}
	return name
}
