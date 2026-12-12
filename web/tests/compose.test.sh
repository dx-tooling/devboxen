#!/usr/bin/env bash
#
# Tests of devboxen-web's compose file (../compose.yaml): which settings of the .env file that
# ansible/deploy.yml writes reach the front. Needs docker compose and jq; skips without them.
#
#   bash web/tests/compose.test.sh
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
pass=0
fail=0

check() { # check NAME EXPECTED ACTUAL
  if [ "$2" = "$3" ]; then
    pass=$((pass + 1)); echo "ok    $1"
  else
    fail=$((fail + 1)); printf 'FAIL  %s\n  expected: %s\n  got:      %s\n' "$1" "$2" "$3"
  fi
}

front_env() { # front_env VARIABLE [.env line…]: the front's value of VARIABLE
  local var="$1" env; shift
  env="$(mktemp)"
  printf 'COMPOSE_PROFILES=front\n' >"$env"
  [ $# -eq 0 ] || printf '%s\n' "$@" >>"$env"
  docker compose -f "$here/../compose.yaml" --env-file "$env" config --format json 2>/dev/null |
    jq -r --arg v "$var" '.services.front.environment[$v] // ""'
  rm -f "$env"
}

if command -v docker >/dev/null && docker compose version >/dev/null 2>&1 && command -v jq >/dev/null; then
  check "the terminal's frame ancestors reach the front" "https://chat.example,https://ops.example:8443" \
    "$(front_env DEVBOX_WEB_TERM_FRAME_ANCESTORS DEVBOXEN_WEB_TERM_FRAME_ANCESTORS=https://chat.example,https://ops.example:8443)"
  check "without them the front gets none" "" "$(front_env DEVBOX_WEB_TERM_FRAME_ANCESTORS)"
else
  echo "skip  the compose checks (no docker compose or jq here)"
fi

echo "$pass passed, $fail failed"
[ "$fail" -eq 0 ]
