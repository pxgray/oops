package predictor

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var flagRe = regexp.MustCompile(`--?[a-zA-Z][a-zA-Z0-9_-]*`)

// ParseFlags runs `<cmd> --help` and extracts valid flags.
func ParseFlags(cmdName string) []string {
	// Try --help first, fall back to man page
	output, err := runHelp(cmdName)
	if err != nil || len(output) == 0 {
		output, _ = runMan(cmdName)
	}
	return extractFlags(output)
}

func runHelp(cmdName string) ([]byte, error) {
	cmd := exec.Command(cmdName, "--help")
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	_ = cmd.Run() // many commands exit non-zero on --help
	return buf.Bytes(), nil
}

func runMan(cmdName string) ([]byte, error) {
	man := exec.Command("man", cmdName)
	col := exec.Command("col", "-bx")
	var buf bytes.Buffer
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	man.Stdout = pw
	col.Stdin = pr
	col.Stdout = &buf
	if err := man.Start(); err != nil {
		pw.Close()
		pr.Close()
		return nil, err
	}
	if err := col.Start(); err != nil {
		pw.Close()
		pr.Close()
		return nil, err
	}
	man.Wait()
	pw.Close()
	col.Wait()
	pr.Close()
	return buf.Bytes(), nil
}

func extractFlags(data []byte) []string {
	seen := make(map[string]bool)
	var flags []string
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		matches := flagRe.FindAllString(line, -1)
		for _, m := range matches {
			if !seen[m] {
				seen[m] = true
				flags = append(flags, m)
			}
		}
	}
	return flags
}

// FuzzyMatchFlag finds the closest valid flag to badFlag.
func FuzzyMatchFlag(badFlag string, validFlags []string) []Suggestion {
	// Normalize: strip leading dashes for comparison
	stripped := strings.TrimLeft(badFlag, "-")
	candidates := make([]string, len(validFlags))
	copy(candidates, validFlags)
	return FuzzyMatch(stripped, candidates, 3)
}
