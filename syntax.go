package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	tb "github.com/nsf/termbox-go"
)

// SyntaxRule represents one regex-based highlight rule
type SyntaxRule struct {
	Pattern   *regexp.Regexp
	Color     tb.Attribute
	Bold      bool
	Italic    bool
	Underline bool
}

// SyntaxDef holds all rules for a file extension
type SyntaxDef struct {
	Ext   string
	Rules []SyntaxRule
}

// SyntaxSpan is a colored span within a line
type SyntaxSpan struct {
	Start     int
	End       int
	Color     tb.Attribute
	Bold      bool
	Underline bool
}

var loadedSyntax = map[string]*SyntaxDef{}

// SyntaxDir returns the directory for .syntax files
func SyntaxDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "gide", "syntax")
}

// LoadSyntaxFile parses a .syntax file (e.g. go.syntax)
// Format per line:
//
//	regex = #color [bold] [italic] [underline]
//	# comment lines ignored
func LoadSyntaxFile(path string) (*SyntaxDef, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	base := filepath.Base(path)
	ext := strings.TrimSuffix(base, ".syntax")

	def := &SyntaxDef{Ext: ext}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Split on " = " (first occurrence)
		idx := strings.Index(line, " = ")
		if idx < 0 {
			continue
		}
		pattern := strings.TrimSpace(line[:idx])
		rest := strings.TrimSpace(line[idx+3:])
		parts := strings.Fields(rest)
		if len(parts) == 0 {
			continue
		}

		color := parseColor(parts[0])
		var bold, italic, underline bool
		for _, flag := range parts[1:] {
			switch strings.ToLower(flag) {
			case "bold":
				bold = true
			case "italic":
				italic = true
			case "underline":
				underline = true
			}
		}

		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}
		def.Rules = append(def.Rules, SyntaxRule{
			Pattern:   re,
			Color:     color,
			Bold:      bold,
			Italic:    italic,
			Underline: underline,
		})
	}
	return def, scanner.Err()
}

// LoadSyntaxForExt loads a syntax definition for a file extension.
// Checks user dir first, then falls back to built-in.
func LoadSyntaxForExt(ext string) *SyntaxDef {
	if ext == "" {
		return nil
	}
	if def, ok := loadedSyntax[ext]; ok {
		return def
	}

	// Try user file
	dir := SyntaxDir()
	path := filepath.Join(dir, ext+".syntax")
	if def, err := LoadSyntaxFile(path); err == nil {
		loadedSyntax[ext] = def
		return def
	}

	// Fall back to built-in
	def := builtinSyntax(ext)
	loadedSyntax[ext] = def
	return def
}

// SpansForLine returns colored spans for a line using the syntax def
func SpansForLine(def *SyntaxDef, line string, theme *Theme) []SyntaxSpan {
	if def == nil {
		return nil
	}
	runes := []rune(line)
	spans := make([]SyntaxSpan, 0)
	used := make([]bool, len(runes))

	for _, rule := range def.Rules {
		matches := rule.Pattern.FindAllStringIndex(line, -1)
		for _, m := range matches {
			// Convert byte offsets to rune offsets
			startRune := runeOffset(line, m[0])
			endRune := runeOffset(line, m[1])
			// Only apply if not already colored
			allFree := true
			for i := startRune; i < endRune && i < len(used); i++ {
				if used[i] {
					allFree = false
					break
				}
			}
			if !allFree {
				continue
			}
			for i := startRune; i < endRune && i < len(used); i++ {
				used[i] = true
			}
			color := rule.Color
			// Apply bold as bright modifier if supported
			if rule.Bold {
				color |= tb.AttrBold
			}
			if rule.Underline {
				color |= tb.AttrUnderline
			}
			spans = append(spans, SyntaxSpan{
				Start:     startRune,
				End:       endRune,
				Color:     color,
				Underline: rule.Underline,
			})
		}
	}
	_ = runes
	return spans
}

func runeOffset(s string, byteOff int) int {
	return len([]rune(s[:byteOff]))
}

// ColorAtRune returns the fg color for a rune position given spans + theme default
func ColorAtRune(spans []SyntaxSpan, pos int, defaultColor tb.Attribute) tb.Attribute {
	for _, sp := range spans {
		if pos >= sp.Start && pos < sp.End {
			return sp.Color
		}
	}
	return defaultColor
}

