#!/usr/bin/env bash
# pre-push.sh – git pre-push hook: runs the scoped gate before a push to main
#
# Usage:
#   make hooks    # links .git/hooks/pre-push to this file
#   PROTECTED="refs/heads/trunk" git push    # the refs that take the gate, as globs
#
# What it does:
#   1. Reads the pushed lines. Only a line that updates a PROTECTED ref takes the gate;
#      a branch, a tag or a delete pushes at once, and CI checks it.
#   2. Skips the gate for a commit `make check` stamped green on a clean tree.
#   3. Clears the repository variables git exports to hooks. From a linked worktree
#      GIT_DIR is set, and a test's `git -C <tmp> init` would act on this repo.
#   4. Runs `make check`; a failing gate aborts the push. Its scope, the diff from the
#      merge-base with origin/main, covers the unpushed commits and the dirty tree.
set -euo pipefail

PROTECTED="${PROTECTED:-refs/heads/main}"

read -ra patterns <<<"$PROTECTED"
stamp="$(cat "$(git rev-parse --git-path check-stamp)" 2>/dev/null || true)"
gate=0
while read -r _ local_sha remote_ref _; do
  [[ "$local_sha" =~ ^0+$ || "$local_sha" == "$stamp" ]] && continue
  for pattern in "${patterns[@]}"; do
    # shellcheck disable=SC2053 # the pattern is a glob on purpose
    [[ "$remote_ref" == $pattern ]] && gate=1
  done
done
[[ "$gate" == 1 ]] || exit 0

mapfile -t repo_vars < <(git rev-parse --local-env-vars)
unset "${repo_vars[@]}"
exec make check
