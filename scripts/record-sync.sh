#!/usr/bin/env bash
# Records, in the project's sync record, the br-rationale commit the subtree now holds
# and that commit's tree, so that the sync check can tell an edit made here from one
# that came from br-rationale. Run it from the project's root, on a clean working tree,
# after `git subtree add`, `git subtree pull` or `git subtree push`.
#
#   rationale/scripts/record-sync.sh [<br-rationale commit>]
#
# With no commit, it takes the one the latest subtree add or pull of the directory
# names. After `git subtree push`, pass the commit the push sent, which
# `git subtree split --prefix=<dir>` prints.
set -euo pipefail
if ! read -r dir record < <(python3 -I -c 'import json; s=json.load(open("rationale.json"))["subtree"]; print(s["dir"].rstrip("/"), s["record"])' 2>/dev/null); then
  echo "rationale.json at the current directory names no subtree; run this from the project's root after configuring \"subtree\"" >&2
  exit 1
fi
if [ -n "$(git status --porcelain -- "$dir")" ]; then
  echo "$dir/ has changes that are not committed; commit them first" >&2
  exit 1
fi
commit=${1:-$(git log -1 --format=%B --grep="^git-subtree-dir: $dir\$" | sed -n 's/^git-subtree-split: *//p' | head -1)}
if [ -z "$commit" ]; then
  echo "no subtree add or pull of $dir/ found in git log; pass the br-rationale commit" >&2
  exit 1
fi
commit=$(git rev-parse --verify "$commit^{commit}" 2>/dev/null || printf '%s' "$commit")
tree=$(git rev-parse "HEAD:$dir")
if git cat-file -e "$commit^{tree}" 2>/dev/null; then
  upstream=$(git rev-parse "$commit^{tree}")
  if [ "$upstream" != "$tree" ]; then
    echo "$dir/ holds tree $tree, and br-rationale $commit holds $upstream: they differ, so $dir/ is not that commit" >&2
    exit 1
  fi
else
  echo "br-rationale $commit is not in this repository, so its tree is not compared" >&2
fi
printf 'commit %s\ntree %s\n' "$commit" "$tree" > "$record"
echo "recorded br-rationale $commit, tree $tree, in $record"
