#!/bin/sh
# Best-effort install of the project's tooling for this OS, then the project's own dependencies.
# Sourced by `task install` through Task's built-in shell (POSIX, no bash needed). Never runs
# sudo: where root is needed it prints the command instead. Re-run `task doctor` afterwards.
# Env: DOCTOR_OS (Task's {{OS}}).
set -eu

install_os=${DOCTOR_OS:-unknown}

install_try() {
  printf '+ %s\n' "$*"
  "$@" || printf '  (failed, continuing: %s)\n' "$1"
}

case "${install_os}" in
  darwin)
    if command -v brew > /dev/null 2>&1; then
      install_try brew install go node go-task golangci-lint pre-commit gitleaks shellcheck shfmt \
        bats-core jq watchexec tmux tmuxinator
      command -v docker > /dev/null 2>&1 || install_try brew install --cask docker
    else
      printf 'Homebrew not found: install it from https://brew.sh then re-run task install\n'
    fi
    ;;
  windows)
    if command -v winget > /dev/null 2>&1; then
      for install_pkg in GoLang.Go OpenJS.NodeJS.LTS Task.Task Docker.DockerDesktop \
        GolangCI.golangci-lint Gitleaks.Gitleaks koalaman.shellcheck mvdan.shfmt jqlang.jq \
        watchexec.watchexec; do
        install_try winget install --silent --accept-package-agreements --id "${install_pkg}"
      done
      printf 'tmux, tmuxinator and bats need WSL; task dev is supported there.\n'
    else
      printf 'winget not found: install App Installer from the Microsoft Store\n'
    fi
    ;;
  linux)
    if command -v brew > /dev/null 2>&1; then
      install_try brew install go node go-task golangci-lint pre-commit gitleaks shellcheck shfmt \
        bats-core jq watchexec tmux
    elif command -v apt-get > /dev/null 2>&1; then
      printf 'Run as root (not run for you):\n  sudo apt-get install -y golang nodejs npm shellcheck bats jq tmux pipx\n'
    fi
    if command -v go > /dev/null 2>&1; then
      command -v shfmt > /dev/null 2>&1 || install_try go install mvdan.cc/sh/v3/cmd/shfmt@latest
      command -v golangci-lint > /dev/null 2>&1 \
        || install_try go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
    fi
    if command -v pipx > /dev/null 2>&1; then
      command -v pre-commit > /dev/null 2>&1 || install_try pipx install pre-commit
    fi
    command -v tmuxinator > /dev/null 2>&1 || {
      command -v gem > /dev/null 2>&1 && install_try gem install --user-install tmuxinator
    }
    ;;
  *)
    printf 'Unrecognised OS %s: see task doctor for links\n' "${install_os}"
    ;;
esac

if command -v npm > /dev/null 2>&1; then
  install_try npm ci --no-fund --no-audit
  [ ! -f web/package-lock.json ] || install_try npm ci --prefix web --no-fund --no-audit
fi
if command -v go > /dev/null 2>&1 && [ -f api/go.mod ]; then
  install_try go -C api mod download
fi
