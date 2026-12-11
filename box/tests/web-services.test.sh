#!/usr/bin/env bash
#
# Tests of the box's browser services (../web-services.sh): which services a box starts, with
# and without its browser. Runs anywhere (no Docker, no box): supervise and xvnc are stubs
# that only write down what would start.
#
#   bash box/tests/web-services.test.sh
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

started() { # started [DEVBOX_BROWSER value]: the services web_services starts, one line
  (
    if [ $# -gt 0 ]; then export DEVBOX_BROWSER="$1"; else unset DEVBOX_BROWSER; fi
    supervise() { printf '%s ' "$1"; }
    xvnc() { printf 'xvnc-%s ' "$1"; }
    . "$here/../web-services.sh"
    web_services /run/devbox-web /run/devbox-vnc
  ) 2>/dev/null | sed 's/ $//'
}

all="web-code web-term web-api web-watch xvnc-98 web-screen-wm web-screen-chrome web-screen"
without="web-code web-term web-api web-watch"

check "a box without the setting starts its browser, as always" "$all" "$(started)"
check "DEVBOX_BROWSER=on starts it" "$all" "$(started on)"
check "DEVBOX_BROWSER=off starts no Chrome, no :98 and no screen bridge; Claude's screen stays" \
  "$without" "$(started off)"
check "an unknown value is taken as on" "$all" "$(started of)"

# The setting reaches the box: its settings file is compose's env file (devbox-admin).
compose_browser() { # compose_browser [DEVBOX_BROWSER value]: what the box's environment gets
  local env; env="$(mktemp)"
  printf 'DEVBOX_NAME=t\n' >"$env"
  [ $# -eq 0 ] || printf 'DEVBOX_BROWSER=%s\n' "$1" >>"$env"
  docker compose -f "$here/../docker-compose.yaml" --env-file "$env" config --format json 2>/dev/null |
    jq -r '.services.devbox.environment.DEVBOX_BROWSER'
  rm -f "$env"
}
if command -v docker >/dev/null && docker compose version >/dev/null 2>&1 && command -v jq >/dev/null; then
  check "the box's settings switch its browser off" off "$(compose_browser off)"
  check "a box without the setting has it on" on "$(compose_browser)"
else
  echo "skip  the compose checks (no docker compose or jq here)"
fi

echo "$pass passed, $fail failed"
[ "$fail" -eq 0 ]
