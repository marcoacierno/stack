# stack

A small CLI for working with **stacked GitHub pull requests** — chains of small,
dependent branches each reviewed as its own PR. `stack` removes the manual
bookkeeping: it tracks parent/child relationships, opens a linked PR per branch
with the right base, rewrites a navigation block into each PR body, and rebases
the whole chain back into a consistent state after you amend, rebase, or merge.

Built for a single developer using GitHub as the only git provider. It shells out
to `git` and the [`gh` CLI](https://cli.github.com/), so it reuses your existing
`gh` authentication — no tokens to configure.

## Requirements

- `git`
- `gh` (authenticated: `gh auth status`)
- Go 1.26+ (to build)

## Install

```sh
make install
```

This builds `stack` (stamping the version from `git describe`) and installs it to
`~/.local/bin/stack`, which is on your PATH — so `stack` works from any directory.
Install elsewhere with `make install BINDIR=/somewhere/on/PATH`, and remove it
with `make uninstall`. If the install dir isn't on your PATH, the command prints a
note telling you to add it.

## How it works

Each managed branch records its parent in git config as
`branch.<name>.stackParent`. The trunk (`main`/`master`) is the root. The stack
is reconstructed by walking parents; PR numbers are queried live from `gh`, never
stored. Metadata lives entirely in your repo's git config and travels with it.

## Quick start

```sh
# start a stack off main
stack create api-types         # branch #1
#  ...edit, commit...
stack create api-endpoints     # branch #2, stacked on api-types
#  ...edit, commit...
stack create api-docs          # branch #3, stacked on api-endpoints
#  ...edit, commit...

stack status                   # see the tree
stack submit                   # push all three, open a linked PR per branch

# a reviewer asks for changes on branch #1:
stack down                     # hop down to api-endpoints
stack down                     # ...to api-types
#  ...amend / add commits...
stack restack                  # rebase #2 and #3 back on top
stack submit                   # update the PRs

# after the bottom PR merges:
stack restack                  # reparents the next branch onto main, drops the merged one
```

## Commands

| Command | Description |
|---|---|
| `stack create <name>` | Create `<name>` stacked on the current branch and check it out. |
| `stack submit` | Push every branch in the current stack and open/update a GitHub PR per branch (base = parent), writing a stack-nav block into each body. |
| `stack restack` (alias `sync`) | Fetch trunk, rebase the stack onto it, reparent branches whose PR has merged, and drop merged branches' metadata. |
| `stack status` (alias `ls`, `log`) | Print the stack tree from trunk down, marking the current branch and ahead/behind counts. |
| `stack up [child]` | Check out the child branch (lists choices when there are several; pass one to pick). |
| `stack down` | Check out the parent branch. |
| `stack track [--parent <b>]` | Adopt the current branch into a stack (default parent: trunk). |
| `stack untrack` | Remove stack metadata from the current branch. |
| `stack version` | Print the version. |

### Flags

Global (any command):

| Flag | Description |
|---|---|
| `--trunk <branch>` | Override trunk detection (default: `origin/HEAD`, then `main`/`master`). |
| `-v`, `--verbose` | Echo the underlying `git`/`gh` commands. |
| `--dry-run` | Print what would happen without making changes. |

Command-specific:

| Command | Flag | Description |
|---|---|---|
| `submit` | `--draft` | Open new PRs as drafts. |
| `submit` | `--yes` | Skip the confirmation for force-pushes and PR edits. |
| `restack` | `--yes` | Skip the confirmation when rewriting more than one branch. |
| `restack` | `--continue` | Resume after resolving a rebase conflict. |
| `restack` | `--abort` | Abort an in-progress restack. |
| `status` | `--pr` | Fetch each branch's PR number/state from `gh` (network). |

## Safety

- Pushes use `--force-with-lease`, never a bare `--force`; trunk is never force-pushed.
- `submit` and `restack` ask before force-pushing, editing existing PRs, or
  rewriting more than one branch — pass `--yes` to skip, or `--dry-run` to preview.
- A restack that hits a conflict stops, leaves the rebase in place, and exits
  with code `3`; resolve and run `stack restack --continue` (or `--abort`).
- Branches are never deleted automatically; a merged branch is reported as safe
  to delete, and you delete it yourself.

## Exit codes

`0` success · `1` usage/user error · `2` external `git`/`gh` failure · `3`
restack stopped on conflicts.

## Development

```sh
make build    # compile ./stack
make test     # go test ./...
make check    # gofmt check + go vet + tests
make smoke    # end-to-end metadata smoke test in a throwaway repo
```
