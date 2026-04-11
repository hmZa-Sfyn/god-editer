package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	tb "github.com/nsf/termbox-go"
)

func (a *App) tabBarHeight() int { return 1 }
func (a *App) editorHeight() int { return a.Height - a.tabBarHeight() - 1 }

// ─── Main draw ────────────────────────────────────────────────────────────────

func (a *App) draw() {
	t := a.Theme
	tb.Clear(t.FgPrimary, t.BgPrimary)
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
		a.DrawExplorer(tab)
	}
	a.drawStatusBar()
	if a.CmdMode {
		a.drawCmdPalette()
	}
	tb.Flush()
}

// ─── Tab bar ─────────────────────────────────────────────────────────────────

func (a *App) drawTabs() {
	t := a.Theme
	x := 0
	for i, tab := range a.Tabs {
		name := tabName(tab, i)
		if tab.Kind == PanelEditor && tab.Buffer.Modified {
			name += "!"
		}
		label := " " + name + " "
		fg := t.FgPrimary
		bg := t.ColorTabIn
		if i == a.ActiveTab {
			fg = tb.ColorBlack
			bg = t.ColorTabAct
		}
		for _, ch := range label {
			if x < a.Width {
				tb.SetCell(x, 0, ch, fg, bg)
				x++
			}
		}
		if x < a.Width {
			tb.SetCell(x, 0, '|', t.FgLast, t.BgPrimary)
			x++
		}
	}
	for ; x < a.Width; x++ {
		tb.SetCell(x, 0, ' ', t.FgPrimary, t.ColorTabIn)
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

// ─── Editor ───────────────────────────────────────────────────────────────────

func (a *App) drawEditor(tab *Tab, x0, y0, w, h int) {
	t := a.Theme
	buf := tab.Buffer
	lineNoW := len(strconv.Itoa(len(buf.Lines)+1)) + 1

	// Load syntax for this file
	ext := FileExt(buf.FilePath)
	var syntaxDef *SyntaxDef
	if ext != "" {
		if def, ok := a.SyntaxCache[ext]; ok {
			syntaxDef = def
		} else {
			syntaxDef = LoadSyntaxForExt(ext)
			a.SyntaxCache[ext] = syntaxDef
		}
	}

	for screenY := 0; screenY < h; screenY++ {
		lineIdx := tab.ScrollY + screenY
		lineNoStr := fmt.Sprintf("%*d ", lineNoW-1, lineIdx+1)
		lineNoFg := t.ColorLineNo
		if lineIdx == tab.CurRow {
			lineNoFg = t.FgSecondary
		}
		drawStr(x0, y0+screenY, lineNoStr, lineNoFg, t.BgPrimary)
		xStart := x0 + lineNoW

		if lineIdx >= len(buf.Lines) {
			for xx := xStart; xx < x0+w; xx++ {
				tb.SetCell(xx, y0+screenY, ' ', t.FgPrimary, t.BgPrimary)
			}
			continue
		}

		line := buf.Lines[lineIdx]
		runes := []rune(line)
		bgLine := t.BgPrimary
		if lineIdx == tab.CurRow {
			bgLine = t.ColorCurLine
		}

		// Get syntax spans for this line
		var spans []SyntaxSpan
		if syntaxDef != nil {
			spans = SpansForLine(syntaxDef, line, t)
		}

		for i := tab.ScrollX; i < len(runes); i++ {
			ch := runes[i]
			screenX := xStart + (i - tab.ScrollX)
			if screenX >= x0+w {
				break
			}

			fg := ColorAtRune(spans, i, t.FgPrimary)
			bg := bgLine

			// Check if this character is selected
			isSelected := false
			if a.Selection != nil {
				sel := a.Selection
				// Normalize selection bounds
				startRow, startCol := sel.StartRow, sel.StartCol
				endRow, endCol := sel.EndRow, sel.EndCol
				if startRow > endRow || (startRow == endRow && startCol > endCol) {
					startRow, startCol, endRow, endCol = endRow, endCol, startRow, startCol
				}

				if lineIdx > startRow && lineIdx < endRow {
					// Entire line is selected
					isSelected = true
				} else if lineIdx == startRow && lineIdx == endRow {
					// Same line selection
					if i >= startCol && i < endCol {
						isSelected = true
					}
				} else if lineIdx == startRow {
					// Start line
					if i >= startCol {
						isSelected = true
					}
				} else if lineIdx == endRow {
					// End line
					if i < endCol {
						isSelected = true
					}
				}
			}

			if isSelected {
				fg = t.ColorSel
				if fg == t.BgPrimary || fg == bgLine {
					fg = t.FgPrimary
				}
				if bg == t.BgPrimary {
					bg = t.ColorSel
				} else {
					// Swap fg and bg for selection
					fg, bg = bg, fg
				}
			}

			// Cursor cell (overrides selection)
			if lineIdx == tab.CurRow && i == tab.CurCol {
				fg = t.BgPrimary
				bg = t.FgPrimary
			}

			// Render tabs as spaces (4 spaces, but show just one cell)
			disp := ch
			if ch == '\t' {
				disp = ' '
			}
			tb.SetCell(screenX, y0+screenY, disp, fg, bg)
		}

		// Cursor at end of line
		endX := xStart + (len(runes) - tab.ScrollX)
		if lineIdx == tab.CurRow && tab.CurCol == len(runes) && endX < x0+w {
			tb.SetCell(endX, y0+screenY, ' ', t.BgPrimary, t.FgPrimary)
			endX++
		}

		// Fill rest of line
		fillStart := xStart + maxI(len(runes)-tab.ScrollX, 0)
		if lineIdx == tab.CurRow && tab.CurCol == len(runes) {
			fillStart = endX
		}
		for xx := fillStart; xx < x0+w; xx++ {
			tb.SetCell(xx, y0+screenY, ' ', t.FgPrimary, bgLine)
		}
	}
}

// ─── Terminal ─────────────────────────────────────────────────────────────────

func (a *App) drawTerminal(tab *Tab) {
	t := a.Theme
	y0 := a.tabBarHeight()
	header := " TERMINAL — :cmd <command> runs bash | :!<cmd> shorthand "
	drawStr(0, y0, header, t.ColorCmd, t.BgSecondary)
	for x := len([]rune(header)); x < a.Width; x++ {
		tb.SetCell(x, y0, ' ', t.ColorCmd, t.BgSecondary)
	}
	for i, line := range tab.Buffer.Lines {
		if i+1 >= a.editorHeight() {
			break
		}
		drawStr(0, y0+1+i, line, t.FgPrimary, t.BgPrimary)
		for x := len([]rune(line)); x < a.Width; x++ {
			tb.SetCell(x, y0+1+i, ' ', t.FgPrimary, t.BgPrimary)
		}
	}
}

// ─── Status bar ───────────────────────────────────────────────────────────────

func (a *App) drawStatusBar() {
	t := a.Theme
	y := a.Height - 1
	tab := a.activeTab()
	left := ""
	right := ""
	if tab != nil && tab.Kind == PanelEditor {
		mod := ""
		if tab.Buffer.Modified {
			mod = " [+]"
		}
		ext := FileExt(tab.Buffer.FilePath)
		langTag := ""
		if ext != "" {
			langTag = " [" + ext + "]"
		}
		selInfo := ""
		if a.Selection != nil {
			selInfo = fmt.Sprintf(" SEL:%d-%d", a.Selection.StartRow+1, a.Selection.EndRow+1)
		}
		left = fmt.Sprintf(" %s%s%s%s  Ln %d/%d Col %d ", tab.Buffer.FilePath, mod, langTag, selInfo, tab.CurRow+1, len(tab.Buffer.Lines), tab.CurCol+1)
		right = fmt.Sprintf(" theme:%s │ : cmd │ ^S save │ ^E explorer │ ^T term │ ^F find │ ^H replace ", a.Theme.Name)
	} else if tab != nil && tab.Kind == PanelExplorer {
		left = fmt.Sprintf(" 📁 %s  (Enter=open, ↑↓=nav, ^Esc=up, Esc=close) ", a.ExplorerDir)
	} else {
		left = " gide "
	}
	if a.StatusMsg != "" {
		left = " " + a.StatusMsg
		a.StatusMsg = "" // auto-clear after one frame draw
	}

	// Build the full status line
	rightPad := a.Width - len([]rune(right))
	if rightPad < 0 {
		rightPad = 0
		right = ""
	}
	line := fmt.Sprintf("%-*s%s", rightPad, left, right)
	if len([]rune(line)) > a.Width {
		runes := []rune(line)
		line = string(runes[:a.Width])
	}
	drawStr(0, y, line, t.StatusFg, t.StatusBg)
	for x := len([]rune(line)); x < a.Width; x++ {
		tb.SetCell(x, y, ' ', t.StatusFg, t.StatusBg)
	}
}

// ─── Command palette ──────────────────────────────────────────────────────────

func (a *App) drawCmdPalette() {
	t := a.Theme
	y := a.Height - 3
	if y < 1 {
		y = 1
	}
	bg := t.BgSecondary
	w := a.Width

	// Clear area
	for dy := -1; dy <= 5; dy++ {
		for i := 0; i < w; i++ {
			tb.SetCell(i, y+dy, ' ', t.FgPrimary, bg)
		}
	}

	banner := " COMMAND PALETTE — Esc to close, Enter to run "
	drawStr(2, y-1, banner, t.ColorCmd, bg)

	prompt := ":" + a.CmdBuf + "█"
	drawStr(2, y, prompt, t.FgPrimary, bg)

	// Draw suggestions
	if len(a.CmdSuggestions) > 0 {
		startY := y + 1
		maxSug := 5
		for i, sug := range a.CmdSuggestions {
			if i >= maxSug {
				break
			}
			fg := t.FgPrimary
			if i == a.CmdSugIdx {
				fg = t.ColorKeyword
				// Highlight background
				for x := 0; x < w; x++ {
					tb.SetCell(x, startY+i, ' ', fg, t.ColorTabAct)
				}
			}
			sug = " " + sug
			if len(sug) > w-4 {
				sug = sug[:w-4]
			}
			drawStr(2, startY+i, sug, fg, bg)
		}
	} else {
		hints := a.cmdHints(a.CmdBuf)
		if hints != "" {
			drawStr(2, y+1, hints, t.FgLast, bg)
		}
	}
}

func (a *App) cmdHints(prefix string) string {
	if prefix == "tab" || strings.HasPrefix(prefix, "tab ") {
		hints := []string{":tab <number> — switch tab"}
		for i, tab := range a.Tabs {
			if i >= 5 {
				break
			}
			hints = append(hints, fmt.Sprintf(":tab %d — %s", i+1, tabName(tab, i)))
		}
		if len(a.Tabs) > 5 {
			hints = append(hints, fmt.Sprintf("... and %d more", len(a.Tabs)-5))
		}
		return strings.Join(hints, "  │  ")
	}

	all := []string{
		":w — save", ":q — quit", ":q! — force quit", ":wq — save+quit",
		":e — explorer", ":t — terminal", ":o <file> — open", ":sp <file> — split",
		":cmd <bash> — shell", ":!<cmd> — shell shorthand",
		":theme <name> — switch theme", ":tab <n|l|r> — switch tab",
		":config — edit config",
	}
	var matches []string
	for _, h := range all {
		if strings.HasPrefix(h, ":"+prefix) || prefix == "" {
			matches = append(matches, h)
			if len(matches) >= 5 {
				break
			}
		}
	}
	return strings.Join(matches, "  │  ")
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func drawStr(x, y int, s string, fg, bg tb.Attribute) {
	for _, ch := range s {
		tb.SetCell(x, y, ch, fg, bg)
		x++
	}
}

func maxI(a, b int) int {
	if a > b {
		return a
	}
	return b
}
