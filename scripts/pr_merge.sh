#!/usr/bin/env bash
# Pass a PR's gate, then merge it with a merge commit. With no CI checks on the PR the gate is the
# local `task ci`. Right after a push GitHub can answer "no checks reported" before CI registers,
# so that answer is retried before falling back to local CI.
set -Eeuo pipefail
shopt -s inherit_errexit

main() {
  local pr=${1:?usage: pr_merge.sh PR_NUMBER}
  local attempts=${PR_MERGE_ATTEMPTS:-3}
  local pause=${PR_MERGE_RETRY_SECONDS:-10}
  local log attempt
  log=$(mktemp)
  # shellcheck disable=SC2064 # expand now: log is local to main
  trap "rm -f '${log}'" EXIT

  for ((attempt = 1; attempt <= attempts; attempt++)); do
    if gh pr checks "${pr}" --watch --fail-fast 2>&1 | tee "${log}"; then
      exec gh pr merge "${pr}" --merge
    fi
    if ! grep -q "no checks reported" "${log}"; then
      exit 1
    fi
    if ((attempt < attempts)); then
      echo "No CI checks yet; retrying in ${pause}s (${attempt}/${attempts})"
      sleep "${pause}"
    fi
  done

  echo "No CI service reported checks; running local task ci as the gate"
  task ci
  exec gh pr merge "${pr}" --merge
}

main "$@"
