package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Pane focus
type FocusArea int

const (
	FocusSidebar FocusArea = iota
	FocusEditor
	FocusTerminal
)

// Layout visibility
type LayoutState struct {
	SidebarVisible  bool
	TerminalVisible bool
	SidebarWidth    int
	TerminalHeight  int
}

// App is the root model
type App struct {
	width  int
	height int

	layout  LayoutState
	focus   FocusArea
	sidebar *Sidebar
	tabs    *TabManager
	term    *Terminal

	extManager *ExtensionManager
	keymap     AppKeyMap
	statusMsg  string
}

type AppKeyMap struct {
	ToggleSidebar  key.Binding
	ToggleTerminal key.Binding
	FocusSidebar   key.Binding
	FocusEditor    key.Binding
	FocusTerminal  key.Binding
	NewTab         key.Binding
	CloseTab       key.Binding
	NextTab        key.Binding
	PrevTab        key.Binding
	SplitH         key.Binding
	Quit           key.Binding
	ResizeSidebarL key.Binding
	ResizeSidebarR key.Binding
	ResizeTermU    key.Binding
	ResizeTermD    key.Binding
}

func DefaultKeyMap() AppKeyMap {
	return AppKeyMap{
		ToggleSidebar:  key.NewBinding(key.WithKeys("ctrl+b"), key.WithHelp("ctrl+b", "toggle sidebar")),
		ToggleTerminal: key.NewBinding(key.WithKeys("ctrl+t"), key.WithHelp("ctrl+t", "toggle terminal")),
		FocusSidebar:   key.NewBinding(key.WithKeys("ctrl+e"), key.WithHelp("ctrl+e", "focus sidebar")),
		FocusEditor:    key.NewBinding(key.WithKeys("ctrl+w"), key.WithHelp("ctrl+w", "focus editor")),
		FocusTerminal:  key.NewBinding(key.WithKeys("ctrl+`"), key.WithHelp("ctrl+`", "focus terminal")),
		NewTab:         key.NewBinding(key.WithKeys("ctrl+n"), key.WithHelp("ctrl+n", "new tab")),
		CloseTab:       key.NewBinding(key.WithKeys("ctrl+q"), key.WithHelp("ctrl+q", "close tab")),
		NextTab:        key.NewBinding(key.WithKeys("alt+l", "alt+right"), key.WithHelp("alt+l", "next tab")),
		PrevTab:        key.NewBinding(key.WithKeys("alt+h", "alt+left"), key.WithHelp("alt+h", "prev tab")),
		SplitH:         key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "split editor")),
		Quit:           key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
		ResizeSidebarL: key.NewBinding(key.WithKeys("alt+,"), key.WithHelp("alt+,", "sidebar -")),
		ResizeSidebarR: key.NewBinding(key.WithKeys("alt+."), key.WithHelp("alt+.", "sidebar +")),
		ResizeTermU:    key.NewBinding(key.WithKeys("alt+["), key.WithHelp("alt+[", "term -")),
		ResizeTermD:    key.NewBinding(key.WithKeys("alt+]"), key.WithHelp("alt+]", "term +")),
	}
}

func NewApp(startPath string) *App {
	ext := NewExtensionManager()
	ext.LoadExtensions(".")

	km := DefaultKeyMap()
	layout := LayoutState{
		SidebarVisible:  true,
		TerminalVisible: true,
		SidebarWidth:    28,
		TerminalHeight:  10,
	}

	sidebar := NewSidebar(startPath)
	tabs := NewTabManager(ext)
	term := NewTerminal(startPath)

	return &App{
		layout:     layout,
		focus:      FocusEditor,
		sidebar:    sidebar,
		tabs:       tabs,
		term:       term,
		extManager: ext,
		keymap:     km,
	}
}

