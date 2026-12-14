#!/bin/sh
# Create .env (gitignored) with this machine's own sign-in secrets, once: the OAuth client secret
# Dex and oauth2-proxy share, and the key oauth2-proxy seals session cookies with. Nothing secret
# is committed, so every checkout signs its own sessions. Run by `task up`; POSIX only.
set -eu

env_file=${1:-.env}
if [ -f "${env_file}" ] && grep -q '^OAUTH2_PROXY_COOKIE_SECRET=' "${env_file}"; then
  exit 0
fi

# hex prints n random bytes as 2n hex characters; a 32-character cookie secret is an AES-256 key.
hex() {
  od -An -N "$1" -tx1 /dev/urandom | tr -d ' \n'
}

client_secret=$(hex 24)
cookie_secret=$(hex 16)
umask 077
{
  echo "OAUTH2_CLIENT_SECRET=${client_secret}"
  echo "OAUTH2_PROXY_COOKIE_SECRET=${cookie_secret}"
} >> "${env_file}"
echo "wrote new sign-in secrets to ${env_file}"
