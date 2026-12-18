package envfile

import (
	"strings"
	"testing"
)

func mustParse(t *testing.T, body string) *File {
	t.Helper()
	file, err := Parse("test.env", strings.NewReader(body))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	return file
}

func TestCompareReportsEachStatus(t *testing.T) {
	left := mustParse(t, "KEEP=same\nGONE=old\nSHIFT=left\n")
	right := mustParse(t, "KEEP=same\nSHIFT=right\nNEW=fresh\n")
	result := Compare(left, right)
	want := []Change{
		{Key: "GONE", Status: Removed, Left: "old"},
		{Key: "NEW", Status: Added, Right: "fresh"},
		{Key: "SHIFT", Status: Changed, Left: "left", Right: "right"},
	}
	if len(result.Changes) != len(want) {
		t.Fatalf("expected %d changes, got %d", len(want), len(result.Changes))
	}
	for index, change := range result.Changes {
		if change != want[index] {
			t.Errorf("change %d: got %+v, want %+v", index, change, want[index])
		}
	}
}

func TestCompareCounts(t *testing.T) {
	result := Compare(mustParse(t, "A=1\nB=2\n"), mustParse(t, "B=3\nC=4\n"))
	counts := result.Counts()
	if counts[Added] != 1 || counts[Removed] != 1 || counts[Changed] != 1 {
		t.Fatalf("unexpected counts: %v", counts)
	}
}
