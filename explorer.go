package main

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	tb "github.com/nsf/termbox-go"
)

// ExplorerEntry holds metadata for one file/dir in the explorer
type ExplorerEntry struct {
	Name    string
	IsDir   bool
	Size    int64
	ModTime time.Time
	Mode    os.FileMode
	Owner   string
	Perm    string
	IsLink  bool
}

// LoadExplorerEntries reads a directory and returns enriched entries
func LoadExplorerEntries(dir string) ([]ExplorerEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	result := []ExplorerEntry{
		{Name: "..", IsDir: true, Perm: "drwxr-xr-x", Owner: ""},
		{Name: ".", IsDir: true, Perm: "drwxr-xr-x", Owner: ""},
	}

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}

		entry := ExplorerEntry{
			Name:    e.Name(),
			IsDir:   e.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime(),
			Mode:    info.Mode(),
			Perm:    info.Mode().String(),
			IsLink:  info.Mode()&os.ModeSymlink != 0,
		}

		// Try to get owner name
		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			uid := strconv.Itoa(int(stat.Uid))
			if u, err := user.LookupId(uid); err == nil {
				entry.Owner = u.Username
			} else {
				entry.Owner = uid
			}
		}

		result = append(result, entry)
	}
	return result, nil
}

// FormatSize returns human-readable file size
func FormatSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%dB", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.1fK", float64(size)/1024)
	} else if size < 1024*1024*1024 {
		return fmt.Sprintf("%.1fM", float64(size)/(1024*1024))
	}
	return fmt.Sprintf("%.1fG", float64(size)/(1024*1024*1024))
}

// DrawExplorer renders the enhanced file explorer panel
func (a *App) DrawExplorer(tab *Tab) {
	t := a.Theme
	y0 := a.tabBarHeight()
	w := a.Width

	// Header: current dir
	header := fmt.Sprintf(" 📁 %s ", a.ExplorerDir)
	drawStringColor(0, y0, header, t.ColorKeyword, t.BgPrimary)
	for x := len([]rune(header)); x < w; x++ {
		tb.SetCell(x, y0, ' ', t.ColorKeyword, t.BgPrimary)
	}

	// Column header
	colHeader := fmt.Sprintf(" %-10s %-8s %-6s %-12s %s", "PERM", "OWNER", "SIZE", "MODIFIED", "NAME")
	drawStringColor(0, y0+1, colHeader, t.FgLast, t.BgSecondary)
	for x := len([]rune(colHeader)); x < w; x++ {
		tb.SetCell(x, y0+1, ' ', t.FgLast, t.BgSecondary)
	}

	maxRows := a.editorHeight() - 2
	for i := a.ExplScrollY; i < len(a.ExplEntries) && i < a.ExplScrollY+maxRows; i++ {
		entry := a.ExplEntries[i]
		screenY := y0 + 2 + (i - a.ExplScrollY)

		fg := t.FgPrimary
		bg := t.BgPrimary
		nameFg := t.FgPrimary

		if i == a.ExplCursor {
			bg = t.ColorTabAct
			fg = tb.ColorBlack
			nameFg = tb.ColorBlack
		}

		// Color dirs vs files
		if entry.IsDir {
			nameFg = t.ColorKeyword
			if i == a.ExplCursor {
				nameFg = tb.ColorBlack
			}
		} else if entry.IsLink {
			nameFg = t.ColorType
		}

		// Permission string
		perm := entry.Perm
		if len(perm) > 10 {
			perm = perm[:10]
		} else {
			for len(perm) < 10 {
				perm += " "
			}
		}

		// Owner (may be empty for .. and .)
		owner := entry.Owner
		if len(owner) > 8 {
			owner = owner[:8]
		}

		// Size
		sizeStr := ""
		if !entry.IsDir || (entry.Name != ".." && entry.Name != ".") {
			sizeStr = FormatSize(entry.Size)
		} else {
			sizeStr = "-"
		}

		// ModTime
		modStr := ""
		if !entry.ModTime.IsZero() {
			modStr = entry.ModTime.Format("Jan 02 15:04")
		}

		// Name with dir suffix
		displayName := entry.Name
		if entry.IsDir {
			displayName += "/"
		}

		// Draw the row
		prefix := fmt.Sprintf(" %-10s %-8s %-6s %-12s ", perm, owner, sizeStr, modStr)
		drawStringColor(0, screenY, prefix, fg, bg)
		px := len([]rune(prefix))

		// Draw name (with underline color)
		nameAttr := nameFg
		if i != a.ExplCursor {
			nameAttr |= tb.AttrUnderline
		}
		for _, ch := range displayName {
			if px >= w {
				break
			}
			tb.SetCell(px, screenY, ch, nameAttr, bg)
			px++
		}

		// Fill rest of line
		for ; px < w; px++ {
			tb.SetCell(px, screenY, ' ', fg, bg)
		}
	}
}

