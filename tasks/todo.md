# Task list: `stack`

> Companion to [plan.md](./plan.md). Ordered; respect dependencies. Check off when acceptance + checkpoint gate pass.

Legend: **AC** = acceptance criteria · **V** = verification · **Dep** = depends on.

---

## Phase 0 — Scaffold

### [ ] T0 — Project skeleton + cobra root
- Dep: none.
- Build: `go.mod` (module path, Go 1.26); `main.go` → `cmd.Execute()`; `cmd/root.go` with cobra root, global flags `--trunk`, `-v/--verbose`, `--dry-run`; `stack version` subcommand.
- **AC:** binary builds; `stack version` prints a version; `stack --help` lists global flags; unknown command errors non-zero.
- **V:** `go build -o stack . && ./stack version && ./stack --help`.

**→ Checkpoint after T0:** build clean. Commit `chore: scaffold cli`.

---

## Phase 1 — Create

### [ ] T1 — `stack create <name>` (+ minimal gitx & metadata)
- Dep: T0.
- Build: `internal/gitx` methods used here only — `CurrentBranch`, `BranchExists`, `CreateAndCheckout`, `ConfigGet`, `ConfigSet`. `internal/stack` metadata helpers — `SetParent(branch, parent)`, `GetParent(branch)` over `branch.<name>.stackParent`. `cmd/create.go`.
- Behavior: create `<name>` off current branch, checkout, set `stackParent` = previous branch. Refuse if branch exists (exit 1).
- **AC:** in a throwaway git repo, `stack create feat` creates+checks out `feat` and `git config branch.feat.stackParent` returns the prior branch; re-running with an existing name exits 1 with a clear message; `--dry-run` performs no mutation.
- **V:** scripted throwaway repo: `git init` → commit → `stack create feat` → assert checkout + config value.

**→ CP-A:** create works in throwaway repo. Commit `feat: stack create`.

---

## Phase 2 — Read / local management

### [ ] T2 — Stack tree + `stack status`
- Dep: T1.
- Build: `internal/stack/tree.go` — build tree from all branches' `stackParent`; `Trunk()` detection (`origin/HEAD` → `main` → `master`, `--trunk` override); `Ancestors`, `Descendants`, `ChildrenOf`; detect cycles/orphans. gitx additions: `ListBranches`, `AheadBehind(branch, base)`, `SymbolicRefOriginHead`. `cmd/status.go` (aliases `ls`, `log`) prints tree from trunk down with current marker + ahead/behind; PR column shows `-` for now (filled in T5).
- **AC:** unit tests cover tree build, ancestors/descendants, cycle + orphan detection, trunk fallback — all pass with no subprocess. `stack status` in a throwaway 3-branch stack prints the correct tree and marks current branch.
- **V:** `go test ./internal/stack/...`; manual throwaway-repo `stack status`.

### [ ] T3 — Navigation + adopt: `up`/`down`, `track`/`untrack`
- Dep: T2.
- Build: `cmd/nav.go` — `up` checks out child (list choices if multiple children), `down` checks out parent; error clearly at trunk/leaf. `cmd/track.go` — `track [--parent <b>]` sets parent (default trunk), `untrack` removes the config key.
- **AC:** in a 3-branch stack, `up`/`down` move correctly; `up` on a branch with 2 children lists them and exits without moving; `track` adopts an existing branch (config written), `untrack` removes it.
- **V:** manual throwaway-repo walk; `git config --get-regexp 'branch\..*\.stackParent'` reflects track/untrack.

**→ CP-B:** full local stack management, zero network. Review R5 (no subprocess calls outside gitx). Commit `feat: status, navigation, track`.

---

## Phase 3 — Submit to GitHub

### [ ] T4 — `ghx` + `prbody` (size-split of the submit slice, landed first)
- Dep: T0. Not a standalone layer — this is the lower half of the `submit` vertical slice (T4+T5), split out because `prbody` is independently unit-testable.
- Build: `internal/ghx` — `PRView(branch) (PR, found)` parsing `number,state,baseRefName,body,url`; `PRCreate(head, base, title, body, draft)`; `PREditBase(branch, base)`; `PREditBody(branch, body)`. `internal/prbody` — `Render(stack, current) string` nav block between stable markers; `Replace(body, block) string` idempotent insert/replace.
- **AC:** `prbody` unit tests: rendering, inserting into a body with no block, replacing an existing block, idempotency (Replace∘Replace == Replace). `ghx` compiles; functions shell out to `gh` and parse the minimal JSON (covered manually).
- **V:** `go test ./internal/prbody/...`; `go build ./...`.

