# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go build -o oops ./cmd/oops   # build the binary
go install ./cmd/oops          # install to $GOPATH/bin
go test ./...                  # run all tests
go test ./internal/rules/ -run TestSudo -v   # run a single test
make build                     # alias for go build
```

## Architecture

`oops` is invoked by a shell hook (printed via `oops --alias <shell>`) after a command fails. The hook re-runs the failed command to capture its output, sets `OOPS_CMD`, `OOPS_OUTPUT`, `OOPS_EXIT`, `OOPS_CWD`, and `OOPS_SHELL` env vars, then calls `oops run`. The binary writes only the corrected command to **stdout**; the hook evals it. All user-facing output (TUI, errors) goes to `/dev/tty`.

### Data flow for `oops run`

1. `command.FromEnv()` — reads OOPS_* env vars into a `Command` struct
2. History is loaded (bash/zsh/fish parsers in `internal/history/`)
3. Three data structures are built from PATH + history:
   - **Radix tree** over PATH executables (`BuildPathTree`) — prefix lookup
   - **Radix tree** over history entries (`BuildHistoryTree`) — frequency+recency scoring
   - **BK-tree** over PATH command names (`NewBKTree`) — bounded edit-distance search
4. Rules are run in priority order (see table below); each returns `[]Candidate{Script, Confidence}`
5. Candidates are sorted by confidence; highest wins (or user picks via bubbletea TUI)
6. Chosen script is printed to stdout

### Rules (priority order)

| Priority | Rule | Trigger |
|----------|------|---------|
| 10 | `command_not_found` | exit 127 / "command not found" |
| 20 | `sudo` | "permission denied", no existing sudo prefix |
| 30 | `git_branch` | `git checkout/switch` + bad branch name |
| 30 | `git_push_upstream` | `git push` + "no upstream branch" |
| 35 | `git_commit_amend` | `git commit` + "nothing to commit" |
| 40 | `cd_mkdir` | `cd` + "no such file or directory" |
| 40 | `python_venv` | ModuleNotFoundError + venv dir present |
| 50 | `typo_flag` | "unknown flag" / "unrecognized option" |
| 60 | `history_repeat` | catch-all; n-gram + history prefix suggestions |

### Key design notes

- **`command_not_found` ranking**: BK-tree search uses Damerau-Levenshtein (transpositions cost 1, so `gti→git` = distance 1). Scoring is `(1/(1+dist))*0.7 + JW*0.3`, with an extra +0.15 boost for anagrams (same chars, different order) to prefer transposition fixes over substitutions.
- **`internal/predictor/`** contains standalone algorithms (BK-tree, radix helpers, fuzzy match, ngram, manpage parser) that rules import — they do not implement the `Predictor` interface themselves; that interface is for the `Aggregator` fan-out pattern if needed.
- Config lives at `~/.config/oops/config.toml`; missing file silently uses defaults.
