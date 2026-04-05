package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type termOutputMsg string

type Terminal struct {
	history []string
	input   string
	width   int
	height  int
	scroll  int
	cwd     string
	running bool
}

func NewTerminal(cwd string) *Terminal {
	abs := cwd
	if a, err := os.Getwd(); err == nil {
		abs = a
	}
	t := &Terminal{
		cwd: abs,
	}
	t.addOutput("goed terminal — type commands and press Enter")
	t.addOutput("cwd: " + abs)
	t.addOutput("")
	return t
}

func (t *Terminal) SetSize(w, h int) {
	t.width = w
	t.height = h
}

func (t *Terminal) addOutput(s string) {
	for _, line := range strings.Split(s, "\n") {
		t.history = append(t.history, line)
	}
	// scroll to bottom
	if len(t.history) > t.visibleLines() {
		t.scroll = len(t.history) - t.visibleLines()
	}
}

func (t *Terminal) visibleLines() int {
	h := t.height - 3 // prompt + borders
	if h < 1 {
		return 1
	}
	return h
}

func (t *Terminal) Init() tea.Cmd {
	return nil
}

func (t *Terminal) Update(msg tea.Msg) (*Terminal, tea.Cmd) {
	switch msg := msg.(type) {
	case termOutputMsg:
		t.running = false
		t.addOutput(string(msg))
		return t, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if t.input == "" {
				return t, nil
			}
			cmd := strings.TrimSpace(t.input)
			t.addOutput("$ " + cmd)
			t.input = ""
			t.running = true

			// handle built-in cd
			if strings.HasPrefix(cmd, "cd ") {
				dir := strings.TrimSpace(cmd[3:])
				if dir == "~" {
					dir, _ = os.UserHomeDir()
				}
				if !strings.HasPrefix(dir, "/") {
					dir = t.cwd + "/" + dir
				}
				if err := os.Chdir(dir); err != nil {
					t.addOutput("cd: " + err.Error())
				} else {
					t.cwd, _ = os.Getwd()
					t.addOutput("→ " + t.cwd)
				}
				t.running = false
				return t, nil
			}
			if cmd == "clear" {
				t.history = nil
				t.scroll = 0
				t.running = false
				return t, nil
			}

			cwd := t.cwd
			return t, func() tea.Msg {
				out := runCommand(cmd, cwd)
				return termOutputMsg(out)
			}

		case "backspace", "ctrl+h":
			if len(t.input) > 0 {
				t.input = t.input[:len(t.input)-1]
			}

		case "ctrl+l":
			t.history = nil
			t.scroll = 0

		case "ctrl+k", "up":
			if t.scroll > 0 {
				t.scroll--
			}

		case "ctrl+j", "down":
			max := len(t.history) - t.visibleLines()
			if max < 0 {
				max = 0
			}
			if t.scroll < max {
				t.scroll++
			}

		default:
			if msg.Type == tea.KeyRunes {
				t.input += string(msg.Runes)
			}
		}
	}
	return t, nil
}

func (t *Terminal) View() string {
	var sb strings.Builder

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#9ece6a")).
		Bold(true)
	cwdStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#565f89"))
	sb.WriteString(titleStyle.Render(" TERMINAL "))
	sb.WriteString(cwdStyle.Render(" " + t.cwd))
	sb.WriteString("\n")

	visH := t.visibleLines()
	outputStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#a9b1d6"))
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#f7768e"))

	start := t.scroll
	end := start + visH
	if end > len(t.history) {
		end = len(t.history)
	}

	for i := start; i < end; i++ {
		line := t.history[i]
		// pad/truncate
		runes := []rune(line)
		maxW := t.width - 4
		if maxW < 0 {
			maxW = 0
		}
		if len(runes) > maxW {
			line = string(runes[:maxW]) + "…"
		}

		var style lipgloss.Style
		if strings.HasPrefix(line, "Error") || strings.HasPrefix(line, "error") {
			style = errStyle
		} else {
			style = outputStyle
		}
		sb.WriteString(style.Render(line))
		sb.WriteString("\n")
	}

	// fill remaining
	for i := end - start; i < visH; i++ {
		sb.WriteString("\n")
	}

	// prompt
	promptStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#9ece6a")).Bold(true)
	inputStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#c0caf5"))

	prompt := "❯ "
	if t.running {
		prompt = "⟳ "
	}
	cursor := "█"
	sb.WriteString(promptStyle.Render(prompt) + inputStyle.Render(t.input+cursor))

	return sb.String()
}

func runCommand(cmdStr, cwd string) string {
	cmd := exec.Command("bash", "-c", cmdStr)
	cmd.Dir = cwd

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	// pipe stdin from /dev/null
	cmd.Stdin = io.Reader(strings.NewReader(""))

	if err := cmd.Run(); err != nil {
		errOut := strings.TrimSpace(errBuf.String())
		stdOut := strings.TrimSpace(outBuf.String())
		parts := []string{}
		if stdOut != "" {
			parts = append(parts, stdOut)
		}
		if errOut != "" {
			parts = append(parts, "Error: "+errOut)
		}
		if len(parts) == 0 {
			parts = append(parts, "Error: "+err.Error())
		}
		return strings.Join(parts, "\n")
	}

	out := strings.TrimRight(outBuf.String(), "\n")
	if out == "" {
		out = "(done)"
	}
	return out
}
