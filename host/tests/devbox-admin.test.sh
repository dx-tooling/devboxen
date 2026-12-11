#!/usr/bin/env bash
#
# Tests of devbox-admin's settings that need no Docker and no root: run anywhere, against a
# throwaway state directory (DEVBOX_STATE).
#
#   bash host/tests/devbox-admin.test.sh
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
admin="$here/../bin/devbox-admin"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
export DEVBOX_STATE="$T"
pass=0
fail=0

check() { # check NAME EXPECTED ACTUAL
  if [ "$2" = "$3" ]; then
    pass=$((pass + 1)); echo "ok    $1"
  else
    fail=$((fail + 1)); printf 'FAIL  %s\n  expected: %s\n  got:      %s\n' "$1" "$2" "$3"
  fi
}

mkdir -p "$T/boxes"
printf 'DEVBOX_NAME=agent\nDEVBOX_MEM=8g\nDEVBOX_CPUS=6\n' >"$T/boxes/agent.env"
settings() { tr '\n' ' ' <"$T/boxes/agent.env" | sed 's/ $//'; }

check "a box has its browser by default" on "$(bash "$admin" browser agent)"
bash "$admin" browser agent off >/dev/null
check "off is kept in the box's settings" "DEVBOX_NAME=agent DEVBOX_MEM=8g DEVBOX_CPUS=6 DEVBOX_BROWSER=off" "$(settings)"
check "and reported" off "$(bash "$admin" browser agent)"
bash "$admin" browser agent off >/dev/null
check "off twice is still one line" "DEVBOX_NAME=agent DEVBOX_MEM=8g DEVBOX_CPUS=6 DEVBOX_BROWSER=off" "$(settings)"
bash "$admin" browser agent on >/dev/null
check "on removes it: the default" "DEVBOX_NAME=agent DEVBOX_MEM=8g DEVBOX_CPUS=6" "$(settings)"
check "a wrong value is refused" refused "$(bash "$admin" browser agent maybe >/dev/null 2>&1 && echo taken || echo refused)"
check "an unknown box is refused" refused "$(bash "$admin" browser nobox off >/dev/null 2>&1 && echo taken || echo refused)"

echo "$pass passed, $fail failed"
[ "$fail" -eq 0 ]
