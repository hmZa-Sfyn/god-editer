package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

// Buffer holds file content as lines
type Buffer struct {
	Lines     []string
	FilePath  string
	Modified  bool
	UndoStack []UndoEntry
	RedoStack []UndoEntry
}

type UndoEntry struct {
	Lines  []string
	CurRow int
	CurCol int
}

func NewBuffer(path string) (*Buffer, error) {
	b := &Buffer{FilePath: path}
	if path == "" {
		b.Lines = []string{""}
		return b, nil
	}

	// Check file size
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			b.Lines = []string{""}
			return b, nil
		}
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}

	// If file is large (>1MB or >10000 lines), load in chunks
	const maxLines = 1000
	const maxSize = 1000000 // 1MB
	if len(data) > maxSize || len(lines) > maxLines {
		// Load only first maxLines
		if len(lines) > maxLines {
			lines = lines[:maxLines]
			lines = append(lines, "", "[File truncated - large file. Use :full to load completely]")
		}
		// TODO: Add flag to load full file
	}

	b.Lines = lines
	return b, nil
}

func (b *Buffer) Save() error {
	if b.FilePath == "" {
		return fmt.Errorf("no file path")
	}
	content := strings.Join(b.Lines, "\n")
	err := os.WriteFile(b.FilePath, []byte(content), 0644)
	if err == nil {
		b.Modified = false
	}
	return err
}

func (b *Buffer) snapshot(row, col int) {
	lines := make([]string, len(b.Lines))
	copy(lines, b.Lines)
	b.UndoStack = append(b.UndoStack, UndoEntry{lines, row, col})
	b.RedoStack = nil // clear redo on new action
}

func (b *Buffer) Undo() (int, int, bool) {
	if len(b.UndoStack) == 0 {
		return 0, 0, false
	}
	n := len(b.UndoStack)
	entry := b.UndoStack[n-1]
	b.UndoStack = b.UndoStack[:n-1]
	// save current to redo
	cur := make([]string, len(b.Lines))
	copy(cur, b.Lines)
	b.RedoStack = append(b.RedoStack, UndoEntry{cur, entry.CurRow, entry.CurCol})
	b.Lines = entry.Lines
	b.Modified = true
	return entry.CurRow, entry.CurCol, true
}

func (b *Buffer) Redo() (int, int, bool) {
	if len(b.RedoStack) == 0 {
		return 0, 0, false
	}
	n := len(b.RedoStack)
	entry := b.RedoStack[n-1]
	b.RedoStack = b.RedoStack[:n-1]
	cur := make([]string, len(b.Lines))
	copy(cur, b.Lines)
	b.UndoStack = append(b.UndoStack, UndoEntry{cur, entry.CurRow, entry.CurCol})
	b.Lines = entry.Lines
	b.Modified = true
	return entry.CurRow, entry.CurCol, true
}

// InsertChar inserts a rune at row, col
func (b *Buffer) InsertChar(row, col int, ch rune) {
	b.snapshot(row, col)
	b.Modified = true
	line := b.Lines[row]
	runes := []rune(line)
	if col > len(runes) {
		col = len(runes)
	}
	runes = append(runes[:col], append([]rune{ch}, runes[col:]...)...)
	b.Lines[row] = string(runes)
}

// DeleteChar deletes char at row, col (backspace)
func (b *Buffer) DeleteChar(row, col int) (int, int) {
	b.snapshot(row, col)
	b.Modified = true
	if col == 0 {
		if row == 0 {
			return row, col
		}
		// merge with previous line
		prev := b.Lines[row-1]
		newCol := utf8.RuneCountInString(prev)
		b.Lines[row-1] = prev + b.Lines[row]
		b.Lines = append(b.Lines[:row], b.Lines[row+1:]...)
		return row - 1, newCol
	}
	line := []rune(b.Lines[row])
	line = append(line[:col-1], line[col:]...)
	b.Lines[row] = string(line)
	return row, col - 1
}

// DeleteForward deletes char at col (delete key)
func (b *Buffer) DeleteForward(row, col int) {
	b.snapshot(row, col)
	b.Modified = true
	line := []rune(b.Lines[row])
	if col >= len(line) {
		if row+1 < len(b.Lines) {
			b.Lines[row] = b.Lines[row] + b.Lines[row+1]
			b.Lines = append(b.Lines[:row+1], b.Lines[row+2:]...)
		}
		return
	}
	line = append(line[:col], line[col+1:]...)
	b.Lines[row] = string(line)
}

// NewLine splits line at row, col
func (b *Buffer) NewLine(row, col int) (int, int) {
	b.snapshot(row, col)
	b.Modified = true
	line := []rune(b.Lines[row])
	// auto-indent
	indent := ""
	for _, ch := range line {
		if ch == ' ' || ch == '\t' {
			indent += string(ch)
		} else {
			break
		}
	}
	rest := string(line[col:])
	b.Lines[row] = string(line[:col])
	newLine := indent + rest
	newLines := make([]string, len(b.Lines)+1)
	copy(newLines, b.Lines[:row+1])
	newLines[row+1] = newLine
	copy(newLines[row+2:], b.Lines[row+1:])
	b.Lines = newLines
	return row + 1, utf8.RuneCountInString(indent)
}

// MoveLineUp moves line at row up
func (b *Buffer) MoveLineUp(row int) int {
	if row <= 0 {
		return row
	}
	b.snapshot(row, 0)
	b.Modified = true
	b.Lines[row], b.Lines[row-1] = b.Lines[row-1], b.Lines[row]
	return row - 1
}

// MoveLineDown moves line at row down
func (b *Buffer) MoveLineDown(row int) int {
	if row >= len(b.Lines)-1 {
		return row
	}
	b.snapshot(row, 0)
	b.Modified = true
	b.Lines[row], b.Lines[row+1] = b.Lines[row+1], b.Lines[row]
	return row + 1
}

// LineLen returns rune count of line
func (b *Buffer) LineLen(row int) int {
	if row < 0 || row >= len(b.Lines) {
		return 0
	}
	return utf8.RuneCountInString(b.Lines[row])
}

// WordLeft finds start of word to the left of col
func WordLeft(line string, col int) int {
	runes := []rune(line)
	if col > len(runes) {
		col = len(runes)
	}
	i := col - 1
	for i > 0 && runes[i] == ' ' {
		i--
	}
	for i > 0 && runes[i-1] != ' ' {
		i--
	}
	if i < 0 {
		return 0
	}
	return i
}

// WordRight finds end of word to the right of col
func WordRight(line string, col int) int {
	runes := []rune(line)
	i := col
	for i < len(runes) && runes[i] != ' ' {
		i++
	}
	for i < len(runes) && runes[i] == ' ' {
		i++
	}
	return i
}
