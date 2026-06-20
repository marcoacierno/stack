# SPEC: `stack` — a CLI for stacked GitHub PRs

> Status: **Approved**
> Last updated: 2026-06-20

---

## 1. Objective

### Problem
Stacked pull requests (a chain of small, dependent branches/PRs reviewed independently) are painful with raw `git` + GitHub. You must manually track which branch is based on which, manually rebase descendants after a parent changes, manually set each PR's base branch, and manually keep the chain consistent after merges. This friction pushes people toward one giant PR.

### Goal
A small, fast Go CLI named `stack` that makes the common stacked-PR loop a one-liner: create a stacked branch, push the whole stack as linked GitHub PRs, restack after rebases/merges, and navigate the chain.

### Target user
A single developer (the author) using **GitHub as the only git provider**. Personal tool — optimize for speed of building and the happy path, not for every edge case or wide compatibility.

### Success criteria
- Creating a branch stacked on the current one and recording the relationship is a single command.
- One command pushes every branch in the current stack and opens/updates a GitHub PR per branch, with each PR's **base set to its parent branch** and a **stack-navigation block** in the body.
- After amending/rebasing a branch or merging the bottom PR, one command rebases all descendants back into a consistent state.
- The stack tree and each branch's PR status are viewable at a glance.
- Tool relies on the user's existing `gh` auth — no separate token setup.

### Non-goals (MVP)
- Non-GitHub providers (GitLab, Bitbucket).
- A TUI / interactive UI (plain text output only).
- Multi-user / team config sync, web dashboard, or server component.
- Auto-merge queues, CI orchestration, or conflict auto-resolution.
- Windows-specific testing (developed/tested on Linux/macOS).

---

## 2. Commands

Binary: `stack`. Backed by `gh` (GitHub) and `git`, both invoked as subprocesses.

### Metadata model
- Each managed branch stores its parent in git config: `branch.<name>.stackParent = <parent-branch>`.
- The **trunk** (e.g. `main`) is the root and has no `stackParent`.
- The stack of a branch = walk `stackParent` up to trunk; descendants = branches whose parent chain includes it.
- PR numbers are **not** stored; queried live via `gh pr view <branch> --json`.

### MVP command set

| Command | Behavior |
|---|---|
| `stack create <name>` | Create branch `<name>` off the current branch, check it out, set `stackParent` to the previous current branch. Refuses if a branch named `<name>` exists. |
| `stack submit` | For each branch in the current stack from the bottom up: push to `origin` (with lease), create the PR if missing else update it, set the PR base to the branch's parent, and rewrite the stack-navigation block in every PR body. Prints PR URLs. `--draft` opens new PRs as drafts. |
| `stack restack` (alias `sync`) | `git fetch` trunk, rebase the stack onto the updated trunk, then rebase each descendant onto its (possibly rewritten) parent via `git rebase --onto`. On conflict: stop, print the conflicted branch and resume instructions (`stack restack --continue`). |
| `stack status` (alias `ls`, `log`) | Print the stack as a tree from trunk down: branch name, ahead/behind vs parent, PR number + state (open/draft/merged/none) when available. Marks the current branch. |
| `stack up` / `stack down` | Checkout the child / parent of the current branch within the stack. `up` lists choices if a branch has multiple children. |

### Supporting commands

| Command | Behavior |
|---|---|
| `stack track [--parent <branch>]` | Adopt the current (already-existing) branch into a stack by recording its parent (defaults to trunk). |
| `stack untrack` | Remove stack metadata for the current branch (does not delete the branch). |
| `stack version` | Print version. |
| `stack --help` / `stack <cmd> --help` | Usage. |

### Global flags
- `--trunk <branch>`: override trunk detection (default: derived from `origin/HEAD`, fallback `main` then `master`).
- `-v/--verbose`: echo the underlying `git`/`gh` commands.
- `--dry-run`: print the actions (pushes, PR edits, rebases) without executing.

### Exit codes
- `0` success · `1` user/usage error (bad args, branch exists) · `2` external failure (`git`/`gh` non-zero) · `3` restack conflict needing manual resolution.

---

## 3. Project structure

Standard small-Go-CLI layout. Cobra for command dispatch.

