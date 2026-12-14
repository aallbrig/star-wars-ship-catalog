#!/usr/bin/env bash
# Singleton dev session: attach if the tmux session exists, else create it.
# Usage: dev_session.sh up|attach|recycle|start|stop
set -Eeuo pipefail
shopt -s inherit_errexit

readonly session=developer_town_interview
readonly config=.tmuxinator/${session}.yml

cd "$(dirname "${BASH_SOURCE[0]}")/.."

# A command, not a function: set -e stays meaningful (SC2310) where it is tested.
readonly -a session_exists=(tmux has-session -t "=${session}")

# watchexec ignores the HUP from kill-session, so kill each pane's process tree first.
kill_tree() {
  local pid=$1 child
  local children
  children=$(pgrep -P "${pid}" || true)
  for child in ${children}; do
    kill_tree "${child}"
  done
  kill "${pid}" 2> /dev/null || true
}

stop_session() {
  local pids pid
  pids=$(tmux list-panes -s -t "=${session}" -F '#{pane_pid}')
  for pid in ${pids}; do
    kill_tree "${pid}"
  done
  tmux kill-session -t "=${session}" 2> /dev/null || true
}

main() {
  local mode=${1:-up}
  case "${mode}" in
    up)
      if "${session_exists[@]}" 2> /dev/null; then
        exec tmux attach-session -t "=${session}"
      fi
      exec tmuxinator start --project-config "${config}"
      ;;
    attach)
      if ! "${session_exists[@]}" 2> /dev/null; then
        echo "No ${session} session running; start it with: task dev" >&2
        exit 1
      fi
      exec tmux attach-session -t "=${session}"
      ;;
    recycle)
      if "${session_exists[@]}" 2> /dev/null; then
        stop_session
      fi
      exec tmuxinator start --project-config "${config}"
      ;;
    start)
      if "${session_exists[@]}" 2> /dev/null; then
        exit 0
      fi
      exec tmuxinator start --project-config "${config}" --no-attach
      ;;
    stop)
      if "${session_exists[@]}" 2> /dev/null; then
        stop_session
      fi
      ;;
    *)
      echo "usage: dev_session.sh up|attach|recycle|start|stop" >&2
      exit 2
      ;;
  esac
}

main "$@"
