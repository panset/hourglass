#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# The integration scenario's stack (reported provider and pressure source, webhook to host port 9100), brought up
# by hand and left running, for trying the curl examples of docs/integrating.md. Test builds only; fake credentials.
#
#   e2e/integration-stack.sh up      load the images if missing, start the stack, set up the admin and a service
#                                    account "docs-example" with the five scopes, print its token
#   e2e/integration-stack.sh token   issue another token for "docs-example"
#   e2e/integration-stack.sh down    stop the stack and delete its volume
#   e2e/integration-stack.sh config  print the resolved compose config, starting nothing
#
# Admin: user "admin", password "dev-only-e2e-admin-password" (the initial password is changed on first use).
# App: http://localhost:8080. Clock control: http://localhost:8091. E2E_HTTP_PORT, E2E_KEYCLOAK_PORT, E2E_SIM_PORT,
# E2E_CLOCK_PORT and E2E_RECEIVER_PORT move the host ports as they do for e2e/run.sh (e2e/README.md, "Other host
# ports"); set the same ones for every command.
set -euo pipefail
cd "$(dirname "$0")/.."
compose=(docker compose -f deploy/compose.bundled.yaml -f e2e/compose.bundled.yaml -f e2e/compose.integration.yaml)
# Host ports, as in e2e/run.sh; the rewritten realm and config copies go to a folder of their own, because run.sh empties its.
http_port="${E2E_HTTP_PORT:-8080}"; kc_port="${E2E_KEYCLOAK_PORT:-8081}"; sim_port="${E2E_SIM_PORT:-8990}"
clock_port="${E2E_CLOCK_PORT:-8091}"; receiver_port="${E2E_RECEIVER_PORT:-9100}"
for v in "$http_port" "$kc_port" "$sim_port" "$clock_port" "$receiver_port"; do
  case "$v" in '' | *[!0-9]*) echo "E2E_*_PORT values must be numbers, got '$v'" >&2; exit 2 ;; esac
done
out="$PWD/e2e/out/integration-stack"
if [ "$http_port" != 8080 ] || [ "$kc_port" != 8081 ] || [ "$sim_port" != 8990 ] || [ "$clock_port" != 8091 ]; then
  mkdir -p "$out"
  sed "s#http://localhost:8080/auth/callback#http://localhost:$http_port/auth/callback#" \
    deploy/keycloak/realm-hourglass.json >"$out/realm-hourglass.json"
  grep -q "localhost:$http_port/auth/callback" "$out/realm-hourglass.json" || { echo "realm rewrite failed" >&2; exit 1; }
  export E2E_REALM_FILE="$out/realm-hourglass.json" E2E_HTTP_PORT="$http_port" E2E_KEYCLOAK_PORT="$kc_port" \
    E2E_SIM_PORT="$sim_port" E2E_CLOCK_PORT="$clock_port"
  compose+=(-f e2e/compose.ports.bundled.yaml)
fi
if [ "$receiver_port" != 9100 ]; then
  mkdir -p "$out"
  sed "s#host.docker.internal:9100#host.docker.internal:$receiver_port#" e2e/config.integration.yaml >"$out/config.integration.yaml"
  export E2E_INTEGRATION_CONFIG="$out/config.integration.yaml"
  compose+=(-f e2e/compose.ports.integration.yaml)
fi
base="http://localhost:$http_port"
initial=dev-only-not-a-secret
admin_pw=dev-only-e2e-admin-password
jar="$(mktemp)"; trap 'rm -f "$jar"' EXIT

login() {
  curl -fsS -c "$jar" -b "$jar" -o /dev/null -H 'content-type: application/json' -d "{\"username\":\"admin\",\"password\":\"$1\"}" "$base/auth/local"
}
csrf() { curl -fsS -b "$jar" "$base/api/v1/session" | sed -n 's/.*"csrf_token":"\([^"]*\)".*/\1/p'; }
post() { curl -fsS -b "$jar" -H "X-CSRF-Token: $(csrf)" -H 'content-type: application/json' -d "$2" "$base$1"; }

signin() {
  if login "$admin_pw" 2>/dev/null; then return; fi
  login "$initial"
  post /auth/local/password "{\"current_password\":\"$initial\",\"new_password\":\"$admin_pw\"}" >/dev/null
  login "$admin_pw"
}

account_id() {
  curl -fsS -b "$jar" "$base/api/v1/admin/service-accounts" | python3 -c '
import json, sys
for a in json.load(sys.stdin)["service_accounts"]:
    if a["name"] == "docs-example":
        print(a["id"]); break'
}

issue() {
  signin
  id="$(account_id)"
  if [ -z "$id" ]; then
    id="$(post /api/v1/admin/service-accounts '{"name":"docs-example","description":"integration stack","scopes":["state:read","pressure:write","deployments:write","holds:release","weights:write"]}' | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')"
  fi
  post "/api/v1/admin/service-accounts/$id/tokens" '{}' | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])'
}

case "${1:-}" in
  up)
    for i in hourglass-e2e hourglass-vcsim; do docker image inspect "$i:dev" >/dev/null 2>&1 || { deploy/load-images.sh; break; }; done
    "${compose[@]}" up -d --wait
    echo "token: $(issue)"
    ;;
  token) echo "token: $(issue)" ;;
  down) "${compose[@]}" down -v --remove-orphans ;;
  config) "${compose[@]}" config ;;
  *) echo "usage: $0 <up|token|down|config>" >&2; exit 2 ;;
esac
