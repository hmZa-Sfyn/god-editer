package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tb "github.com/nsf/termbox-go"
)

// Theme holds all color definitions for the editor
type Theme struct {
	Name string

	// Primary palette
	BgPrimary   tb.Attribute
	BgSecondary tb.Attribute
	BgLast      tb.Attribute
	FgPrimary   tb.Attribute
	FgSecondary tb.Attribute
	FgLast      tb.Attribute

	// Semantic colors
	ColorStatus   tb.Attribute
	ColorTabAct   tb.Attribute
	ColorTabIn    tb.Attribute
	ColorCurLine  tb.Attribute
	ColorKeyword  tb.Attribute
	ColorString   tb.Attribute
	ColorComment  tb.Attribute
	ColorCmd      tb.Attribute
	ColorSel      tb.Attribute
	ColorErr      tb.Attribute
	ColorLineNo   tb.Attribute
	ColorOperator tb.Attribute
	ColorNumber   tb.Attribute
	ColorType     tb.Attribute
	ColorFunc     tb.Attribute

	// Status bar
	StatusFg tb.Attribute
	StatusBg tb.Attribute
}

// parseColor converts a string like "cyan", "blue", "196", or "default" to tb.Attribute
func parseColor(s string) tb.Attribute {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "default":
		return tb.ColorDefault
	case "black":
		return tb.ColorBlack
	case "red":
		return tb.ColorRed
	case "green":
		return tb.ColorGreen
	case "yellow":
		return tb.ColorYellow
	case "blue":
		return tb.ColorBlue
	case "magenta":
		return tb.ColorMagenta
	case "cyan":
		return tb.ColorCyan
	case "white":
		return tb.ColorWhite
	case "darkgray", "dark_gray":
		return tb.ColorDarkGray
	case "lightred", "light_red":
		return tb.ColorLightRed
	case "lightgreen", "light_green":
		return tb.ColorLightGreen
	case "lightyellow", "light_yellow":
		return tb.ColorLightYellow
	case "lightblue", "light_blue":
		return tb.ColorLightBlue
	case "lightmagenta", "light_magenta":
		return tb.ColorLightMagenta
	case "lightcyan", "light_cyan":
		return tb.ColorLightCyan
	case "lightwhite", "light_white":
		return tb.ColorWhite
	}
	// Try numeric 256-color
	n, err := strconv.Atoi(s)
	if err == nil && n >= 0 && n <= 255 {
		return tb.Attribute(n + 1)
	}
	return tb.ColorDefault
}

