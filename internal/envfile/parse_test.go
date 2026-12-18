package envfile

import (
	"strings"
	"testing"
)

func parseString(t *testing.T, body string) *File {
	t.Helper()
	file, err := Parse("test.env", strings.NewReader(body))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	return file
}

func TestParseSkipsCommentsAndBlanks(t *testing.T) {
	file := parseString(t, "# comment\n\nAPI_URL=https://api.internal\n")
	if len(file.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(file.Entries))
	}
	if entry, _ := file.Lookup("API_URL"); entry.Value != "https://api.internal" {
		t.Errorf("unexpected value %q", entry.Value)
	}
}

func TestParseHandlesExportAndQuotes(t *testing.T) {
	file := parseString(t, "export GREETING=\"hello world\"\nSINGLE='raw value'\nPLAIN=value # trailing note\n")
	want := map[string]string{"GREETING": "hello world", "SINGLE": "raw value", "PLAIN": "value"}
	for key, expected := range want {
		entry, ok := file.Lookup(key)
		if !ok {
			t.Fatalf("missing key %s", key)
		}
		if entry.Value != expected {
			t.Errorf("%s: got %q, want %q", key, entry.Value, expected)
		}
	}
}

func TestParseLastAssignmentWins(t *testing.T) {
	file := parseString(t, "MODE=first\nMODE=second\n")
	if len(file.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(file.Entries))
	}
	if entry, _ := file.Lookup("MODE"); entry.Value != "second" {
		t.Errorf("got %q, want second", entry.Value)
	}
}

func TestParseRejectsBadLines(t *testing.T) {
	if _, err := Parse("test.env", strings.NewReader("NO_SEPARATOR\n")); err == nil {
		t.Error("expected an error for a line without a separator")
	}
	if _, err := Parse("test.env", strings.NewReader("1BAD=value\n")); err == nil {
		t.Error("expected an error for a key starting with a digit")
	}
}
