#!/bin/sh
# Files one Linear issue and makes its Notion note from the template.
# usage: new.sh --team KEY --title TITLE [--project NAME] [--parent KEY] < description.md
set -eu
here=$(dirname "$0")
linear="$here/../linear/linear.sh"
note="$here/../notion-linear/note.sh"
usage="usage: new.sh --team KEY --title TITLE [--project NAME] [--parent KEY] < description.md"
die() { echo "$*" >&2; exit 1; }

team="" title="" project="" parent=""
while [ $# -gt 0 ]; do
  [ $# -ge 2 ] || die "$usage"
  case $1 in
  --team) team=$2 ;;
  --title) title=$2 ;;
  --project) project=$2 ;;
  --parent) parent=$2 ;;
  *) die "$usage" ;;
  esac
  shift 2
done
[ -n "$team" ] && [ -n "$title" ] || die "$usage"
desc=
[ -t 0 ] || desc=$(cat)

input=$("$linear" 'query($k: String!) { teams(filter: {key: {eqIgnoreCase: $k}}, first: 1) { nodes { id } } }' "$(jq -nc --arg k "$team" '{k: $k}')" |
  jq -c --arg t "$title" --arg d "$desc" '{teamId: (.teams.nodes[0].id // ""), title: $t} + (if $d == "" then {} else {description: $d} end)')
[ "$(printf %s "$input" | jq -r .teamId)" != "" ] || die "no Linear team with the key \"$team\""
if [ -n "$project" ]; then
  id=$("$linear" 'query($n: String!) { projects(filter: {name: {eqIgnoreCase: $n}}, first: 1) { nodes { id } } }' "$(jq -nc --arg n "$project" '{n: $n}')" |
    jq -r '.projects.nodes[0].id // empty')
  [ -n "$id" ] || die "no Linear project named \"$project\""
  input=$(printf %s "$input" | jq -c --arg i "$id" '. + {projectId: $i}')
fi
if [ -n "$parent" ]; then
  id=$("$linear" 'query($k: String!) { issue(id: $k) { id } }' "$(jq -nc --arg k "$parent" '{k: $k}')" | jq -r '.issue.id // empty')
  [ -n "$id" ] || die "no Linear issue $parent"
  input=$(printf %s "$input" | jq -c --arg i "$id" '. + {parentId: $i}')
fi

made=$("$linear" --write 'mutation($i: IssueCreateInput!) { issueCreate(input: $i) { success issue { identifier url } } }' "$(jq -nc --argjson i "$input" '{i: $i}')")
key=$(printf %s "$made" | jq -r '.issueCreate.issue.identifier // empty')
[ -n "$key" ] || die "Linear did not create the issue"
# The issue exists from here on, so a failing note is reported, not fatal.
page=$("$note" create "$key") || { page=; echo "$key was created, but its note in Notion was not" >&2; }
printf %s "$made" | jq --arg n "$page" '.issueCreate.issue | {key: .identifier, url, note: (if $n == "" then null else $n end)}'
