#!/bin/sh
# Prints one Linear issue as JSON, given its key (ENG-142).
set -eu
key=${1:?usage: issue.sh KEY}
# herdr-linear 0.14.5 panics on a key without a number.
printf %s "$key" | grep -Eq '^[A-Za-z0-9]+-[0-9]+$' || { echo "not an issue key: $key" >&2; exit 1; }
# The install path carries the mod's version, so take the newest one present.
bin=$(ls "$HOME"/.local/share/herdr-linear/app/*/herdr-linear 2>/dev/null | sort -V | tail -n 1)
[ -n "$bin" ] || { echo "herdr-linear is not installed" >&2; exit 1; }
# herdr-linear answers errors as {"error": ...} with exit 0.
fail='if .error then (.error + "\n" | halt_error(1)) else . end'
id=$("$bin" app "$(jq -nc --arg k "$key" '{op: "find", key: $k}')" |
  jq -r --arg k "$key" "$fail"' | [.issues[] | select(.identifier == ($k | ascii_upcase))][0].id // empty')
[ -n "$id" ] || { echo "no issue $key in the signed-in workspace" >&2; exit 1; }
"$bin" app "$(jq -nc --arg i "$id" '{op: "detail", issue: $i}')" | jq "$fail"' | del(.states, .startWhy)'
