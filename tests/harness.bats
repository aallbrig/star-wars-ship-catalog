#!/usr/bin/env bats
# Harness tests: scripts fail loudly on misuse, and every task the repo names exists.

setup() {
  # shellcheck disable=SC2154 # bats sets BATS_TEST_DIRNAME
  cd "${BATS_TEST_DIRNAME}/.." || exit 1
}

@test "dev_session.sh rejects an unknown mode with exit 2" {
  run bash scripts/dev_session.sh bogus
  [[ "${status}" -eq 2 ]]
  [[ "${output}" == *"usage:"* ]]
}

@test "dev_session.sh attach fails when no session exists (isolated tmux server)" {
  local tmpdir
  tmpdir=$(mktemp -d)
  run env -u TMUX TMUX_TMPDIR="${tmpdir}" bash scripts/dev_session.sh attach
  rm -rf "${tmpdir}"
  [[ "${status}" -eq 1 ]]
  [[ "${output}" == *"No developer_town_interview session running"* ]]
}

@test "dev_session.sh stop is a no-op when no session exists" {
  local tmpdir
  tmpdir=$(mktemp -d)
  run env -u TMUX TMUX_TMPDIR="${tmpdir}" bash scripts/dev_session.sh stop
  rm -rf "${tmpdir}"
  [[ "${status}" -eq 0 ]]
}

@test "pr_merge.sh requires a PR number" {
  run bash scripts/pr_merge.sh
  [[ "${status}" -ne 0 ]]
  [[ "${output}" == *"usage: pr_merge.sh PR_NUMBER"* ]]
}

@test "every 'task X' named in tmuxinator, hooks and Taskfile exists" {
  local json defined mentions named missing=()
  json=$(task --list-all --json)
  defined=$(jq -r '.tasks[].name' <<< "${json}")
  mentions=$(grep -rhoE 'task [a-z][a-z0-9:_-]*' .tmuxinator .pre-commit-config.yaml Taskfile.yml scripts)
  named=$(awk '{print $2}' <<< "${mentions}")
  for t in ${named}; do
    grep -qxF "${t}" <<< "${defined}" || missing+=("${t}")
  done
  [[ "${#missing[@]}" -eq 0 ]] || {
    echo "missing tasks: ${missing[*]}"
    false
  }
}

@test "every shell script uses strict mode" {
  local f
  for f in scripts/*.sh; do
    grep -q '^set -Eeuo pipefail$' "${f}" || {
      echo "${f} lacks set -Eeuo pipefail"
      false
    }
    grep -q '^shopt -s inherit_errexit$' "${f}" || {
      echo "${f} lacks inherit_errexit"
      false
    }
  done
}
