#!/bin/sh
# Print the comma-separated origins a browser may use to reach the gateway on this machine:
# localhost, every IPv4 address (so a phone on the same network works) and <hostname>.local.
# Dex accepts sign-in callbacks only for these. Sourced through Task's shell; POSIX only.
set -eu

origins_port=${GATEWAY_PORT:-8080}
origins="http://localhost:${origins_port},http://127.0.0.1:${origins_port}"
origins_addrs=""
if command -v hostname > /dev/null 2>&1; then
  origins_addrs=$(hostname -I 2> /dev/null || true)
  origins_host=$(hostname 2> /dev/null || true)
  if [ -n "${origins_host}" ]; then
    origins="${origins},http://${origins_host%%.*}.local:${origins_port}"
  fi
fi
if [ -z "${origins_addrs}" ] && command -v ipconfig > /dev/null 2>&1; then
  origins_addrs=$(ipconfig getifaddr en0 2> /dev/null || true)
fi
for origins_addr in ${origins_addrs}; do
  case "${origins_addr}" in
    *:*) ;; # skip IPv6
    *) origins="${origins},http://${origins_addr}:${origins_port}" ;;
  esac
done
printf '%s\n' "${origins}"