func drawStringColor(x, y int, s string, fg, bg tb.Attribute) {
	for _, ch := range s {
		tb.SetCell(x, y, ch, fg, bg)
		x++
	}
}

// handleExplorerKey handles keystrokes in the explorer panel
func (a *App) handleExplorerKey(tab *Tab, ev tb.Event) {
	maxRows := a.editorHeight() - 2
	switch ev.Key {
	case tb.KeyArrowUp:
		if a.ExplCursor > 0 {
			a.ExplCursor--
			if a.ExplCursor < a.ExplScrollY {
				a.ExplScrollY = a.ExplCursor
			}
		}
	case tb.KeyArrowDown:
		if a.ExplCursor < len(a.ExplEntries)-1 {
			a.ExplCursor++
			if a.ExplCursor >= a.ExplScrollY+maxRows {
				a.ExplScrollY = a.ExplCursor - maxRows + 1
			}
		}
	case tb.KeyPgup:
		a.ExplCursor -= maxRows
		if a.ExplCursor < 0 {
			a.ExplCursor = 0
		}
		a.ExplScrollY = a.ExplCursor
	case tb.KeyPgdn:
		a.ExplCursor += maxRows
		if a.ExplCursor >= len(a.ExplEntries) {
			a.ExplCursor = len(a.ExplEntries) - 1
		}
		a.ExplScrollY = a.ExplCursor - maxRows + 1
		if a.ExplScrollY < 0 {
			a.ExplScrollY = 0
		}
	case tb.KeyEnter:
		a.explorerSelect()
	case tb.KeyEsc:
		if ev.Mod == 4 {
			// Ctrl+Esc: Go to parent directory
			parentDir := filepath.Dir(a.ExplorerDir)
			if parentDir != a.ExplorerDir {
				a.ExplorerDir = parentDir
				a.ExplCursor = 0
				a.ExplScrollY = 0
				a.reloadExplorer()
			}
		} else {
			a.closeTab()
		}
	}
	if ev.Ch == 'q' || ev.Ch == 'Q' {
		a.closeTab()
	}
	if ev.Ch == 'n' || ev.Ch == 'N' {
		a.explorerNewFile()
	}
	if ev.Ch == 'r' || ev.Ch == 'R' {
		a.explorerRename()
	}
	if ev.Ch == 'd' || ev.Ch == 'D' {
		a.explorerDelete()
	}
	tab.CurRow = a.ExplCursor
}

func (a *App) explorerSelect() {
	if len(a.ExplEntries) == 0 {
		return
	}
	entry := a.ExplEntries[a.ExplCursor]

	if entry.IsDir {
		var newDir string
		if entry.Name == ".." {
			newDir = filepath.Dir(a.ExplorerDir)
		} else if entry.Name == "." {
			newDir = a.ExplorerDir
		} else {
			newDir = filepath.Join(a.ExplorerDir, entry.Name)
		}
		a.ExplorerDir = newDir
		a.ExplCursor = 0
		a.ExplScrollY = 0
		a.reloadExplorer()
	} else {
		path := filepath.Join(a.ExplorerDir, entry.Name)
		// Close explorer tab and open file
		a.closeCurrentExplorer()
		a.openFile(path)
	}
}

