package rules

import (
	"testing"

	"github.com/graypatrick/oops/internal/command"
)

func makeCmd(script, output string, exit int) *command.Command {
	return &command.Command{
		Script:   script,
		Output:   output,
		ExitCode: exit,
		Env:      map[string]string{},
	}
}

// --- SudoRule ---

func TestSudoMatch(t *testing.T) {
	r := &SudoRule{}
	if !r.Match(makeCmd("cat /etc/shadow", "cat: /etc/shadow: Permission denied", 1)) {
		t.Error("expected match for permission denied")
	}
	if r.Match(makeCmd("sudo cat /etc/shadow", "Permission denied", 1)) {
		t.Error("should not match when already using sudo")
	}
	if r.Match(makeCmd("ls", "", 0)) {
		t.Error("should not match on success")
	}
}

func TestSudoGetNewCommands(t *testing.T) {
	r := &SudoRule{}
	cmd := makeCmd("cat /etc/shadow", "Permission denied", 1)
	candidates, err := r.GetNewCommands(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	if candidates[0].Script != "sudo cat /etc/shadow" {
		t.Errorf("got %q, want %q", candidates[0].Script, "sudo cat /etc/shadow")
	}
}

// --- GitPushUpstreamRule ---

func TestGitPushUpstreamMatch(t *testing.T) {
	r := &GitPushUpstreamRule{}
	cmd := makeCmd("git push", "fatal: The current branch main has no upstream branch.\nTo push the current branch and set the remote as upstream, use\n\n    git push --set-upstream origin main\n", 128)
	if !r.Match(cmd) {
		t.Error("expected match for no upstream branch")
	}
}

func TestGitPushUpstreamGetNewCommands(t *testing.T) {
	r := &GitPushUpstreamRule{}
	cmd := makeCmd("git push", "fatal: The current branch main has no upstream branch.\nTo push the current branch and set the remote as upstream, use\n\n    git push --set-upstream origin main\n", 128)
	candidates, err := r.GetNewCommands(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	if candidates[0].Script != "git push --set-upstream origin main" {
		t.Errorf("got %q", candidates[0].Script)
	}
}

// --- GitCommitAmendRule ---

func TestGitCommitAmendMatch(t *testing.T) {
	r := &GitCommitAmendRule{}
	cmd := makeCmd("git commit -m 'fix'", "On branch main\nnothing to commit, working tree clean", 1)
	if !r.Match(cmd) {
		t.Error("expected match for nothing to commit")
	}
}

func TestGitCommitAmendGetNewCommands(t *testing.T) {
	r := &GitCommitAmendRule{}
	cmd := makeCmd("git commit -m 'fix'", "nothing to commit", 1)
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
	cmd := makeCmd("cd /tmp/nonexistent", "cd: no such file or directory: /tmp/nonexistent", 1)
	if !r.Match(cmd) {
		t.Error("expected match for cd no such directory")
	}
}

func TestCdMkdirGetNewCommands(t *testing.T) {
	r := &CdMkdirRule{}
	cmd := makeCmd("cd /tmp/newdir", "no such file or directory", 1)
	candidates, err := r.GetNewCommands(cmd)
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
	cases := []struct{ a, b string; want bool }{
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