// DefaultThemes returns the built-in themes
func DefaultThemes() map[string]*Theme {
	themes := map[string]*Theme{
		"dark": {
			Name:          "dark",
			BgPrimary:     tb.ColorDefault,
			BgSecondary:   tb.Attribute(236),
			BgLast:        tb.Attribute(234),
			FgPrimary:     tb.ColorWhite,
			FgSecondary:   tb.ColorWhite,
			FgLast:        tb.ColorDarkGray,
			ColorStatus:   tb.ColorBlue,
			ColorTabAct:   tb.ColorCyan,
			ColorTabIn:    tb.ColorDefault,
			ColorCurLine:  tb.Attribute(236),
			ColorKeyword:  tb.ColorYellow,
			ColorString:   tb.ColorGreen,
			ColorComment:  tb.ColorDarkGray,
			ColorCmd:      tb.ColorMagenta,
			ColorSel:      tb.ColorBlue,
			ColorErr:      tb.ColorRed,
			ColorLineNo:   tb.ColorDarkGray,
			ColorOperator: tb.ColorLightCyan,
			ColorNumber:   tb.ColorLightMagenta,
			ColorType:     tb.ColorLightBlue,
			ColorFunc:     tb.ColorLightGreen,
			StatusFg:      tb.ColorBlack,
			StatusBg:      tb.ColorBlue,
		},
		"monokai": {
			Name:          "monokai",
			BgPrimary:     tb.Attribute(235),
			BgSecondary:   tb.Attribute(237),
			BgLast:        tb.Attribute(233),
			FgPrimary:     tb.Attribute(231),
			FgSecondary:   tb.Attribute(253),
			FgLast:        tb.Attribute(244),
			ColorStatus:   tb.Attribute(52),
			ColorTabAct:   tb.Attribute(197),
			ColorTabIn:    tb.Attribute(237),
			ColorCurLine:  tb.Attribute(237),
			ColorKeyword:  tb.Attribute(197),
			ColorString:   tb.Attribute(148),
			ColorComment:  tb.Attribute(244),
			ColorCmd:      tb.Attribute(208),
			ColorSel:      tb.Attribute(24),
			ColorErr:      tb.Attribute(197),
			ColorLineNo:   tb.Attribute(241),
			ColorOperator: tb.Attribute(197),
			ColorNumber:   tb.Attribute(141),
			ColorType:     tb.Attribute(81),
			ColorFunc:     tb.Attribute(148),
			StatusFg:      tb.Attribute(231),
			StatusBg:      tb.Attribute(52),
		},
		"solarized": {
			Name:          "solarized",
			BgPrimary:     tb.Attribute(234),
			BgSecondary:   tb.Attribute(235),
			BgLast:        tb.Attribute(233),
			FgPrimary:     tb.Attribute(136),
			FgSecondary:   tb.Attribute(244),
			FgLast:        tb.Attribute(240),
			ColorStatus:   tb.Attribute(24),
			ColorTabAct:   tb.Attribute(37),
			ColorTabIn:    tb.Attribute(235),
			ColorCurLine:  tb.Attribute(235),
			ColorKeyword:  tb.Attribute(33),
			ColorString:   tb.Attribute(64),
			ColorComment:  tb.Attribute(240),
			ColorCmd:      tb.Attribute(125),
			ColorSel:      tb.Attribute(24),
			ColorErr:      tb.Attribute(160),
			ColorLineNo:   tb.Attribute(240),
			ColorOperator: tb.Attribute(37),
			ColorNumber:   tb.Attribute(125),
			ColorType:     tb.Attribute(166),
			ColorFunc:     tb.Attribute(33),
			StatusFg:      tb.Attribute(231),
			StatusBg:      tb.Attribute(24),
		},
		"nord": {
			Name:          "nord",
			BgPrimary:     tb.Attribute(17),
			BgSecondary:   tb.Attribute(18),
			BgLast:        tb.Attribute(16),
			FgPrimary:     tb.Attribute(153),
			FgSecondary:   tb.Attribute(147),
			FgLast:        tb.Attribute(102),
			ColorStatus:   tb.Attribute(67),
			ColorTabAct:   tb.Attribute(111),
			ColorTabIn:    tb.Attribute(18),
			ColorCurLine:  tb.Attribute(18),
			ColorKeyword:  tb.Attribute(110),
			ColorString:   tb.Attribute(114),
			ColorComment:  tb.Attribute(102),
			ColorCmd:      tb.Attribute(146),
			ColorSel:      tb.Attribute(67),
			ColorErr:      tb.Attribute(210),
			ColorLineNo:   tb.Attribute(102),
			ColorOperator: tb.Attribute(110),
			ColorNumber:   tb.Attribute(179),
			ColorType:     tb.Attribute(109),
			ColorFunc:     tb.Attribute(153),
			StatusFg:      tb.Attribute(231),
			StatusBg:      tb.Attribute(67),
		},
		"light": {
			Name:          "light",
			BgPrimary:     tb.ColorWhite,
			BgSecondary:   tb.Attribute(253),
			BgLast:        tb.Attribute(250),
			FgPrimary:     tb.ColorBlack,
			FgSecondary:   tb.Attribute(238),
			FgLast:        tb.Attribute(244),
			ColorStatus:   tb.Attribute(153),
			ColorTabAct:   tb.Attribute(39),
			ColorTabIn:    tb.Attribute(250),
			ColorCurLine:  tb.Attribute(254),
			ColorKeyword:  tb.ColorBlue,
			ColorString:   tb.ColorGreen,
			ColorComment:  tb.Attribute(244),
			ColorCmd:      tb.ColorMagenta,
			ColorSel:      tb.Attribute(153),
			ColorErr:      tb.ColorRed,
			ColorLineNo:   tb.Attribute(244),
			ColorOperator: tb.ColorCyan,
			ColorNumber:   tb.ColorMagenta,
			ColorType:     tb.ColorBlue,
			ColorFunc:     tb.Attribute(22),
			StatusFg:      tb.ColorBlack,
			StatusBg:      tb.Attribute(153),
		},
	}
	return themes
}

