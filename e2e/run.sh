#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Headless-browser acceptance test against the local stacks. Needs Docker, Bazel (to load images), node and npm.
# Not part of `bazel test //...`.
#
#   e2e/run.sh <bundled|split|both|integration>
#
# Loads the images, starts the stack (deploy/compose.<mode>.yaml with the test overrides e2e/compose.<mode>.yaml:
# the *-e2e images and the clock control port), runs e2e/browser (Playwright, Chromium), collects the Playwright
# report, screenshots, traces and container logs into e2e/out/<mode>/ and always tears the stack down (volume
# included). Exit status is the test's. Each mode takes roughly 15 to 25 minutes (collector polls are a minute apart).
# `integration` runs the bundled stack with the `reported` extensions (e2e/compose.integration.yaml) and the scripted
# reporter scenario (e2e/browser/tests/integration.spec.ts) instead of the acceptance path; `both` does not include it.
# Host ports: 8080 (app), 8081 (Keycloak), 8990 (simulator), 8091 (clock), 9100 (webhook receiver, integration). Set
# E2E_HTTP_PORT, E2E_KEYCLOAK_PORT, E2E_SIM_PORT, E2E_CLOCK_PORT or E2E_RECEIVER_PORT to run beside something that holds
# them; with none set nothing changes (e2e/README.md, "Other host ports").
# Each of bundled and split runs the acceptance path and then the manager-roles scenarios (e2e/browser/tests/managers.spec.ts)
# on a fresh stack; E2E_SPECS="managers" (or "acceptance") runs only one of them.
# E2E_STEPS=<regular expression> runs only a part of the integration scenario. Such a run names the steps it ran and left
# out, at its end and in steps.json, and exits non-zero unless E2E_PART_RUN=1 says that a part is meant.
# What it needs and how it behaves: e2e/README.md. Installs the npm packages when e2e/browser/node_modules is
# missing and downloads Chromium only when neither it nor system Chrome already launches.
set -uo pipefail

mode="${1:-}"
case "$mode" in bundled | split | both | integration) ;; *) echo "usage: $0 <bundled|split|both|integration>" >&2; exit 2 ;; esac

# Host ports (defaults unchanged). A port override adds e2e/compose.ports.<mode>.yaml and a generated copy of the realm
# (redirect URI) under e2e/out/<mode>/; nothing under deploy/ is edited.
http_port="${E2E_HTTP_PORT:-8080}"; kc_port="${E2E_KEYCLOAK_PORT:-8081}"; sim_port="${E2E_SIM_PORT:-8990}"
clock_port="${E2E_CLOCK_PORT:-8091}"; receiver_port="${E2E_RECEIVER_PORT:-9100}"
for v in "$http_port" "$kc_port" "$sim_port" "$clock_port" "$receiver_port"; do
  case "$v" in '' | *[!0-9]*) echo "E2E_*_PORT values must be numbers, got '$v'" >&2; exit 2 ;; esac
done
export E2E_BASE_URL="http://localhost:$http_port" E2E_KEYCLOAK_URL="http://localhost:$kc_port" \
  E2E_SIM_URL="http://localhost:$sim_port" E2E_CLOCK_URL="http://localhost:$clock_port" E2E_RECEIVER_PORT="$receiver_port" \
  E2E_HTTP_PORT="$http_port" E2E_KEYCLOAK_PORT="$kc_port" E2E_SIM_PORT="$sim_port" E2E_CLOCK_PORT="$clock_port"

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
loaded=0

