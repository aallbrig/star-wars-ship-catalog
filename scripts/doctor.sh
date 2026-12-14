#!/bin/sh
# Report what this machine is missing to run or develop the project.
# Sourced by `task doctor` through Task's built-in shell, so it runs the same on Linux, macOS and
# Windows without bash: keep it POSIX and use only builtins plus the tools it checks.
# Env: DOCTOR_OS (Task's {{OS}}), DOCTOR_STRICT=1 to fail on missing development tools too.
set -eu

doctor_os=${DOCTOR_OS:-unknown}
doctor_missing_run=0
doctor_missing_dev=0

doctor_hint() {
  case "${doctor_os}" in
    darwin) printf '      install: brew install %s\n' "$1" ;;
    windows) printf '      install: winget install %s\n' "$2" ;;
    *) printf '      install: %s\n' "$3" ;;
  esac
}

# doctor_need TIER TOOL BREW WINGET OTHER
doctor_need() {
  if command -v "$2" > /dev/null 2>&1; then
    printf '  ok       %s\n' "$2"
    return 0
  fi
  printf '  MISSING  %s\n' "$2"
  doctor_hint "$3" "$4" "$5"
  if [ "$1" = run ]; then
    doctor_missing_run=$((doctor_missing_run + 1))
  else
    doctor_missing_dev=$((doctor_missing_dev + 1))
  fi
}

printf 'To run the app (docker compose up):\n'
doctor_need run docker "--cask docker" "Docker.DockerDesktop" "https://docs.docker.com/engine/install/"
doctor_need run "task" go-task "Task.Task" "https://taskfile.dev/installation/"
if command -v docker > /dev/null 2>&1; then
  if docker compose version > /dev/null 2>&1; then
    printf '  ok       docker compose\n'
  else
    printf '  MISSING  docker compose (v2 plugin)\n'
    doctor_missing_run=$((doctor_missing_run + 1))
  fi
  if docker info > /dev/null 2>&1; then
    printf '  ok       docker daemon reachable\n'
  else
    printf '  MISSING  docker daemon reachable (start Docker)\n'
    doctor_missing_run=$((doctor_missing_run + 1))
  fi
fi

printf '\nTo develop (task dev, task ci):\n'
doctor_need dev go go "GoLang.Go" "https://go.dev/dl/"
doctor_need dev node node "OpenJS.NodeJS.LTS" "https://nodejs.org/ (or nvm)"
doctor_need dev npm node "OpenJS.NodeJS.LTS" "ships with node"
doctor_need dev golangci-lint golangci-lint "GolangCI.golangci-lint" "https://golangci-lint.run/welcome/install/"
doctor_need dev pre-commit pre-commit "Python.Python.3.12 then pip install pre-commit" "pipx install pre-commit"
doctor_need dev gitleaks gitleaks "Gitleaks.Gitleaks" "https://github.com/gitleaks/gitleaks#installing"
doctor_need dev shellcheck shellcheck "koalaman.shellcheck" "apt install shellcheck"
doctor_need dev shfmt shfmt "mvdan.shfmt" "go install mvdan.cc/sh/v3/cmd/shfmt@latest"
doctor_need dev bats bats-core "(use WSL)" "apt install bats"
doctor_need dev jq jq "jqlang.jq" "apt install jq"
doctor_need dev watchexec watchexec "watchexec.watchexec" "cargo install watchexec-cli"
doctor_need dev tmux tmux "(use WSL)" "apt install tmux"
doctor_need dev tmuxinator tmuxinator "(use WSL)" "gem install tmuxinator"

printf '\n'
if [ "${doctor_missing_run}" -gt 0 ]; then
  printf 'Cannot run the app yet: %s missing. Try: task install\n' "${doctor_missing_run}"
  exit 1
fi
printf 'Ready to run: docker compose up, then open http://localhost:8080\n'
if [ "${doctor_missing_dev}" -gt 0 ]; then
  printf 'Development tools missing: %s. Try: task install\n' "${doctor_missing_dev}"
  if [ "${DOCTOR_STRICT:-0}" = 1 ]; then
    exit 1
  fi
else
  printf 'Ready to develop: task setup, then task dev\n'
fi
