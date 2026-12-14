#!/bin/sh
# Runs one GraphQL document against Linear as the signed-in person.
# usage: linear.sh [--write] QUERY [VARIABLES_JSON]
set -eu
write=false
if [ "${1:-}" = --write ]; then write=true; shift; fi
query=${1:?usage: linear.sh [--write] QUERY [VARIABLES_JSON]}
vars=${2:-"{}"}
# The install path carries the mod's version, so take the newest one present.
bin=$(ls "$HOME"/.local/share/herdr-linear/app/*/herdr-linear 2>/dev/null | sort -V | tail -n 1)
[ -n "$bin" ] || { echo "herdr-linear is not installed" >&2; exit 1; }
req=$(jq -nc --arg q "$query" --argjson v "$vars" --argjson w "$write" '{op: "graphql", query: $q, variables: $v, write: $w}')
# herdr-linear answers errors as {"error": ...} with exit 0.
"$bin" app "$req" | jq 'if .error then (.error + "\n" | halt_error(1)) else .data end'
# The Linear mod in the Herdr app, if it's open, shows the change at once.
if $write && command -v herdr-app >/dev/null 2>&1; then herdr-app do linear.reload >/dev/null 2>&1 || true; fi
