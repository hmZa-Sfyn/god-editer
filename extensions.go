package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// SyntaxToken represents a colored region of a line
type SyntaxToken struct {
	Start int
	End   int
	Color string
}

// SyntaxRule is a single highlighting rule
type SyntaxRule struct {
	Pattern *regexp.Regexp
	Color   string
	Name    string
}

// SyntaxDef is the full syntax definition for a language
type SyntaxDef struct {
	Lang  string
	Rules []SyntaxRule
}

// ExtensionManager loads and applies .ext syntax files
type ExtensionManager struct {
	syntaxDefs map[string]*SyntaxDef // lang -> def
}

func NewExtensionManager() *ExtensionManager {
	return &ExtensionManager{
		syntaxDefs: make(map[string]*SyntaxDef),
	}
}

// LoadExtensions scans a directory for *.syntax.ext files and loads them
func (em *ExtensionManager) LoadExtensions(dir string) {
	// load built-in defaults first
	em.loadBuiltins()

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".syntax.ext") {
			path := filepath.Join(dir, e.Name())
			lang := strings.TrimSuffix(e.Name(), ".syntax.ext")
			def, err := parseExtFile(path, lang)
			if err == nil {
				em.syntaxDefs[lang] = def
			}
		}
	}

	// also look in ~/.config/goed/
	home, err := os.UserHomeDir()
	if err == nil {
		configDir := filepath.Join(home, ".config", "goed")
		entries2, err := os.ReadDir(configDir)
		if err == nil {
			for _, e := range entries2 {
				if strings.HasSuffix(e.Name(), ".syntax.ext") {
					path := filepath.Join(configDir, e.Name())
					lang := strings.TrimSuffix(e.Name(), ".syntax.ext")
					def, err := parseExtFile(path, lang)
					if err == nil {
						em.syntaxDefs[lang] = def
					}
				}
			}
		}
	}
}

// Highlight returns syntax tokens for a line of the given language
func (em *ExtensionManager) Highlight(lang, line string) []SyntaxToken {
	def, ok := em.syntaxDefs[lang]
	if !ok {
		return nil
	}
	var tokens []SyntaxToken
	for _, rule := range def.Rules {
		matches := rule.Pattern.FindAllStringIndex(line, -1)
		for _, m := range matches {
			// convert byte indices to rune indices
			start := len([]rune(line[:m[0]]))
			end := len([]rune(line[:m[1]]))
			tokens = append(tokens, SyntaxToken{Start: start, End: end, Color: rule.Color})
		}
	}
	return tokens
}

// parseExtFile parses a .syntax.ext file
// Format:
//   keywords = ["def", "class", ...]
//   @string = "..."      (regex pattern)
//   @comment = #.*
//   #color for the next rule: #ff0000
func parseExtFile(path, lang string) (*SyntaxDef, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	def := &SyntaxDef{Lang: lang}
	scanner := bufio.NewScanner(f)

	currentColor := "#7aa2f7" // default blue
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		// comment lines starting with ## are skipped
		if strings.HasPrefix(line, "##") {
			continue
		}
		// color directive: #color = #rrggbb
		if strings.HasPrefix(line, "#color") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				currentColor = strings.TrimSpace(parts[1])
			}
			continue
		}
		// keywords line: keywords = ["def", "class", ...]
		if strings.HasPrefix(line, "keywords") {
			color := currentColor
			kws := parseKeywordList(line)
			if len(kws) > 0 {
				pattern := `\b(` + strings.Join(escapeKeywords(kws), "|") + `)\b`
				re, err := regexp.Compile(pattern)
				if err == nil {
					def.Rules = append(def.Rules, SyntaxRule{Pattern: re, Color: color, Name: "keyword"})
				}
			}
			continue
		}
		// @name = pattern
		if strings.HasPrefix(line, "@") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}
			name := strings.TrimSpace(parts[0][1:])
			patStr := strings.TrimSpace(parts[1])
			color := colorForName(name, currentColor)
			re, err := convertPattern(patStr)
			if err != nil {
				continue
			}
			def.Rules = append(def.Rules, SyntaxRule{Pattern: re, Color: color, Name: name})
		}
	}
	return def, nil
}