```
stack/
├── go.mod                 # module github.com/<you>/stack, Go 1.26
├── main.go                # thin entrypoint -> cmd.Execute()
├── SPEC.md
├── README.md
├── cmd/                   # one file per command, cobra wiring + flag parsing
│   ├── root.go            # root cmd, global flags, version
│   ├── create.go
│   ├── submit.go
│   ├── restack.go
│   ├── status.go
│   ├── nav.go             # up/down
│   └── track.go           # track/untrack
└── internal/
    ├── gitx/              # thin wrapper over `git` subprocess
    │   └── git.go
    ├── ghx/               # thin wrapper over `gh` subprocess (PR create/view/edit)
    │   └── gh.go
    ├── stack/             # core domain: build the tree, walk parents/children
    │   ├── tree.go        # Branch, Stack, metadata read/write via git config
    │   └── restack.go     # rebase-onto orchestration + conflict state
    └── prbody/            # render/replace the stack-navigation block in PR bodies
        └── prbody.go
```

Rules:
- `cmd/` does parsing + presentation only; all logic lives in `internal/`.
- `internal/gitx` and `internal/ghx` are the **only** places that exec subprocesses. Everything else calls them. This keeps external calls mockable.

---

## 4. Code style

- **Go standard:** formatted with `gofmt`, vetted with `go vet`; idiomatic Go (small packages, errors as values, no panics in normal flow).
- **Errors:** wrap with context using `fmt.Errorf("...: %w", err)`. Surface the underlying `git`/`gh` stderr to the user verbatim — never swallow it.
- **External commands:** built and run only via `gitx`/`ghx`. Capture stdout/stderr; respect `--dry-run` and `--verbose` at that layer.
- **No clever abstractions:** boring, obvious code. If a staff engineer would say "why didn't you just…", do the just.
- **Output:** human-readable plain text to stdout; diagnostics/prompts to stderr. Keep it greppable. Color optional, off when not a TTY.
- **Dependencies:** keep minimal. Allowed: `cobra` (CLI). Prefer the standard library otherwise; no PR/JSON parsing libs beyond `encoding/json`.
- **Naming:** commands are verbs (`create`, `submit`); package names short and lowercase (`gitx`, `ghx`, `stack`).

---

## 5. Testing strategy

Lean, matching a personal tool — cover the logic that is easy to get wrong, skip ceremony.

- **Unit tests (primary):**
  - `internal/stack/tree.go`: building the tree from a set of `stackParent` values, finding ancestors/descendants, detecting cycles/orphans. Pure logic, no subprocess.
  - `internal/prbody`: inserting, finding, and replacing the stack-navigation block in a PR body (idempotent — submitting twice yields the same body).
  - `internal/stack/restack.go`: the planned sequence of `rebase --onto` steps for a given tree (assert the plan, not the live rebase).
- **Subprocess boundary:** `gitx`/`ghx` defined behind small interfaces so domain tests inject fakes; the real implementations are thin enough to be left to manual testing.
- **One smoke test:** a script (`testdata`/Makefile target) that, against a throwaway local git repo, runs `create` → `status` and asserts metadata is written. `submit`/PR paths verified manually against a real GitHub repo (no live-API tests in CI for a personal tool).
- **Run:** `go test ./...` must pass before any commit. `gofmt -l` clean and `go vet ./...` clean are part of "done".

---

## 6. Boundaries

### Always do
- Use the user's existing `gh` auth; never prompt for or store GitHub tokens.
- Push with `--force-with-lease` (never bare `--force`) when updating rewritten branches.
- Read/write stack metadata only under `branch.<name>.stackParent` git config keys.
- Show the user what will happen on destructive/remote actions; honor `--dry-run`.
- Surface raw `git`/`gh` errors; stop on the first failure rather than half-applying a stack.

### Ask first (confirm before doing)
- Force-pushing (`--force-with-lease`) any branch during `submit`/`restack` — confirm unless `--yes` is passed.
- Editing an existing PR's base branch or body.
- Operating on a branch that has no recorded `stackParent` (offer `stack track`).
- Any rebase that will rewrite history on more than one branch.

### Never do
- Never run on a provider other than GitHub.
- Never `git push --force` without lease; never force-push trunk.
- Never delete branches, close/merge PRs, or modify trunk automatically.
- Never store credentials or call the GitHub API directly bypassing `gh`.
- Never continue a multi-branch restack past a conflict — stop and hand control back.
- Never modify files outside the repo or touch unrelated git config keys.

---

## Resolved decisions
1. ✅ Go version — **1.26.4** installed; spec targets Go 1.26.
2. ✅ Binary name — **`stack`**.
3. ✅ Metadata — **git config** (`branch.<name>.stackParent`).
4. ✅ Dependency — **`cobra`** allowed as the one external dep.
5. ✅ MVP UX optimizes **linear** stacks; model still supports branching (multiple children).
