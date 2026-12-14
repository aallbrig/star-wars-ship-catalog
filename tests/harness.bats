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

@test "every 'task X' named in docs, tmuxinator, hooks and Taskfile exists" {
  local json defined mentions named missing=()
  json=$(task --list-all --json)
  defined=$(jq -r '.tasks[].name' <<< "${json}")
  # A preceding space, quote, backtick or line start: "go-task golangci-lint" is not a task.
  mentions=$(grep -rhoE '(^|[[:space:]"`(])task [a-z][a-z0-9:_-]*' .tmuxinator .pre-commit-config.yaml Taskfile.yml scripts README.md docs/adr CLAUDE.md)
  named=$(sed -E 's/.*task ([a-z][a-z0-9:_-]*)$/\1/' <<< "${mentions}")
  for t in ${named}; do
    grep -qxF "${t}" <<< "${defined}" || missing+=("${t}")
  done
  [[ "${#missing[@]}" -eq 0 ]] || {
    echo "missing tasks: ${missing[*]}"
    false
  }
}

@test "every shell script uses strict mode (bash: -Eeuo pipefail; POSIX sh: -eu)" {
  local f shebang
  for f in scripts/*.sh; do
    read -r shebang < "${f}"
    if [[ "${shebang}" == "#!/bin/sh" ]]; then
      grep -q '^set -eu$' "${f}" || {
        echo "${f} lacks set -eu"
        false
      }
      continue
    fi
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

@test "doctor reports both tiers and passes the run tier on this machine" {
  run task doctor
  [[ "${status}" -eq 0 ]]
  [[ "${output}" == *"To run the app"* ]]
  [[ "${output}" == *"To develop"* ]]
}

@test "doctor fails and names the tool when a run-tier tool is missing" {
  local bin task_bin
  bin=$(mktemp -d)
  task_bin=$(command -v task)
  ln -s "${task_bin}" "${bin}/task"
  run env PATH="${bin}" "${bin}/task" doctor
  rm -rf "${bin}"
  [[ "${status}" -ne 0 ]]
  [[ "${output}" == *"MISSING  docker"* ]]
}

@test "the OpenAPI lint rejects a document missing info.version" {
  local doc
  doc=$(mktemp --suffix=.yaml)
  printf 'openapi: 3.0.3\ninfo: {title: x}\npaths: {}\n' > "${doc}"
  run npx --no-install redocly lint "${doc}"
  rm -f "${doc}"
  [[ "${status}" -ne 0 ]]
}

@test "secrets.sh writes fresh sign-in secrets once and keeps them after" {
  local dir
  dir=$(mktemp -d)
  run scripts/secrets.sh "${dir}/.env"
  [[ "${status}" -eq 0 ]]
  grep -Eq '^OAUTH2_CLIENT_SECRET=[0-9a-f]{48}$' "${dir}/.env"
  grep -Eq '^OAUTH2_PROXY_COOKIE_SECRET=[0-9a-f]{32}$' "${dir}/.env"
  local mode first again
  mode=$(stat -c %a "${dir}/.env")
  [[ "${mode}" == "600" ]]
  first=$(< "${dir}/.env")
  run scripts/secrets.sh "${dir}/.env"
  again=$(< "${dir}/.env")
  [[ "${again}" == "${first}" ]]
  rm -rf "${dir}"
}

@test "the gateway's CSP allows the Dex login page's inline script by its current hash" {
  local hash
  hash=$(python3 -c '
import base64, hashlib, re, sys
page = open("deploy/dex/templates/password.html").read()
script = re.search(r"<script[^>]*>(.*?)</script>", page, re.S).group(1)
print(base64.b64encode(hashlib.sha256(script.encode()).digest()).decode())')
  grep -q "'sha256-${hash}'" deploy/gateway/nginx.conf
}