func parseKeywordList(line string) []string {
	start := strings.Index(line, "[")
	end := strings.LastIndex(line, "]")
	if start < 0 || end < 0 || end <= start {
		return nil
	}
	inner := line[start+1 : end]
	parts := strings.Split(inner, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, `"'`)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func escapeKeywords(kws []string) []string {
	var out []string
	for _, kw := range kws {
		out = append(out, regexp.QuoteMeta(kw))
	}
	return out
}

// convertPattern converts the simplified ext pattern format to regexp
// Simplified: use \".*\" style for strings (we convert to real regex)
func convertPattern(pat string) (*regexp.Regexp, error) {
	// If it already looks like a regex, use it directly
	if !strings.Contains(pat, `\"`) {
		return regexp.Compile(pat)
	}
	// Convert \" to " for regex
	pat = strings.ReplaceAll(pat, `\"`, `"`)
	return regexp.Compile(pat)
}

func colorForName(name, defaultColor string) string {
	switch strings.ToLower(name) {
	case "string":
		return "#9ece6a"
	case "comment":
		return "#565f89"
	case "number":
		return "#ff9e64"
	case "type":
		return "#2ac3de"
	case "function":
		return "#7aa2f7"
	case "operator":
		return "#89ddff"
	case "constant":
		return "#bb9af7"
	case "variable":
		return "#e0af68"
	}
	return defaultColor
}

// loadBuiltins creates built-in syntax definitions for common languages
func (em *ExtensionManager) loadBuiltins() {
	em.syntaxDefs["go"] = goSyntax()
	em.syntaxDefs["py"] = pythonSyntax()
	em.syntaxDefs["js"] = jsSyntax()
	em.syntaxDefs["ts"] = jsSyntax()
	em.syntaxDefs["sh"] = shellSyntax()
	em.syntaxDefs["md"] = markdownSyntax()
	em.syntaxDefs["json"] = jsonSyntax()
	em.syntaxDefs["rs"] = rustSyntax()
	em.syntaxDefs["c"] = cSyntax()
	em.syntaxDefs["cpp"] = cSyntax()
	em.syntaxDefs["html"] = htmlSyntax()
	em.syntaxDefs["css"] = cssSyntax()
	em.syntaxDefs["yaml"] = yamlSyntax()
	em.syntaxDefs["yml"] = yamlSyntax()
}

func mustCompile(s string) *regexp.Regexp {
	return regexp.MustCompile(s)
}

func keywordRule(words []string, color string) SyntaxRule {
	pattern := `\b(` + strings.Join(words, "|") + `)\b`
	return SyntaxRule{Pattern: mustCompile(pattern), Color: color, Name: "keyword"}
}

func goSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "go", Rules: []SyntaxRule{
		keywordRule([]string{
			"package", "import", "func", "var", "const", "type", "struct", "interface",
			"map", "chan", "if", "else", "for", "range", "return", "defer", "go",
			"select", "switch", "case", "default", "break", "continue", "fallthrough",
			"goto", "make", "new", "len", "cap", "append", "copy", "delete", "close",
			"panic", "recover", "nil", "true", "false", "iota",
		}, "#bb9af7"),
		{Pattern: mustCompile(`\b(string|int|int8|int16|int32|int64|uint|uint8|uint16|uint32|uint64|float32|float64|complex64|complex128|bool|byte|rune|error|any)\b`), Color: "#2ac3de", Name: "type"},
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile("`[^`]*`"), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`'(?:[^'\\]|\\.)*'`), Color: "#9ece6a", Name: "char"},
		{Pattern: mustCompile(`//.*$`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`/\*.*?\*/`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`\b\d+(\.\d+)?\b`), Color: "#ff9e64", Name: "number"},
		{Pattern: mustCompile(`\b[A-Z][A-Za-z0-9]*\b`), Color: "#2ac3de", Name: "type"},
	}}
}

func pythonSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "py", Rules: []SyntaxRule{
		keywordRule([]string{
			"def", "class", "import", "from", "as", "if", "elif", "else", "for",
			"while", "return", "yield", "pass", "break", "continue", "and", "or",
			"not", "in", "is", "lambda", "with", "try", "except", "finally", "raise",
			"global", "nonlocal", "del", "assert", "async", "await",
		}, "#bb9af7"),
		keywordRule([]string{"True", "False", "None"}, "#ff9e64"),
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`"""[\s\S]*?"""|'''[\s\S]*?'''`), Color: "#9ece6a", Name: "docstring"},
		{Pattern: mustCompile(`#.*$`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`\b\d+(\.\d+)?\b`), Color: "#ff9e64", Name: "number"},
		{Pattern: mustCompile(`\bdef\s+(\w+)`), Color: "#7aa2f7", Name: "function"},
		{Pattern: mustCompile(`\bclass\s+(\w+)`), Color: "#2ac3de", Name: "type"},
	}}
}

func jsSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "js", Rules: []SyntaxRule{
		keywordRule([]string{
			"const", "let", "var", "function", "return", "if", "else", "for", "while",
			"do", "switch", "case", "break", "continue", "new", "delete", "typeof",
			"instanceof", "in", "of", "import", "export", "default", "class", "extends",
			"super", "this", "async", "await", "try", "catch", "finally", "throw",
			"yield", "from", "static", "get", "set",
		}, "#bb9af7"),
		keywordRule([]string{"true", "false", "null", "undefined", "NaN", "Infinity"}, "#ff9e64"),
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile("`[^`]*`"), Color: "#9ece6a", Name: "template"},
		{Pattern: mustCompile(`//.*$`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`\b\d+(\.\d+)?\b`), Color: "#ff9e64", Name: "number"},
	}}
}

func shellSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "sh", Rules: []SyntaxRule{
		keywordRule([]string{
			"if", "then", "else", "elif", "fi", "for", "in", "do", "done",
			"while", "until", "case", "esac", "function", "return", "export",
			"local", "readonly", "unset", "shift", "source", "echo", "exit",
		}, "#bb9af7"),
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"|'[^']*'`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`#.*$`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`\$\{?[A-Za-z_][A-Za-z0-9_]*\}?`), Color: "#e0af68", Name: "variable"},
		{Pattern: mustCompile(`\b\d+\b`), Color: "#ff9e64", Name: "number"},
	}}
}

func markdownSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "md", Rules: []SyntaxRule{
		{Pattern: mustCompile(`^#{1,6}\s.*$`), Color: "#7aa2f7", Name: "heading"},
		{Pattern: mustCompile("`[^`]+`"), Color: "#9ece6a", Name: "code"},
		{Pattern: mustCompile(`\*\*[^*]+\*\*`), Color: "#e0af68", Name: "bold"},
		{Pattern: mustCompile(`\*[^*]+\*`), Color: "#bb9af7", Name: "italic"},
		{Pattern: mustCompile(`\[[^\]]+\]\([^)]+\)`), Color: "#2ac3de", Name: "link"},
		{Pattern: mustCompile(`^[-*+]\s`), Color: "#ff9e64", Name: "bullet"},
		{Pattern: mustCompile(`^>\s.*$`), Color: "#565f89", Name: "quote"},
	}}
}

func jsonSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "json", Rules: []SyntaxRule{
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"\s*:`), Color: "#7aa2f7", Name: "key"},
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`\b(true|false|null)\b`), Color: "#ff9e64", Name: "literal"},
		{Pattern: mustCompile(`\b-?\d+(\.\d+)?([eE][+-]?\d+)?\b`), Color: "#ff9e64", Name: "number"},
	}}
}

func rustSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "rs", Rules: []SyntaxRule{
		keywordRule([]string{
			"fn", "let", "mut", "const", "static", "struct", "enum", "trait", "impl",
			"use", "mod", "pub", "crate", "super", "self", "Self", "type", "where",
			"if", "else", "match", "loop", "while", "for", "in", "return", "break",
			"continue", "move", "ref", "async", "await", "dyn", "box", "unsafe",
		}, "#bb9af7"),
		keywordRule([]string{"true", "false", "None", "Some", "Ok", "Err"}, "#ff9e64"),
		{Pattern: mustCompile(`\b(i8|i16|i32|i64|i128|isize|u8|u16|u32|u64|u128|usize|f32|f64|bool|char|str|String)\b`), Color: "#2ac3de", Name: "type"},
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`//.*$`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`\b\d+(\.\d+)?(_\w+)?\b`), Color: "#ff9e64", Name: "number"},
	}}
}

func cSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "c", Rules: []SyntaxRule{
		keywordRule([]string{
			"int", "char", "float", "double", "void", "long", "short", "unsigned",
			"signed", "struct", "union", "enum", "typedef", "const", "static",
			"extern", "register", "volatile", "if", "else", "for", "while", "do",
			"switch", "case", "default", "break", "continue", "return", "goto",
			"sizeof", "auto", "inline",
		}, "#bb9af7"),
		{Pattern: mustCompile(`"(?:[^"\\]|\\.)*"`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`'(?:[^'\\]|\\.)'`), Color: "#9ece6a", Name: "char"},
		{Pattern: mustCompile(`//.*$`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`/\*[\s\S]*?\*/`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`#\w+`), Color: "#e0af68", Name: "preprocessor"},
		{Pattern: mustCompile(`\b\d+(\.\d+)?\b`), Color: "#ff9e64", Name: "number"},
	}}
}

func htmlSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "html", Rules: []SyntaxRule{
		{Pattern: mustCompile(`<!--[\s\S]*?-->`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`</?[a-zA-Z][a-zA-Z0-9]*`), Color: "#f7768e", Name: "tag"},
		{Pattern: mustCompile(`[a-zA-Z-]+=`), Color: "#bb9af7", Name: "attr"},
		{Pattern: mustCompile(`"[^"]*"`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`&[a-zA-Z]+;`), Color: "#e0af68", Name: "entity"},
	}}
}

func cssSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "css", Rules: []SyntaxRule{
		{Pattern: mustCompile(`/\*[\s\S]*?\*/`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`[.#]?[a-zA-Z][a-zA-Z0-9_-]*\s*\{`), Color: "#7aa2f7", Name: "selector"},
		{Pattern: mustCompile(`[a-zA-Z-]+\s*:`), Color: "#bb9af7", Name: "property"},
		{Pattern: mustCompile(`"[^"]*"|'[^']*'`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`#[0-9a-fA-F]{3,6}`), Color: "#ff9e64", Name: "color"},
		{Pattern: mustCompile(`\b\d+(\.\d+)?(px|em|rem|%|vh|vw|pt|cm|s|ms)?\b`), Color: "#ff9e64", Name: "number"},
	}}
}

func yamlSyntax() *SyntaxDef {
	return &SyntaxDef{Lang: "yaml", Rules: []SyntaxRule{
		{Pattern: mustCompile(`#.*$`), Color: "#565f89", Name: "comment"},
		{Pattern: mustCompile(`^[\s]*[a-zA-Z_][a-zA-Z0-9_-]*\s*:`), Color: "#7aa2f7", Name: "key"},
		{Pattern: mustCompile(`"[^"]*"|'[^']*'`), Color: "#9ece6a", Name: "string"},
		{Pattern: mustCompile(`\b(true|false|null|yes|no)\b`), Color: "#ff9e64", Name: "literal"},
		{Pattern: mustCompile(`\b\d+(\.\d+)?\b`), Color: "#ff9e64", Name: "number"},
		{Pattern: mustCompile(`^[\s]*-\s`), Color: "#bb9af7", Name: "bullet"},
	}}
}
