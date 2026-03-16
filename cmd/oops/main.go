package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/graypatrick/oops/internal/command"
	"github.com/graypatrick/oops/internal/config"
	"github.com/graypatrick/oops/internal/history"
	"github.com/graypatrick/oops/internal/predictor"
	"github.com/graypatrick/oops/internal/rules"
	"github.com/graypatrick/oops/internal/shell"
	"github.com/graypatrick/oops/internal/ui"
)

func main() {
	root := &cobra.Command{
		Use:          "oops",
		Short:        "Fix your last failed command",
		SilenceUsage: true,
	}

	// oops run
	runCmd := &cobra.Command{
		Use:   "run",
		Short: "Analyze and fix the last failed command (called by shell hook)",
		RunE:  runFix,
	}

	// oops --alias <shell>
	var aliasShell string
	aliasCmd := &cobra.Command{
		Use:   "alias",
		Short: "Print shell integration function",
		RunE: func(_ *cobra.Command, _ []string) error {
			return printAlias(aliasShell)
		},
	}
	aliasCmd.Flags().StringVarP(&aliasShell, "shell", "s", "", "shell name (bash/zsh/fish)")
	// Support oops --alias bash as a flag on root too
	root.Flags().StringVar(&aliasShell, "alias", "", "Print shell integration for named shell")
	root.RunE = func(cmd *cobra.Command, args []string) error {
		if aliasShell != "" {
			return printAlias(aliasShell)
		}
		return cmd.Help()
	}

	// oops rules
	rulesCmd := &cobra.Command{
		Use:   "rules",
		Short: "List all rules and their status",
		RunE:  listRules,
	}

	// oops config
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Show config file path and contents",
		RunE:  showConfig,
	}

	root.AddCommand(runCmd, aliasCmd, rulesCmd, configCmd)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func printAlias(shellName string) error {
	if shellName == "" {
		shellName = shell.Detect()
	}
	sh := shell.Get(shellName)
	if sh == nil {
		return fmt.Errorf("unsupported shell: %s (supported: bash, zsh, fish)", shellName)
	}
	fmt.Println(sh.Alias())
	return nil
}

func runFix(_ *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		ui.PrintError("config: " + err.Error())
		cfg = config.Default()
	}

	cmd := command.FromEnv()
	if cmd.Script == "" {
		ui.PrintError("OOPS_CMD is not set — run via shell hook")
		return fmt.Errorf("OOPS_CMD not set")
	}

	// Load history
	entries := loadHistory(cfg.Predictor.HistoryLimit, cmd.Shell)

	// Build data structures
	pathEnv := cmd.Env["PATH"]
	if pathEnv == "" {
		pathEnv = os.Getenv("PATH")
	}

	pathTree, err := predictor.BuildPathTree(pathEnv)
	if err != nil {
		pathTree, _ = predictor.BuildPathTree(os.Getenv("PATH"))
	}

	histTree := predictor.BuildHistoryTree(entries)
	ngram := predictor.BuildNgramModel(entries)

	// Build BK-tree from path commands
	bkTree := predictor.NewBKTree()
	for _, name := range predictor.AllPathCommands(pathTree) {
		bkTree.Add(name)
	}

	// Build rule registry
	reg := rules.NewRegistry(cfg.Rules.Disabled)
	reg.Register(rules.NewCommandNotFoundRule(pathTree, bkTree, histTree))
	reg.Register(&rules.GitBranchRule{})
	reg.Register(&rules.GitPushUpstreamRule{})
	reg.Register(&rules.GitCommitAmendRule{})
	reg.Register(&rules.CdMkdirRule{})
	reg.Register(&rules.PythonVenvRule{})
	reg.Register(&rules.TypoFlagRule{})
	reg.Register(rules.NewHistoryRepeatRule(histTree, ngram))

	// Collect candidates from matching rules
	var candidates []rules.Candidate
	for _, rule := range reg.SortedRules() {
		if !rule.Match(cmd) {
			continue
		}
		got, err := rule.GetNewCommands(cmd)
		if err != nil {
			continue
		}
		candidates = append(candidates, got...)
	}

	// Remove suggestions identical to the failed command, or that suggest oops itself
	filtered := candidates[:0]
	for _, c := range candidates {
		fields := strings.Fields(c.Script)
		if c.Script != cmd.Script && (len(fields) == 0 || fields[0] != "oops") {
			filtered = append(filtered, c)
		}
	}
	candidates = filtered

	if len(candidates) == 0 {
		ui.PrintError("no fix found for: " + cmd.Script)
		return fmt.Errorf("no fix found")
	}

	// Sort by confidence descending
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Confidence > candidates[j].Confidence
	})

	// Limit
	limit := cfg.Predictor.MaxSuggestions
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	// Select
	var chosen *rules.Candidate
	if cfg.UI.Interactive && len(candidates) > 1 {
		chosen, err = ui.Select(candidates)
		// Fall back to best candidate if selector unavailable or cancelled
		if chosen == nil {
			if err != nil {
				// Selector failed (no tty) — pick best silently
				chosen = &candidates[0]
			} else {
				// User quit selector
				return nil
			}
		}
	} else {
		chosen = &candidates[0]
	}

	// Output the fix to stdout (shell alias evals it)
	fmt.Println(chosen.Script)
	return nil
}

func listRules(_ *cobra.Command, _ []string) error {
	cfg, _ := config.Load()
	allRules := []struct {
		name     string
		priority int
	}{
		{"command_not_found", 10},
		{"git_branch", 30},
		{"git_push_upstream", 30},
		{"git_commit_amend", 35},
		{"cd_mkdir", 40},
		{"python_venv", 40},
		{"typo_flag", 50},
		{"history_repeat", 60},
	}
	fmt.Printf("%-25s %-10s %s\n", "RULE", "PRIORITY", "STATUS")
	fmt.Println(fmt.Sprintf("%s", "─────────────────────────────────────────"))
	for _, r := range allRules {
		status := "enabled"
		if cfg.IsRuleDisabled(r.name) {
			status = "disabled"
		}
		fmt.Printf("%-25s %-10d %s\n", r.name, r.priority, status)
	}
	return nil
}

func showConfig(_ *cobra.Command, _ []string) error {
	p := config.Path()
	fmt.Println("Config file:", p)
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("(no config file — using defaults)")
			return nil
		}
		return err
	}
	fmt.Println(string(data))
	return nil
}

func loadHistory(limit int, shellName string) []history.Entry {
	var providers []history.History
	switch shellName {
	case "bash":
		providers = []history.History{history.NewBashHistory()}
	case "zsh":
		providers = []history.History{history.NewZshHistory()}
	case "fish":
		providers = []history.History{history.NewFishHistory()}
	default:
		providers = []history.History{
			history.NewBashHistory(),
			history.NewZshHistory(),
			history.NewFishHistory(),
		}
	}
	var entries []history.Entry
	for _, p := range providers {
		got, err := p.Entries(limit)
		if err == nil {
			entries = append(entries, got...)
		}
	}
	if len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	return entries
}