// LoadThemeFile parses a .theme file and returns a Theme
func LoadThemeFile(path string) (*Theme, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	t := &Theme{}
	t.Name = strings.TrimSuffix(filepath.Base(path), ".theme")

	// Start with dark defaults
	defaults := DefaultThemes()["dark"]
	*t = *defaults
	t.Name = strings.TrimSuffix(filepath.Base(path), ".theme")

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := parseColor(parts[1])

		switch key {
		case "bg_primary":
			t.BgPrimary = val
		case "bg_secondary":
			t.BgSecondary = val
		case "bg_last":
			t.BgLast = val
		case "fg_primary":
			t.FgPrimary = val
		case "fg_secondary":
			t.FgSecondary = val
		case "fg_last":
			t.FgLast = val
		case "color_status":
			t.ColorStatus = val
		case "color_tab_active":
			t.ColorTabAct = val
		case "color_tab_inactive":
			t.ColorTabIn = val
		case "color_curline":
			t.ColorCurLine = val
		case "color_keyword":
			t.ColorKeyword = val
		case "color_string":
			t.ColorString = val
		case "color_comment":
			t.ColorComment = val
		case "color_cmd":
			t.ColorCmd = val
		case "color_sel":
			t.ColorSel = val
		case "color_err":
			t.ColorErr = val
		case "color_lineno":
			t.ColorLineNo = val
		case "color_operator":
			t.ColorOperator = val
		case "color_number":
			t.ColorNumber = val
		case "color_type":
			t.ColorType = val
		case "color_func":
			t.ColorFunc = val
		case "status_fg":
			t.StatusFg = val
		case "status_bg":
			t.StatusBg = val
		}
	}
	return t, scanner.Err()
}

// WriteDefaultThemeFiles writes the built-in themes as .theme files
func WriteDefaultThemeFiles(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	templates := map[string]string{
		"dark": `# gide dark theme
bg_primary     = default
bg_secondary   = 236
bg_last        = 234
fg_primary     = white
fg_secondary   = light_white
fg_last        = darkgray
color_status   = blue
color_tab_active   = cyan
color_tab_inactive = default
color_curline  = 236
color_keyword  = yellow
color_string   = green
color_comment  = darkgray
color_cmd      = magenta
color_sel      = blue
color_err      = red
color_lineno   = darkgray
color_operator = light_cyan
color_number   = light_magenta
color_type     = light_blue
color_func     = light_green
status_fg      = black
status_bg      = blue
`,
		"monokai": `# gide monokai theme
bg_primary     = 235
bg_secondary   = 237
bg_last        = 233
fg_primary     = 231
fg_secondary   = 253
fg_last        = 244
color_status   = 52
color_tab_active   = 197
color_tab_inactive = 237
color_curline  = 237
color_keyword  = 197
color_string   = 148
color_comment  = 244
color_cmd      = 208
color_sel      = 24
color_err      = 197
color_lineno   = 241
color_operator = 197
color_number   = 141
color_type     = 81
color_func     = 148
status_fg      = 231
status_bg      = 52
`,
		"solarized": `# gide solarized theme
bg_primary     = 234
bg_secondary   = 235
bg_last        = 233
fg_primary     = 136
fg_secondary   = 244
fg_last        = 240
color_status   = 24
color_tab_active   = 37
color_tab_inactive = 235
color_curline  = 235
color_keyword  = 33
color_string   = 64
color_comment  = 240
color_cmd      = 125
color_sel      = 24
color_err      = 160
color_lineno   = 240
color_operator = 37
color_number   = 125
color_type     = 166
color_func     = 33
status_fg      = 231
status_bg      = 24
`,
		"nord": `# gide nord theme
bg_primary     = 17
bg_secondary   = 18
bg_last        = 16
fg_primary     = 153
fg_secondary   = 147
fg_last        = 102
color_status   = 67
color_tab_active   = 111
color_tab_inactive = 18
color_curline  = 18
color_keyword  = 110
color_string   = 114
color_comment  = 102
color_cmd      = 146
color_sel      = 67
color_err      = 210
color_lineno   = 102
color_operator = 110
color_number   = 179
color_type     = 109
color_func     = 153
status_fg      = 231
status_bg      = 67
`,
		"light": `# gide light theme
bg_primary     = white
bg_secondary   = 253
bg_last        = 250
fg_primary     = black
fg_secondary   = 238
fg_last        = 244
color_status   = 153
color_tab_active   = 39
color_tab_inactive = 250
color_curline  = 254
color_keyword  = blue
color_string   = green
color_comment  = 244
color_cmd      = magenta
color_sel      = 153
color_err      = red
color_lineno   = 244
color_operator = cyan
color_number   = magenta
color_type     = blue
color_func     = 22
status_fg      = black
status_bg      = 153
`,
	}

	for name, content := range templates {
		path := filepath.Join(dir, name+".theme")
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				return fmt.Errorf("writing theme %s: %w", name, err)
			}
		}
	}
	return nil
}

// ThemeDir returns the directory for theme files
func ThemeDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "gide", "themes")
}

// LoadAllThemes loads built-in themes + any .theme files from ThemeDir
func LoadAllThemes() map[string]*Theme {
	themes := DefaultThemes()
	dir := ThemeDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return themes
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".theme") {
			path := filepath.Join(dir, e.Name())
			t, err := LoadThemeFile(path)
			if err == nil {
				themes[t.Name] = t
			}
		}
	}
	return themes
}