func (a *App) Init() tea.Cmd {
	return tea.Batch(
		a.term.Init(),
	)
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.relayout()
		return a, nil

	case OpenFileMsg:
		cmd := a.tabs.OpenFile(string(msg))
		a.focus = FocusEditor
		return a, cmd

	case StatusMsg:
		a.statusMsg = string(msg)
		return a, nil

	case tea.KeyMsg:
		// Global hotkeys first
		switch {
		case key.Matches(msg, a.keymap.Quit):
			return a, tea.Quit

		case key.Matches(msg, a.keymap.ToggleSidebar):
			a.layout.SidebarVisible = !a.layout.SidebarVisible
			a.relayout()
			return a, nil

		case key.Matches(msg, a.keymap.ToggleTerminal):
			a.layout.TerminalVisible = !a.layout.TerminalVisible
			a.relayout()
			return a, nil

		case key.Matches(msg, a.keymap.FocusSidebar):
			a.focus = FocusSidebar
			return a, nil

		case key.Matches(msg, a.keymap.FocusEditor):
			a.focus = FocusEditor
			return a, nil

		case key.Matches(msg, a.keymap.FocusTerminal):
			a.focus = FocusTerminal
			return a, nil

		case key.Matches(msg, a.keymap.NewTab):
			a.tabs.NewEmptyTab()
			a.focus = FocusEditor
			return a, nil

		case key.Matches(msg, a.keymap.CloseTab):
			a.tabs.CloseCurrentTab()
			return a, nil

		case key.Matches(msg, a.keymap.NextTab):
			a.tabs.NextTab()
			return a, nil

		case key.Matches(msg, a.keymap.PrevTab):
			a.tabs.PrevTab()
			return a, nil

		case key.Matches(msg, a.keymap.SplitH):
			a.tabs.ToggleSplit()
			return a, nil

		case key.Matches(msg, a.keymap.ResizeSidebarL):
			if a.layout.SidebarWidth > 10 {
				a.layout.SidebarWidth -= 2
				a.relayout()
			}
			return a, nil

		case key.Matches(msg, a.keymap.ResizeSidebarR):
			if a.layout.SidebarWidth < 60 {
				a.layout.SidebarWidth += 2
				a.relayout()
			}
			return a, nil

		case key.Matches(msg, a.keymap.ResizeTermU):
			if a.layout.TerminalHeight > 5 {
				a.layout.TerminalHeight -= 2
				a.relayout()
			}
			return a, nil

		case key.Matches(msg, a.keymap.ResizeTermD):
			if a.layout.TerminalHeight < 30 {
				a.layout.TerminalHeight += 2
				a.relayout()
			}
			return a, nil
		}

		// Route to focused pane
		switch a.focus {
		case FocusSidebar:
			var cmd tea.Cmd
			_, cmd = a.sidebar.Update(msg)
			cmds = append(cmds, cmd)
		case FocusEditor:
			var cmd tea.Cmd
			a.tabs, cmd = a.tabs.Update(msg)
			cmds = append(cmds, cmd)
		case FocusTerminal:
			var cmd tea.Cmd
			a.term, cmd = a.term.Update(msg)
			cmds = append(cmds, cmd)
		}

	default:
		// Pass to all
		var cmd tea.Cmd
		_, cmd = a.sidebar.Update(msg)
		cmds = append(cmds, cmd)

		a.tabs, cmd = a.tabs.Update(msg)
		cmds = append(cmds, cmd)

		a.term, cmd = a.term.Update(msg)
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

func (a *App) relayout() {
	editorW := a.width
	if a.layout.SidebarVisible {
		editorW -= a.layout.SidebarWidth
	}

	bodyH := a.height - 2 // status bar + tab bar
	editorH := bodyH
	if a.layout.TerminalVisible {
		editorH = bodyH - a.layout.TerminalHeight
	}

	if editorH < 3 {
		editorH = 3
	}
	if editorW < 10 {
		editorW = 10
	}

	a.sidebar.SetSize(a.layout.SidebarWidth, editorH)
	a.tabs.SetSize(editorW, editorH)
	a.term.SetSize(a.width, a.layout.TerminalHeight)
}

func (a *App) View() string {
	if a.width == 0 {
		return "Loading..."
	}

	// Tab bar
	tabBar := a.tabs.TabBarView()

	// Body row
	bodyParts := []string{}

	if a.layout.SidebarVisible {
		sidebarStyle := lipgloss.NewStyle()
		if a.focus == FocusSidebar {
			sidebarStyle = sidebarStyle.BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#7aa2f7"))
		} else {
			sidebarStyle = sidebarStyle.BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#3b4261"))
		}
		sb := sidebarStyle.Render(a.sidebar.View())
		bodyParts = append(bodyParts, sb)
	}

	editorView := a.tabs.View()
	editorFocused := a.focus == FocusEditor
	editorStyle := lipgloss.NewStyle()
	if editorFocused {
		editorStyle = editorStyle.BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#7aa2f7"))
	} else {
		editorStyle = editorStyle.BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#3b4261"))
	}
	bodyParts = append(bodyParts, editorStyle.Render(editorView))

	body := lipgloss.JoinHorizontal(lipgloss.Top, bodyParts...)

	// Terminal
	sections := []string{tabBar, body}
	if a.layout.TerminalVisible {
		termStyle := lipgloss.NewStyle()
		if a.focus == FocusTerminal {
			termStyle = termStyle.BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#9ece6a"))
		} else {
			termStyle = termStyle.BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#3b4261"))
		}
		sections = append(sections, termStyle.Render(a.term.View()))
	}

	// Status bar
	status := a.renderStatus()
	sections = append(sections, status)

	return strings.Join(sections, "\n")
}

func (a *App) renderStatus() string {
	style := lipgloss.NewStyle().
		Background(lipgloss.Color("#1a1b26")).
		Foreground(lipgloss.Color("#a9b1d6")).
		Width(a.width)

	mode := ""
	if a.tabs.Current() != nil {
		mode = " " + a.tabs.Current().editor.ModeString() + " "
	}
	modeStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#7aa2f7")).
		Foreground(lipgloss.Color("#1a1b26")).
		Bold(true).
		Padding(0, 1)

	focusStr := ""
	switch a.focus {
	case FocusSidebar:
		focusStr = " [SIDEBAR] "
	case FocusTerminal:
		focusStr = " [TERMINAL] "
	}

	help := " ctrl+b:sidebar ctrl+t:term ctrl+e/w/`:focus ctrl+n:new alt+h/l:tabs ctrl+s:split "

	msg := a.statusMsg
	if msg != "" {
		msg = " | " + msg
	}

	left := modeStyle.Render(mode) + focusStr + msg
	right := help

	gap := a.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}

	return style.Render(left + strings.Repeat(" ", gap) + right)
}

// Messages
type OpenFileMsg string
type StatusMsg string
