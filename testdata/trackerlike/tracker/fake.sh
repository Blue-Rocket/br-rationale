#!/bin/sh
# A tracker for the tests, served from files: each open item is open/<id>.md and each
# closed one closed/<id>.md, each holding "# <title>", a blank line, and the body.
# It fails every command while the file down exists, as a tracker that cannot be
# reached does.
set -eu
here=$(dirname "$0")
[ -e "$here/down" ] && { echo "the tracker cannot be reached" >&2; exit 1; }
[ "$RATIONALE_TRACKER_PROJECT" = acme/notes ] || { echo "no project acme/notes" >&2; exit 1; }
case "$1" in
list)
  for f in "$here"/open/*.md; do
    [ -e "$f" ] || continue
    id=$(basename "$f" .md)
    title=$(sed -n '1s/^# //p' "$f" | sed 's/\\/\\\\/g; s/"/\\"/g')
    printf '{"id": "%s", "title": "%s"}\n' "$id" "$title"
  done ;;
read)
  for d in open closed; do
    [ -e "$here/$d/$2.md" ] && exec cat "$here/$d/$2.md"
  done
  echo "no item $2" >&2; exit 1 ;;
create)
  n=$(ls "$here"/open "$here"/closed | grep -c '\.md$' || true)
  id=$((n + 1))
  { printf '# %s\n\n' "$2"; cat "$3"; } > "$here/open/$id.md"
  echo "$id" ;;
*)
  echo "usage: fake.sh list | read <id> | create <title> <body file>" >&2; exit 2 ;;
esac
