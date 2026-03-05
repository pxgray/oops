package predictor

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDamerauLevenshtein(t *testing.T) {
	cases := []struct{ a, b string; want int }{
		{"gti", "git", 1},  // transposition
		{"gti", "gitk", 2}, // transposition + insert
		{"git", "git", 0},
		{"", "git", 3},
		{"abc", "def", 3},
	}
	for _, c := range cases {
		got := levenshtein(c.a, c.b)
		if got != c.want {
			t.Errorf("levenshtein(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestBKTreeFindGit(t *testing.T) {
	bk := NewBKTree()
	dirs := filepath.SplitList(os.Getenv("PATH"))
	for _, dir := range dirs {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() {
				bk.Add(e.Name())
			}
		}
	}

	query := "gti"
	maxDist := MaxEditDist(query)
	t.Logf("query=%q maxDist=%d", query, maxDist)
	matches := bk.Search(query, maxDist)
	t.Logf("BK matches: %v", matches)

	found := false
	for _, m := range matches {
		fmt.Printf("  %q dist=%d\n", m.Word, m.Distance)
		if m.Word == "git" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find 'git' in BK-tree search for 'gti'")
	}
}