run_mode() {
  local m="$1" out="$root/e2e/out/$1" rc=0
  local compose=(docker compose -f "deploy/compose.$1.yaml" -f "e2e/compose.$1.yaml") specs="${E2E_SPECS:-acceptance managers}"
  if [ "$1" = integration ]; then
    compose=(docker compose -f deploy/compose.bundled.yaml -f e2e/compose.bundled.yaml -f e2e/compose.integration.yaml)
    specs=integration
  fi
  # The rewritten realm and config files below are written into $out, and the config-only return needs them, so $out must
  # exist first; only a real run starts from an empty one (E2E_CONFIG_ONLY=1 must not delete a run in progress).
  if [ -z "${E2E_CONFIG_ONLY:-}" ]; then rm -rf "$out"; fi
  mkdir -p "$out"
  if [ "$http_port" != 8080 ] || [ "$kc_port" != 8081 ] || [ "$sim_port" != 8990 ] || [ "$clock_port" != 8091 ]; then
    sed "s#http://localhost:8080/auth/callback#http://localhost:$http_port/auth/callback#" \
      deploy/keycloak/realm-hourglass.json >"$out/realm-hourglass.json"
    grep -q "localhost:$http_port/auth/callback" "$out/realm-hourglass.json" || { echo "realm rewrite failed" >&2; return 1; }
    export E2E_REALM_FILE="$out/realm-hourglass.json"
    compose+=(-f "e2e/compose.ports.$([ "$1" = integration ] && echo bundled || echo "$1").yaml")
    echo "== [$m] host ports: app $http_port, keycloak $kc_port, simulator $sim_port, clock $clock_port"
  fi
  if [ "$1" = integration ] && [ "$receiver_port" != 9100 ]; then
    sed "s#host.docker.internal:9100#host.docker.internal:$receiver_port#" e2e/config.integration.yaml >"$out/config.integration.yaml"
    export E2E_INTEGRATION_CONFIG="$out/config.integration.yaml"
    compose+=(-f e2e/compose.ports.integration.yaml)
  fi
  echo "== [$m] start $(date +%H:%M:%S)"
  local t0=$SECONDS
  if [ -n "${E2E_CONFIG_ONLY:-}" ]; then "${compose[@]}" config; return; fi # prints the resolved compose config (see README)
  "${compose[@]}" down -v --remove-orphans >/dev/null 2>&1 # fresh volume, no leftovers from a failed run
  if [ "$loaded" = 0 ]; then
    deploy/load-images.sh >"$out/load-images.log" 2>&1 || { echo "image load failed, see $out/load-images.log" >&2; return 1; }
    loaded=1
  fi
  local sp first=1 sout
  for sp in $specs; do
    sout="$out"; [ "$sp" = acceptance ] || [ "$sp" = integration ] || sout="$out/$sp"
    mkdir -p "$sout"
    if [ "$first" = 0 ]; then # each spec starts on a fresh stack: its own database, users and clock
      "${compose[@]}" down -v --remove-orphans >"$sout/down-before.log" 2>&1
    fi
    first=0
    echo "== [$m] spec $sp"
    if ! "${compose[@]}" up -d --wait >"$sout/up.log" 2>&1; then
      echo "stack did not become ready, see $sout/up.log" >&2
      rc=1
    else
      (cd e2e/browser && E2E_MODE="$m" E2E_OUT="$sout" npx playwright test "$sp") 2>&1 | tee "$sout/playwright.log"
      [ "${PIPESTATUS[0]}" = 0 ] || rc=1
    fi
    "${compose[@]}" logs --no-color >"$sout/containers.log" 2>&1
  done
  "${compose[@]}" down -v --remove-orphans >"$out/down.log" 2>&1
  echo "== [$m] exit $rc after $((SECONDS - t0)) s (artifacts in e2e/out/$m)"
  echo "$((SECONDS - t0))" >"$out/seconds.txt"
  return "$rc"
}

# Browser: install the npm packages when missing; use Playwright's Chromium if it launches, else system Chrome
# (the "chrome" channel, exported as E2E_BROWSER_CHANNEL); download Chromium only when neither launches.
launches() { # launches [channel]
  (cd e2e/browser && node -e "require('@playwright/test').chromium.launch(process.argv[1] ? {channel: process.argv[1]} : {}).then(b => b.close()).catch(() => process.exit(1))" "${1:-}") >/dev/null 2>&1
}
if [ ! -d e2e/browser/node_modules ]; then
  echo "== npm ci in e2e/browser (node_modules is missing)"
  (cd e2e/browser && npm ci) || { echo "npm ci failed in e2e/browser; see e2e/README.md" >&2; exit 1; }
fi
if ! launches; then
  if launches chrome; then
    echo "== using system Chrome (Playwright's Chromium is not installed)"
    export E2E_BROWSER_CHANNEL=chrome
  else
    echo "== downloading Chromium (npx playwright install chromium)"
    (cd e2e/browser && npx playwright install chromium) \
      || { echo "could not download Chromium; the download can hang while extracting, see 'Known problem' in e2e/README.md" >&2; exit 1; }
    launches || { echo "Chromium is installed but does not launch; see e2e/README.md" >&2; exit 1; }
  fi
fi

status=0
case "$mode" in
  both) run_mode bundled || status=1; run_mode split || status=1 ;;
  *) run_mode "$mode" || status=1 ;;
esac
exit "$status"