func (a *App) reloadExplorer() {
	entries, err := LoadExplorerEntries(a.ExplorerDir)
	if err != nil {
		a.setStatus("Explorer error: " + err.Error())
		return
	}
	a.ExplEntries = entries
	// Update the explorer tab buffer with names for display
	var lines []string
	for _, e := range entries {
		n := e.Name
		if e.IsDir {
			n += "/"
		}
		lines = append(lines, n)
	}
	// Find and update the explorer tab
	for _, t := range a.Tabs {
		if t.Kind == PanelExplorer {
			t.Buffer.Lines = lines
			break
		}
	}
}

func (a *App) closeCurrentExplorer() {
	for i, t := range a.Tabs {
		if t.Kind == PanelExplorer {
			a.Tabs = append(a.Tabs[:i], a.Tabs[i+1:]...)
			if a.ActiveTab >= len(a.Tabs) {
				a.ActiveTab = len(a.Tabs) - 1
			}
			return
		}
	}
}

// explorerNewFile creates a new file
func (a *App) explorerNewFile() {
	a.setStatus("New file: use :o <name> to create")
}

// explorerRename renames the selected file
func (a *App) explorerRename() {
	if len(a.ExplEntries) == 0 {
		return
	}
	entry := a.ExplEntries[a.ExplCursor]
	if entry.Name == "." || entry.Name == ".." {
		return
	}
	oldPath := filepath.Join(a.ExplorerDir, entry.Name)
	a.setStatus(fmt.Sprintf("Rename %s - not implemented yet", oldPath))
}

// explorerDelete deletes the selected file
func (a *App) explorerDelete() {
	if len(a.ExplEntries) == 0 {
		return
	}
	entry := a.ExplEntries[a.ExplCursor]
	if entry.Name == "." || entry.Name == ".." {
		return
	}
	path := filepath.Join(a.ExplorerDir, entry.Name)
	if err := os.Remove(path); err != nil {
		a.setStatus("Delete error: " + err.Error())
	} else {
		a.setStatus("Deleted: " + entry.Name)
		a.reloadExplorer()
	}
}

// ExplFiles returns just the names for backward compat
func ExplFileNames(entries []ExplorerEntry) []string {
	names := make([]string, len(entries))
	for i, e := range entries {
		n := e.Name
		if e.IsDir {
			n += "/"
		}
		names[i] = n
	}
	return names
}

// explorerGoUp navigates up a directory
func (a *App) explorerGoUp() {
	a.ExplorerDir = filepath.Dir(a.ExplorerDir)
	a.ExplCursor = 0
	a.reloadExplorer()
}

// OpenExplorerTab opens or focuses the explorer tab
func (a *App) OpenExplorerTab() {
	for i, t := range a.Tabs {
		if t.Kind == PanelExplorer {
			a.ActiveTab = i
			return
		}
	}
	entries, err := LoadExplorerEntries(a.ExplorerDir)
	if err != nil {
		a.setStatus("Explorer error: " + err.Error())
		return
	}
	a.ExplEntries = entries
	a.ExplCursor = 0
	a.ExplScrollY = 0

	var lines []string
	for _, e := range entries {
		n := e.Name
		if e.IsDir {
			n += "/"
		}
		lines = append(lines, n)
	}

	buf, _ := NewBuffer("")
	buf.Lines = lines
	tab := &Tab{Buffer: buf, Kind: PanelExplorer}
	a.Tabs = append(a.Tabs, tab)
	a.ActiveTab = len(a.Tabs) - 1
}

// Unused legacy compat
var _ = strings.HasSuffix
