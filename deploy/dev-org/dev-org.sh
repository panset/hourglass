#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# A local Hourglass with a dummy organization ("Northwind"), built from this
# working tree, for testing by hand. Development only; see deploy/README.md.
#
#   deploy/dev-org/dev-org.sh up       build/load images if missing, start the stack
#   deploy/dev-org/dev-org.sh seed     create the people, teams, tokens and holds (repeatable)
#   deploy/dev-org/dev-org.sh scale    grow to 4 managers under Carla, 20 developers each (repeatable)
#   deploy/dev-org/dev-org.sh status   what runs, and the sign-in list read from the stack (--all: every person)
#   deploy/dev-org/dev-org.sh down     stop; keeps every volume (people and data)
#   deploy/dev-org/dev-org.sh reset    stop and delete this stack's volumes only
#
# Its own compose project (hourglass-devorg), own volumes, localhost-only ports:
# Hourglass http://localhost:8090, Keycloak http://keycloak.localhost:8095.
# It never touches the standing instance on 8080 or the e2e stack.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
PROJECT=hourglass-devorg
APP_PORT=8090
KC_PORT=8095
URL="http://localhost:$APP_PORT"
dc() { docker compose -p "$PROJECT" -f "$here/compose.yaml" "$@"; }

die() { echo "dev-org: $*" >&2; exit 1; }

# The stack's Hourglass container, verified by identity (compose project label
# and the published port), not by a port alone. Exits when it is not ours.
own_container() {
  local cid
  cid="$(dc ps -q hourglass 2>/dev/null | head -1)"
  [ -n "$cid" ] || die "stack $PROJECT is not running (run: $0 up)"
  [ "$(docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' "$cid")" = "$PROJECT" ] \
    || die "container $cid is not in compose project $PROJECT; refusing"
  docker port "$cid" 8080/tcp | grep -q "^127.0.0.1:$APP_PORT\$" \
    || die "container $cid does not publish 127.0.0.1:$APP_PORT; refusing"
  echo "$cid"
}

port_busy() { lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }

need_images() {
  docker image inspect "${HOURGLASS_IMAGE:-hourglass:dev}" >/dev/null 2>&1 \
    || "$root/deploy/load-images.sh" hourglass
  docker image inspect hourglass-vcsim:dev >/dev/null 2>&1 \
    || "$root/deploy/load-images.sh" hourglass-vcsim
}

cmd_up() {
  if [ -z "$(dc ps -q hourglass 2>/dev/null)" ]; then
    for p in $APP_PORT $KC_PORT; do
      ! port_busy "$p" || die "port $p is already in use by something else"
    done
  fi
  need_images
  dc up -d --wait
  own_container >/dev/null
  echo "up: Hourglass $URL, Keycloak http://keycloak.localhost:$KC_PORT"
  echo "next: $0 seed"
}

# The sign-in list: read from the running stack every time (who reports to whom,
# roles, user names), never a fixed table. Needs only Hourglass; $1 may be --all.
signin_list() {
  own_container >/dev/null
  command -v python3 >/dev/null || die "python3 is needed"
  echo
  echo "Open $URL and press \"Sign in with SSO\". Keycloak asks for the user name and password. Company: Northwind."
  python3 -I "$here/scale.py" "$URL" "http://keycloak.localhost:$KC_PORT" --list ${1:+"$1"}
  cat <<T
  Local admin      admin                user name admin, password dev-only-northwind-admin
                   (use "Sign in as admin" on the sign-in page; the first password,
                    dev-only-not-a-secret, is changed at the first sign-in)
  Keycloak console http://keycloak.localhost:$KC_PORT, user name admin, password dev-only-not-a-secret
T
}

cmd_seed() {
  own_container >/dev/null
  command -v python3 >/dev/null || die "python3 is needed"
  # Metering starts when the provider reports a setup's resource pool (or after
  # 2 hours). The pools of the three held setups are created in the simulator,
  # through its control API from inside the stack, so the demo burns at once.
  for pool in lab-05 lab-03 lab-01; do
    dc exec -T deps-ready curl -fsS -X POST -d "{\"name\":\"${pool}_RP\"}" http://vcsim:8990/pools >/dev/null \
      || die "could not create simulator pool ${pool}_RP"
  done
  # Lab pressure below the first band means a multiplier of 0 and nothing burns.
  # Set the simulated pressure into the 0.50 to 0.75 band (multiplier 1) so holds charge.
  dc exec -T deps-ready curl -fsS -X PUT -d '{"cpu":0.7,"memory":0.7,"storage":0.7}' http://vcsim:8990/pressure >/dev/null \
    || die "could not set the simulated pressure"
  python3 -I "$here/seed.py" "$URL"
  signin_list
}

# Keycloak's container, verified like Hourglass's: compose project label and
# the published 127.0.0.1:8095. Exits when it is not ours.
own_keycloak() {
  local cid
  cid="$(dc ps -q keycloak 2>/dev/null | head -1)"
  [ -n "$cid" ] || die "keycloak of stack $PROJECT is not running (run: $0 up)"
  [ "$(docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' "$cid")" = "$PROJECT" ] \
    || die "container $cid is not in compose project $PROJECT; refusing"
  docker port "$cid" 8095/tcp | grep -q "^127.0.0.1:$KC_PORT\$" \
    || die "container $cid does not publish 127.0.0.1:$KC_PORT; refusing"
  echo "$cid"
}

cmd_scale() {
  own_container >/dev/null
  own_keycloak >/dev/null
  command -v python3 >/dev/null || die "python3 is needed"
  # Pools for every setup that can be held, and the pressure, as in seed.
  for pool in lab-01 lab-02 lab-03 lab-04 lab-05 lab-06; do
    dc exec -T deps-ready curl -fsS -X POST -d "{\"name\":\"${pool}_RP\"}" http://vcsim:8990/pools >/dev/null \
      || die "could not create simulator pool ${pool}_RP"
  done
  dc exec -T deps-ready curl -fsS -X PUT -d '{"cpu":0.7,"memory":0.7,"storage":0.7}' http://vcsim:8990/pressure >/dev/null \
    || die "could not set the simulated pressure"
  python3 -I "$here/scale.py" "$URL" "http://keycloak.localhost:$KC_PORT"
  signin_list
}

cmd_status() {
  dc ps || true
  if cid="$(own_container 2>/dev/null)"; then echo "identity: ok ($cid)"; else echo "identity: stack not running"; fi
  if own_container >/dev/null 2>&1; then signin_list "${2:-}" || true; fi
}

cmd_down() { dc down; echo "down: stopped, volumes kept"; }

cmd_reset() {
  dc down -v
  echo "reset: removed the volumes of project $PROJECT (data, keycloak data)"
}

case "${1:-}" in
  up) cmd_up ;;
  seed) cmd_seed ;;
  status) cmd_status "$@" ;;
  scale) cmd_scale ;;
  down) cmd_down ;;
  reset) cmd_reset ;;
  *) sed -n '3,13p' "$0"; exit 2 ;;
esac
