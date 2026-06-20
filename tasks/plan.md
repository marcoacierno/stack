# Implementation Plan: `stack`

> Derived from [SPEC.md](../SPEC.md) (Approved). Status: **For review**
> Last updated: 2026-06-20

## Approach

Vertical slices: each task after scaffolding delivers a **working command end-to-end**, not a horizontal layer. `internal/gitx`, `internal/ghx`, and `internal/stack` grow only as the command being built needs them — no big foundation built ahead of demand.

Local-only commands (no GitHub) come first because they're testable in a throwaway repo with zero network and unblock everything else. GitHub-touching commands (`submit`) and history-rewriting commands (`restack`) come last, where they can be verified against a real test repo.

## Dependency graph

```
main.go
  └── cmd/*            (cobra dispatch, flags, presentation)
        ├── internal/stack/tree.go     ──┐
        ├── internal/stack/restack.go ───┤── internal/gitx   (exec git)
        ├── internal/ghx               (exec gh)
        └── internal/prbody            (pure string transforms)
```

Build order respects deps: gitx/ghx/prbody (no deps) are written just-in-time inside the task that first needs them; tree before restack; all cmd after their domain deps.

## Phases, checkpoints, and risks

| Phase | Tasks | Delivers | Checkpoint |
|---|---|---|---|
| 0 — Scaffold | T0 | Buildable binary, `version`, `--help`, global flags | After T0: `go build` + `stack version` run |
| 1 — Create | T1 | `stack create` writes metadata (smoke-test path) | **CP-A**: create works in throwaway repo |
| 2 — Read | T2, T3 | `status`, `up`/`down`, `track`/`untrack` | **CP-B**: full local stack mgmt, no network |
| 3 — Submit | T4, T5 | Linked GitHub PRs, base=parent, nav block | **CP-C**: submit verified on a real test repo |
| 4 — Restack | T6 | Rebase descendants, conflict-safe | **CP-D**: clean + conflict rebase verified |
| 5 — Polish | T7 | README, smoke test, vet/fmt gate | **CP-E**: MVP done |

### Checkpoint rule
At each checkpoint: `go build ./...`, `go test ./...`, `gofmt -l .` (empty), `go vet ./...` all clean, plus the named manual check. Do not start the next phase until the current checkpoint passes. Commit at each checkpoint.

### Risks / watch-items
- **R1 — force-push safety.** `submit`/`restack` rewrite remote/local history. Mitigation: `--force-with-lease` only, confirm unless `--yes`, `--dry-run` at the `gitx` layer. Verify on a throwaway repo before any real one.
- **R2 — restack conflict handling.** Multi-branch rebase can stop mid-way. Mitigation: stop on first conflict, exit code 3, persist enough state for `--continue`; never auto-continue. Unit-test the *plan*, manually test the live rebase.
- **R2b — merged-bottom-PR reparenting (spec §1/§2).** When the bottom PR merges, its commits land in trunk and that branch becomes a degenerate empty node. Restack must detect the merge (gh PR state=`merged` / commits now in trunk), **reparent its child onto trunk** (rewrite `stackParent`), and drop the merged branch's metadata — without deleting the branch (spec forbids auto-delete). Skipping this leaves a stale empty branch in the stack, violating the "consistent state" criterion. This is the subtlest path; it gets its own ACs in T6.
- **R3 — trunk detection.** `origin/HEAD` may be unset on a fresh clone. Mitigation: fallback `main`→`master`, `--trunk` override; surface a clear error if none resolve.
- **R4 — gh JSON shape drift.** Depend on a minimal field set (`number,state,baseRefName,body,url`). Isolate parsing in `ghx`.
- **R5 — gitx as the only subprocess site.** If logic leaks subprocess calls outside gitx/ghx, tests stop being mockable. Review at CP-B.

## Verification strategy per task
Each task lists explicit acceptance criteria + a verification command. "Done" = criteria met AND checkpoint gate clean. Pure logic (tree, prbody, restack-plan) gets unit tests; subprocess-driven paths get a throwaway-repo manual check or the smoke script.
