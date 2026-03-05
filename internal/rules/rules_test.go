package rules

import (
	"testing"

	"github.com/graypatrick/oops/internal/command"
)

func makeCmd(script string, exit int) *command.Command {
	return &command.Command{
		Script:   script,
		ExitCode: exit,
		Env:      map[string]string{},
	}
}

// --- GitPushUpstreamRule ---
// Match() calls `git rev-parse @{u}` against the real repo so it cannot be
// unit-tested with fake command structs; only GetNewCommands is tested here.

func TestGitPushUpstreamGetNewCommands(t *testing.T) {
	r := &GitPushUpstreamRule{}
	cmd := makeCmd("git push", 128)
	candidates, err := r.GetNewCommands(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	if candidates[0].Script != "git push --set-upstream origin HEAD" {
		t.Errorf("got %q", candidates[0].Script)
	}
}

// --- GitCommitAmendRule ---
// Match() calls `git status --porcelain` against the real repo so it cannot be
// unit-tested with fake command structs; only GetNewCommands is tested here.

func TestGitCommitAmendGetNewCommands(t *testing.T) {
	r := &GitCommitAmendRule{}
	cmd := makeCmd("git commit -m 'fix'", 1)
	candidates, err := r.GetNewCommands(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	want := "git commit -m 'fix' --amend"
	if candidates[0].Script != want {
		t.Errorf("got %q, want %q", candidates[0].Script, want)
	}
}

// --- CdMkdirRule ---

func TestCdMkdirMatch(t *testing.T) {
	r := &CdMkdirRule{}
	if !r.Match(makeCmd("cd /tmp/nonexistent", 1)) {
		t.Error("expected match for cd with non-zero exit")
	}
	if r.Match(makeCmd("cd /tmp", 0)) {
		t.Error("should not match on success")
	}
}

func TestCdMkdirGetNewCommands(t *testing.T) {
	r := &CdMkdirRule{}
	candidates, err := r.GetNewCommands(makeCmd("cd /tmp/newdir", 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	want := "mkdir -p /tmp/newdir && cd /tmp/newdir"
	if candidates[0].Script != want {
		t.Errorf("got %q, want %q", candidates[0].Script, want)
	}
}

// --- isAnagram ---

func TestIsAnagram(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"gti", "git", true},
		{"git", "gti", true},
		{"git", "gtf", false},
		{"abc", "bca", true},
		{"abc", "abcd", false},
	}
	for _, c := range cases {
		got := isAnagram(c.a, c.b)
		if got != c.want {
			t.Errorf("isAnagram(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
