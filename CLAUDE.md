# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go build -o oops ./cmd/oops   # build the binary
go install ./cmd/oops          # install to $GOPATH/bin
go test ./...                  # run all tests
go test ./internal/rules/ -run TestCdMkdir -v   # run a single test
make build                     # alias for go build
```

## Architecture

`oops` is invoked by a shell hook (printed via `oops --alias <shell>`) after a command fails. The hook records the command string and exit code passively via shell-native hooks — the failed command is **never re-executed**. `OOPS_CMD`, `OOPS_EXIT`, `OOPS_CWD`, and `OOPS_SHELL` are passed to `oops run`. The binary writes only the corrected command to **stdout**; the hook evals it. All user-facing output (TUI, errors) goes to `/dev/tty`.

### Shell hook mechanism

- **zsh**: `add-zsh-hook preexec` captures the command string; `add-zsh-hook precmd` captures the exit code
- **fish**: `fish_postexec` event captures both
- **bash**: `PROMPT_COMMAND` captures exit code and last history entry after each command

### Data flow for `oops run`

1. `command.FromEnv()` — reads `OOPS_CMD`, `OOPS_EXIT`, `OOPS_CWD`, `OOPS_SHELL` into a `Command` struct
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
| 10 | `command_not_found` | exit 127 |
| 30 | `git_branch` | `git checkout/switch` + non-zero exit |
| 30 | `git_push_upstream` | `git push` + non-zero exit + no upstream configured (verified via `git rev-parse @{u}`) |
| 35 | `git_commit_amend` | `git commit` + non-zero exit + nothing staged (verified via `git status --porcelain`) |
| 40 | `cd_mkdir` | `cd` + non-zero exit |
| 40 | `python_venv` | `python`/`python3` + non-zero exit + venv dir present |
| 50 | `typo_flag` | dormant — requires error output to identify the bad flag; `Match()` always returns false |
| 60 | `history_repeat` | catch-all; n-gram + history prefix suggestions |

### Key design notes

- **No command output is captured.** `Command` has no `Output` field. Rules match on exit code, command structure, and secondary git/filesystem checks — never on stderr/stdout from the failed command.
- **`command_not_found` ranking**: BK-tree uses Damerau-Levenshtein (transpositions cost 1, so `gti→git` = distance 1). Scoring is `(1/(1+dist))*0.7 + JW*0.3`, with an extra +0.15 boost for anagrams to prefer transposition fixes over substitutions.
- **Rules that call out to git** (`git_push_upstream`, `git_commit_amend`) do so inside `Match()`. Their `Match()` cannot be unit-tested with fake `Command` structs — only `GetNewCommands()` is tested.
- **`internal/predictor/`** contains standalone algorithms (BK-tree, radix helpers, fuzzy match, ngram, manpage parser) that rules import — they do not implement the `Predictor` interface themselves; that interface is for the `Aggregator` fan-out pattern if needed.
- Config lives at `~/.config/oops/config.toml`; missing file silently uses defaults.
