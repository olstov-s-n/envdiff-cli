// Package envfile parses dotenv-style files and compares their key sets.
package envfile

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Entry is one key/value assignment in source order.
type Entry struct {
	Key   string
	Value string
	Line  int
}

// File is a parsed dotenv file. The last assignment for a key wins.
type File struct {
	Path    string
	Entries []Entry
	values  map[string]Entry
	index   map[string]int
}

// Lookup returns the entry stored for key.
func (f *File) Lookup(key string) (Entry, bool) {
	entry, ok := f.values[key]
	return entry, ok
}

// Parse reads a dotenv stream. Blank lines and comments are skipped, a
// leading export keyword is dropped and quotes are stripped from values.
func Parse(path string, r io.Reader) (*File, error) {
	file := &File{Path: path, values: make(map[string]Entry), index: make(map[string]int)}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		text = strings.TrimSpace(strings.TrimPrefix(text, "export "))
		separator := strings.IndexByte(text, '=')
		if separator <= 0 {
			return nil, fmt.Errorf("%s:%d: expected KEY=VALUE", path, line)
		}
		key := strings.TrimSpace(text[:separator])
		if err := validateKey(key); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		file.set(Entry{Key: key, Value: normalizeValue(text[separator+1:]), Line: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return file, nil
}

func (f *File) set(entry Entry) {
	if position, exists := f.index[entry.Key]; exists {
		f.Entries[position] = entry
	} else {
		f.index[entry.Key] = len(f.Entries)
		f.Entries = append(f.Entries, entry)
	}
	f.values[entry.Key] = entry
}

func normalizeValue(raw string) string {
	value := strings.TrimSpace(raw)
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		return value[1 : len(value)-1]
	}
	if cut := strings.Index(value, " #"); cut >= 0 {
		value = strings.TrimSpace(value[:cut])
	}
	return value
}

func validateKey(key string) error {
	if key == "" {
		return errors.New("empty key")
	}
	for position, char := range key {
		switch {
		case char >= 'A' && char <= 'Z', char >= 'a' && char <= 'z', char == '_':
		case char >= '0' && char <= '9' && position > 0:
		default:
			return fmt.Errorf("invalid character %q in key %q", char, key)
		}
	}
	return nil
}