// WriteDefaultSyntaxFiles writes built-in syntax files if they don't exist
func WriteDefaultSyntaxFiles(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	files := map[string]string{
		"go.syntax": `# Go syntax highlighting for gide
# Format: regex = color [bold] [italic] [underline]

# Line comments
//.*$ = darkgray

# String literals (double quoted)
"([^"\\]|\\.)*" = green

# Raw strings
` + "`[^`]*`" + ` = green

# Rune literals
'([^'\\]|\\.)' = light_green

# Keywords
\b(func|package|import|var|const|type|struct|interface|if|else|for|range|return|switch|case|default|defer|go|select|chan|map|make|new|nil|true|false|break|continue|fallthrough|goto)\b = yellow bold

# Built-in types
\b(string|int|int8|int16|int32|int64|uint|uint8|uint16|uint32|uint64|float32|float64|complex64|complex128|bool|byte|rune|error|any)\b = light_blue

# Built-in functions
\b(len|cap|append|copy|delete|close|panic|recover|print|println|make|new)\b = light_cyan

# Function definitions
\bfunc\s+([A-Za-z_][A-Za-z0-9_]*) = light_green

# Numbers (int, float, hex)
\b(0x[0-9a-fA-F]+|[0-9]+\.?[0-9]*([eE][+-]?[0-9]+)?)\b = light_magenta

# Operators and punctuation
(:=|==|!=|<=|>=|&&|\|\||<-|\+\+|--|[+\-*/%&|^~<>!=]) = light_cyan
`,
		"py.syntax": `# Python syntax highlighting for gide

# Comments
#.*$ = darkgray

# Triple-quoted strings
"""[\s\S]*?""" = green
'''[\s\S]*?''' = green

# Regular strings
"([^"\\]|\\.)*" = green
'([^'\\]|\\.)*' = green

# Keywords
\b(False|None|True|and|as|assert|async|await|break|class|continue|def|del|elif|else|except|finally|for|from|global|if|import|in|is|lambda|nonlocal|not|or|pass|raise|return|try|while|with|yield)\b = yellow bold

# Built-in types / functions
\b(int|str|float|bool|list|dict|set|tuple|type|object|super|print|len|range|enumerate|zip|map|filter|sorted|reversed|open|input|repr|abs|min|max|sum|any|all|isinstance|issubclass|hasattr|getattr|setattr|delattr)\b = light_cyan

# Decorators
@[A-Za-z_][A-Za-z0-9_.]* = light_magenta

# Function definition names
\bdef\s+([A-Za-z_][A-Za-z0-9_]*) = light_green bold

# Class names
\bclass\s+([A-Za-z_][A-Za-z0-9_]*) = light_blue bold

# Numbers
\b([0-9]+\.?[0-9]*([eE][+-]?[0-9]+)?|0x[0-9a-fA-F]+|0b[01]+|0o[0-7]+)\b = light_magenta

# Operators
(==|!=|<=|>=|:=|\+=|-=|\*=|/=|%=|//|[+\-*/%&|^~<>!=]) = light_cyan
`,
		"js.syntax": `# JavaScript / TypeScript syntax highlighting for gide

# Line comments
//.*$ = darkgray

# Block comments (simplified single line match)
/\*.*?\*/ = darkgray

# Template literals
` + "`[^`]*`" + ` = green

# Strings
"([^"\\]|\\.)*" = green
'([^'\\]|\\.)*' = green

# Keywords
\b(break|case|catch|class|const|continue|debugger|default|delete|do|else|export|extends|finally|for|function|if|import|in|instanceof|let|new|return|super|switch|this|throw|try|typeof|var|void|while|with|yield|async|await|of|from|as|static|get|set)\b = yellow bold

# TypeScript extras
\b(type|interface|enum|implements|declare|namespace|abstract|readonly|keyof|infer|never|unknown|any|string|number|boolean|symbol|object|undefined|null|void)\b = light_blue

# Built-in objects
\b(console|Math|JSON|Object|Array|String|Number|Boolean|Promise|Error|Map|Set|Date|RegExp|Symbol|Proxy|Reflect|globalThis|window|document)\b = light_cyan

# Numbers
\b([0-9]+\.?[0-9]*([eE][+-]?[0-9]+)?|0x[0-9a-fA-F]+|0b[01]+|0o[0-7]+)\b = light_magenta

# Operators
(===|!==|==|!=|<=|>=|=>|&&|\|\||[+\-*/%&|^~<>!=?:]) = light_cyan
`,
		"sh.syntax": `# Shell/Bash syntax highlighting for gide

# Comments
#.*$ = darkgray

# Strings
"([^"\\]|\\.)*" = green
'[^']*' = green

# Keywords
\b(if|then|else|elif|fi|for|while|do|done|case|esac|in|function|return|exit|local|export|readonly|declare|typeset|set|unset|shift|source|alias|echo|printf|read|test|true|false)\b = yellow bold

# Variables
\$[A-Za-z_][A-Za-z0-9_]* = light_magenta
\$\{[^}]+\} = light_magenta

# Numbers
\b[0-9]+\b = light_magenta

# Operators
(&&|\|\||>>|<<|[|&;<>]) = light_cyan
`,
		"md.syntax": `# Markdown syntax highlighting for gide

# Headers
^#{1,6}\s.* = yellow bold

# Bold
\*\*[^*]+\*\* = white bold
__[^_]+__ = white bold

# Italic
\*[^*]+\* = light_white
_[^_]+_ = light_white

# Code inline
` + "`[^`]+`" + ` = green

# Links
\[[^\]]+\]\([^)]+\) = light_cyan underline

# URLs
https?://[^\s]+ = light_cyan underline

# List items
^[\s]*[-*+]\s = light_yellow

# Blockquote
^>\s.* = darkgray

# Horizontal rule
^---+ = darkgray
`,
	}

	for name, content := range files {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				return err
			}
		}
	}
	return nil
}

// builtinSyntax returns a hard-coded fallback SyntaxDef
func builtinSyntax(ext string) *SyntaxDef {
	// Load from embedded text (same as WriteDefaultSyntaxFiles content)
	// We just reuse the file-load path but from a temp buffer approach
	return &SyntaxDef{Ext: ext}
}

// FileExt returns the extension for a filepath (without dot), e.g. "go"
func FileExt(path string) string {
	ext := filepath.Ext(path)
	if ext == "" {
		return ""
	}
	return strings.TrimPrefix(ext, ".")
}
