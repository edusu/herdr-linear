#!/bin/sh
# Finds, reads and appends to the Notion notes that mirror Linear:
# root page / one page per project / one page per issue.
set -eu
linear="$(dirname "$0")/../linear/linear.sh"
conf="${XDG_CONFIG_HOME:-$HOME/.config}/notion-linear/root"
none="No project"

die() { echo "$*" >&2; exit 1; }
usage() { die "usage: note.sh root [URL] | find|read|create|append KEY | find|read|create|append --project NAME"; }

# Child pages of a page, as "id<TAB>title" lines.
children() {
  cursor=
  while :; do
    page=$(ntn api "v1/blocks/$1/children" page_size==100 ${cursor:+start_cursor==$cursor})
    printf %s "$page" | jq -r '.results[] | select(.type == "child_page") | [.id, .child_page.title] | @tsv'
    cursor=$(printf %s "$page" | jq -r '.next_cursor // empty')
    [ -n "$cursor" ] || break
  done
}

# child PARENT is|key TEXT: the id of the child titled TEXT, or whose title starts with the key TEXT.
child() {
  list=$(children "$1") || die "cannot list the Notion page $1"
  printf '%s\n' "$list" | awk -F '\t' -v m="$2" -v t="$3" '
    BEGIN { t = tolower(t) }
    { s = tolower($2) }
    s == t || (m == "key" && index(s, t) == 1 && substr(s, length(t) + 1, 1) !~ /[0-9a-z]/) { print $1; exit }'
}

insert() {
  ntn api "v1/pages/$1/markdown" -X PATCH \
    -d "$(jq -nc --arg c "$2" '{type: "insert_content", insert_content: {content: $c}}')" >/dev/null
}

# create PARENT TITLE BODY: prints the new page's id.
create() {
  new=$(ntn api v1/pages -d "$(jq -nc --arg p "$1" --arg t "$2" \
    '{parent: {page_id: $p}, properties: {title: {title: [{text: {content: $t}}]}}}')" | jq -r .id)
  [ -n "$new" ] && [ "$new" != null ] || die "Notion did not create \"$2\""
  insert "$new" "$3"
  printf %s "$new"
}

# template NAME URL: the Markdown of the page NAME under _Templates in the root, with URL
# for its {{linear_url}}, which Notion gives back escaped; just URL without one.
template() {
  tid=$(child "$root" is _Templates)
  [ -z "$tid" ] || tid=$(child "$tid" is "$1")
  md=
  if [ -n "$tid" ]; then
    md=$(ntn api "v1/pages/$tid/markdown")
    md=$(printf %s "$md" | jq -r --arg u "$2" '.markdown // "" | gsub("\\\\?[{]\\\\?[{]linear_url\\\\?[}]\\\\?[}]"; $u)')
  fi
  printf %s "${md:-$2}"
}

# Asks Linear for the names: pname purl, and for an issue key ititle iurl.
resolve() {
  key=
  if [ "$1" = --project ]; then
    [ $# -ge 2 ] || usage
    info=$("$linear" 'query($n: String!) { projects(filter: {name: {eqIgnoreCase: $n}}, first: 1) { nodes { name url } } }' \
      "$(jq -nc --arg n "$2" '{n: $n}')")
    pname=$(printf %s "$info" | jq -r '.projects.nodes[0].name // empty')
    purl=$(printf %s "$info" | jq -r '.projects.nodes[0].url // empty')
    [ -n "$pname" ] || die "no Linear project named \"$2\""
  else
    printf %s "$1" | grep -Eq '^[A-Za-z0-9]+-[0-9]+$' || die "not an issue key: $1"
    info=$("$linear" 'query($k: String!) { issue(id: $k) { identifier title url project { name url } } }' \
      "$(jq -nc --arg k "$1" '{k: $k}')")
    key=$(printf %s "$info" | jq -r .issue.identifier)
    ititle=$(printf %s "$info" | jq -r '"\(.issue.identifier) \(.issue.title)"')
    iurl=$(printf %s "$info" | jq -r .issue.url)
    pname=$(printf %s "$info" | jq -r --arg d "$none" '.issue.project.name // $d')
    purl=$(printf %s "$info" | jq -r '.issue.project.url // empty')
  fi
}

# The pages that exist: pid (project) and iid (issue), empty when missing.
locate() {
  root=$(cat "$conf" 2>/dev/null) || die "no root page yet: run note.sh root <URL of the Linear page in Notion>"
  pid=$(child "$root" is "$pname")
  iid=
  if [ -n "$key" ] && [ -n "$pid" ]; then iid=$(child "$pid" key "$key"); fi
}

# Makes the pages that are missing; target is the one asked for.
ensure() {
  if [ -z "$pid" ]; then
    content="Issues that belong to no Linear project."
    [ -z "$purl" ] || content=$(template Project "$purl")
    pid=$(create "$root" "$pname" "$content")
  fi
  target=$pid
  if [ -n "$key" ]; then
    if [ -z "$iid" ]; then
      content=$(template Issue "$iurl")
      iid=$(create "$pid" "$ititle" "$content")
    fi
    target=$iid
  fi
}

url() { printf 'https://www.notion.so/%s' "$(printf %s "$1" | tr -d -)"; }

[ $# -ge 1 ] || usage
cmd=$1; shift
case $cmd in
root)
  if [ $# -ge 1 ]; then
    id=$(printf %s "$1" | sed 's/[?#].*//' | grep -oE '[0-9a-f]{32}|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}' | tail -n 1)
    [ -n "$id" ] || die "no page id in: $1"
    ntn api "v1/pages/$id" >/dev/null || die "ntn cannot read that page"
    mkdir -p "$(dirname "$conf")" && printf '%s\n' "$id" >"$conf"
  fi
  cat "$conf" 2>/dev/null || die "no root page yet"
  ;;
find)
  [ $# -ge 1 ] || usage
  resolve "$@"; locate
  jq -n --arg pn "$pname" --arg pid "$pid" --arg k "$key" --arg iid "$iid" \
    '{project: {name: $pn, page: (if $pid == "" then null else $pid end)}}
     + (if $k == "" then {} else {issue: {key: $k, page: (if $iid == "" then null else $iid end)}} end)'
  ;;
read)
  [ $# -ge 1 ] || usage
  resolve "$@"; locate
  printf '# Project note: %s\n\n' "$pname"
  if [ -n "$pid" ]; then ntn pages get "$pid"; else echo "(no note yet)"; fi
  if [ -n "$key" ]; then
    printf '\n# Issue note: %s\n\n' "$ititle"
    if [ -n "$iid" ]; then ntn pages get "$iid"; else echo "(no note yet)"; fi
  fi
  ;;
create)
  [ $# -ge 1 ] || usage
  resolve "$@"; locate; ensure
  url "$target"; echo
  ;;
append)
  [ $# -ge 1 ] || usage
  body=$(cat)
  [ -n "$body" ] || die "nothing to append: pass Markdown on stdin"
  resolve "$@"; locate; ensure
  insert "$target" "$body"
  url "$target"; echo
  ;;
*) usage ;;
esac
