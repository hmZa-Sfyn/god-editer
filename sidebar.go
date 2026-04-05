package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type FileNode struct {
	name     string
	path     string
	isDir    bool
	expanded bool
	depth    int
	children []*FileNode
}

type Sidebar struct {
	root    *FileNode
	flat    []*FileNode
	cursor  int
	width   int
	height  int
	scroll  int
	rootDir string
	input   string // for new file/dir creation
	inputMode bool
	inputPrompt string
}

func NewSidebar(rootDir string) *Sidebar {
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		abs = rootDir
	}
	s := &Sidebar{
		rootDir: abs,
	}
	s.root = &FileNode{
		name:     filepath.Base(abs),
		path:     abs,
		isDir:    true,
		expanded: true,
		depth:    0,
	}
	s.loadChildren(s.root)
	s.rebuild()
	return s
}

func (s *Sidebar) SetSize(w, h int) {
	s.width = w
	s.height = h
}

func (s *Sidebar) loadChildren(node *FileNode) {
	entries, err := os.ReadDir(node.path)
	if err != nil {
		return
	}
	node.children = nil
	var dirs, files []*FileNode
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		child := &FileNode{
			name:  e.Name(),
			path:  filepath.Join(node.path, e.Name()),
			isDir: e.IsDir(),
			depth: node.depth + 1,
		}
		if e.IsDir() {
			dirs = append(dirs, child)
		} else {
			files = append(files, child)
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return dirs[i].name < dirs[j].name })
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	node.children = append(dirs, files...)
}

func (s *Sidebar) rebuild() {
	s.flat = nil
	s.flattenNode(s.root)
}

func (s *Sidebar) flattenNode(node *FileNode) {
	s.flat = append(s.flat, node)
	if node.isDir && node.expanded {
		for _, child := range node.children {
			s.flattenNode(child)
		}
	}
}

func (s *Sidebar) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if s.inputMode {
			return s.updateInput(msg)
		}
		switch msg.String() {
		case "j", "down":
			if s.cursor < len(s.flat)-1 {
				s.cursor++
			}
		case "k", "up":
			if s.cursor > 0 {
				s.cursor--
			}
		case "enter", "l":
			return s.activate()
		case "h":
			// collapse or go up
			if s.cursor < len(s.flat) {
				node := s.flat[s.cursor]
				if node.isDir && node.expanded {
					node.expanded = false
					s.rebuild()
				}
			}
		case "r":
			// refresh
			s.loadChildren(s.root)
			s.rebuild()
		case "n":
			// new file
			s.inputMode = true
			s.inputPrompt = "New file: "
			s.input = ""
		case "N":
			// new dir
			s.inputMode = true
			s.inputPrompt = "New dir: "
			s.input = ""
		case "d":
			// delete
			if s.cursor < len(s.flat) {
				node := s.flat[s.cursor]
				if !node.isDir {
					os.Remove(node.path)
					s.loadChildren(s.root)
					s.rebuild()
					if s.cursor >= len(s.flat) {
						s.cursor = len(s.flat) - 1
					}
				}
			}
		}
		// scroll
		if s.cursor < s.scroll {
			s.scroll = s.cursor
		}
		if s.cursor >= s.scroll+s.height-2 {
			s.scroll = s.cursor - s.height + 3
		}
	}
	return s, nil
}

func (s *Sidebar) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		s.inputMode = false
		s.input = ""
	case "enter":
		s.inputMode = false
		name := strings.TrimSpace(s.input)
		if name != "" {
			// get current dir
			var dir string
			if s.cursor < len(s.flat) {
				node := s.flat[s.cursor]
				if node.isDir {
					dir = node.path
				} else {
					dir = filepath.Dir(node.path)
				}
			} else {
				dir = s.rootDir
			}
			fullPath := filepath.Join(dir, name)
			if strings.HasSuffix(s.inputPrompt, "dir: ") {
				os.MkdirAll(fullPath, 0755)
			} else {
				f, err := os.Create(fullPath)
				if err == nil {
					f.Close()
				}
			}
			s.loadChildren(s.root)
			s.rebuild()
		}
		s.input = ""
	case "backspace":
		if len(s.input) > 0 {
			s.input = s.input[:len(s.input)-1]
		}
	default:
		if msg.Type == tea.KeyRunes {
			s.input += string(msg.Runes)
		}
	}
	return s, nil
}

func (s *Sidebar) activate() (tea.Model, tea.Cmd) {
	if s.cursor >= len(s.flat) {
		return s, nil
	}
	node := s.flat[s.cursor]
	if node.isDir {
		node.expanded = !node.expanded
		if node.expanded && len(node.children) == 0 {
			s.loadChildren(node)
		}
		s.rebuild()
		return s, nil
	}
	return s, func() tea.Msg {
		return OpenFileMsg(node.path)
	}
}

func (s *Sidebar) View() string {
	var sb strings.Builder

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7aa2f7")).
		Bold(true).
		Width(s.width - 2)
	sb.WriteString(titleStyle.Render("  EXPLORER"))
	sb.WriteString("\n")

	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#3b4261")).Width(s.width - 2)
	sb.WriteString(helpStyle.Render(" n:new d:del r:refresh"))
	sb.WriteString("\n")

	viewH := s.height - 4
	if s.inputMode {
		viewH -= 2
	}

	for i := s.scroll; i < len(s.flat) && i < s.scroll+viewH; i++ {
		node := s.flat[i]
		isCursor := i == s.cursor

		indent := strings.Repeat("  ", node.depth)
		icon := "  "
		if node.isDir {
			if node.expanded {
				icon = "▾ "
			} else {
				icon = "▸ "
			}
		} else {
			icon = fileIcon(node.name) + " "
		}

		label := indent + icon + node.name
		if len([]rune(label)) > s.width-4 {
			label = string([]rune(label)[:s.width-4]) + "…"
		}

		var style lipgloss.Style
		if isCursor {
			style = lipgloss.NewStyle().
				Background(lipgloss.Color("#33467c")).
				Foreground(lipgloss.Color("#c0caf5")).
				Width(s.width - 2)
		} else if node.isDir {
			style = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7aa2f7")).
				Width(s.width - 2)
		} else {
			style = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#a9b1d6")).
				Width(s.width - 2)
		}

		sb.WriteString(style.Render(label))
		sb.WriteString("\n")
	}

	if s.inputMode {
		sb.WriteString("\n")
		inputStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#e0af68"))
		sb.WriteString(inputStyle.Render(s.inputPrompt + s.input + "█"))
	}

	return sb.String()
}

func fileIcon(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".go":
		return "🐹"
	case ".py":
		return "🐍"
	case ".js", ".ts", ".jsx", ".tsx":
		return "⚡"
	case ".md":
		return "📝"
	case ".json":
		return "{ }"
	case ".yaml", ".yml":
		return "⚙ "
	case ".sh":
		return "$ "
	case ".rs":
		return "🦀"
	case ".c", ".cpp", ".h":
		return "⚙ "
	case ".html", ".css":
		return "🌐"
	case ".txt":
		return "📄"
	case ".ext":
		return "🔌"
	default:
		return "  "
	}
}
