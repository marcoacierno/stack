#!/usr/bin/env bash
# End-to-end smoke test: build the binary, then in a throwaway git repo run
# create -> status and assert the stack metadata is written correctly. No network.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
bin="$(mktemp -d)/stack"
go build -o "$bin" "$root"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"

export GIT_AUTHOR_NAME=smoke GIT_AUTHOR_EMAIL=smoke@example.com
export GIT_COMMITTER_NAME=smoke GIT_COMMITTER_EMAIL=smoke@example.com

git init -q -b main
git commit -q --allow-empty -m init

"$bin" create feat-a >/dev/null
"$bin" create feat-b >/dev/null

fail() { echo "SMOKE FAIL: $1" >&2; exit 1; }

# Current branch must be the last one created.
[ "$(git rev-parse --abbrev-ref HEAD)" = "feat-b" ] || fail "current branch is not feat-b"

# Parent metadata must be recorded.
[ "$(git config --get branch.feat-a.stackParent)" = "main" ]   || fail "feat-a parent != main"
[ "$(git config --get branch.feat-b.stackParent)" = "feat-a" ] || fail "feat-b parent != feat-a"

# status must render the whole tree and mark the current branch.
out="$("$bin" status)"
for needle in main feat-a feat-b; do
  echo "$out" | grep -q "$needle" || fail "status missing $needle"
done
echo "$out" | grep -q "^\* .*feat-b" || fail "status does not mark feat-b as current"

echo "SMOKE OK"