### [ ] T5 — `stack submit`
- Dep: T2, T4.
- Build: `cmd/submit.go`. Walk current stack bottom-up: `git push --force-with-lease` (confirm unless `--yes`; honor `--dry-run`), create PR if none else update, set PR base = parent branch, rewrite nav block in every PR body. `--draft` for new PRs. Print PR URLs. Fill the PR column in `status`.
- **AC:** against a **real test GitHub repo**: first run opens one PR per branch with correct base and nav block; second run is idempotent (updates, no dup PRs, identical body); `--dry-run` lists intended pushes/edits and makes no network change.
- **AC (confirm gates, spec §6 "ask first"):** force-push prompts without `--yes`; editing an existing PR's **base or body** prompts without `--yes`; both suppressed by a single `--yes`.
- **V:** manual run on a scratch repo; inspect PRs in GitHub UI; re-run to confirm idempotency; run once without `--yes` to see prompts.

**→ CP-C:** submit verified on real repo. Commit `feat: submit linked PRs`.

---

## Phase 4 — Restack

### [ ] T6 — `stack restack` (alias `sync`)
- Dep: T2, T4 (`ghx.PRView` for merge detection).
- Build: `internal/stack/restack.go`:
  - **Merge-sync (spec §1/§2 — do this first).** Detect branches whose bottom PR is merged: `ghx.PRView(branch).state == "merged"`, or commits already contained in trunk. For each merged branch: reparent its children onto trunk (rewrite `stackParent` → trunk) and remove the merged branch's own `stackParent` metadata. **Do not delete the branch** (spec forbids auto-delete) — report it as droppable.
  - **Rebase plan.** `Plan(tree)` returns ordered `rebase --onto` steps after merge-sync (each child onto its rewritten parent, trunk first).
  - gitx additions: `Fetch`, `RebaseOnto(newBase, oldBase, branch)`, `RebaseInProgress`, `RebaseContinue`, `RebaseAbort`, `CommitsContainedIn(branch, base)`.
  - `cmd/restack.go` — fetch trunk, run merge-sync, then execute plan; on conflict stop, print conflicted branch + resume instructions, exit 3; `--continue` resumes; `--abort` aborts.
- **AC (rebase):** unit tests assert the rebase plan (ordered steps) for linear and branching trees — no live rebase. Manual: a clean stack rebases onto an advanced trunk with no conflict; induced conflict stops at the right branch with exit 3, `--continue` finishes after manual resolution; trunk is never force-pushed.
- **AC (merge-sync):** unit test — given a tree where the bottom branch's PR is `merged`, the computed result reparents its child onto trunk and drops the merged branch's metadata. Manual: after merging the bottom PR on GitHub, `stack restack` reparents the child onto trunk, clears stale metadata, leaves the (now droppable) branch undeleted, and `status` shows a consistent tree.
- **AC (confirm gate, spec §6):** a restack that will rewrite history on **more than one branch** prompts before proceeding unless `--yes` is passed.
- **V:** `go test ./internal/stack/...` (plan + merge-sync); manual throwaway-repo clean + conflict scenarios; manual real-repo merge scenario.

**→ CP-D:** clean + conflict rebase verified. Commit `feat: restack`.

---

## Phase 5 — Polish

### [ ] T7 — README, smoke test, quality gate
- Dep: all.
- Build: `README.md` (install, command reference, example stacked-PR loop); `Makefile`/script smoke test (throwaway repo: `create` → `status` asserts metadata); ensure `gofmt -l .` empty and `go vet ./...` clean across the repo.
- **AC:** README documents every command + global flag; smoke test passes; `gofmt -l .` empty; `go vet ./...` clean; `go test ./...` green.
- **V:** run smoke test; run the full gate.

**→ CP-E:** MVP complete. Commit `docs: readme + smoke test`.

---

## Suggested commit checkpoints
T0 → `chore: scaffold` · T1 → `feat: create` · T2–T3 → `feat: status+nav` · T4–T5 → `feat: submit` · T6 → `feat: restack` · T7 → `docs+gate`.
