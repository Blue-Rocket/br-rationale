#!/usr/bin/env bash
# Publishes a release commit's builds, from dist/, as the GitHub release the launcher
# downloads from.
#
# Usage: scripts/publish.sh [commit]          (default HEAD)
#
# Everything published is read from the commit named: the version in VERSION, the
# hashes in checksums.txt, which every build in dist/ must match, and the repository
# that release-url.txt names. It creates the release v<version> at that commit, which
# must already be on origin/main, uploads the five builds, and then downloads each
# back and checks it, since a release that serves something other than what the
# commit's hashes name is the one failure a user would meet and the maintainer would
# not. It needs gh, signed in with the right to make releases in that repository.
# Publishing without rerunning scripts/release.sh for that version is refused,
# because dist/ then does not match the commit's hashes.
set -euo pipefail
cd "$(dirname "$0")/.."

commit="$(git rev-parse --verify "${1:-HEAD}^{commit}")"
version="$(git show "$commit:VERSION" | tr -d '[:space:]')"
base="$(git show "$commit:release-url.txt" | grep -v '^#' | head -1 | tr -d '[:space:]')"
repo="${base#https://github.com/}"
repo="${repo%/releases/download}"
[[ "$repo" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo "release-url.txt names '$base', which is not https://github.com/<owner>/<name>/releases/download" >&2; exit 1; }
tag="v${version}"

sha256() {
  if command -v sha256sum > /dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

# check_builds <dir> checks every line of the commit's checksums.txt against <dir>,
# which must hold each build it names and no other.
check_builds() {
  local d="$1" sum name n=0
  while read -r sum name; do
    case "$sum" in \#*|"") continue ;; esac
    [[ "$name" == "rationale_${version}_"* ]] || { echo "  checksums.txt names $name, which is not a build of $version" >&2; return 1; }
    [ "$(sha256 "$d/$name" 2>/dev/null || true)" = "$sum" ] || { echo "  $name does not match its hash; rerun scripts/release.sh $version" >&2; return 1; }
    n=$((n + 1))
  done < <(git show "$commit:checksums.txt")
  [ "$n" -eq 5 ] || { echo "  checksums.txt names $n builds, not five" >&2; return 1; }
  [ "$(find "$d" -maxdepth 1 -type f -name 'rationale_*' | wc -l | tr -d ' ')" -eq 5 ] || { echo "  $d holds builds checksums.txt does not name" >&2; return 1; }
}

# A build made with any toolchain but the one the commit's go.mod pins could not be
# reproduced from the commit, so publishing refuses it.
toolchain="$(git show "$commit:go.mod" | sed -n 's/^toolchain //p')"
[ -n "$toolchain" ] || { echo "go.mod at $commit pins no toolchain" >&2; exit 1; }
check_toolchain() {
  local f built
  for f in "$1"/rationale_*; do
    built="$(go version "$f" | awk '{print $NF}')"
    [ "$built" = "$toolchain" ] || { echo "  $(basename "$f") was built with $built, and go.mod pins $toolchain; rerun scripts/release.sh $version" >&2; return 1; }
  done
}

[ -d dist ] || { echo "no dist/; run scripts/release.sh $version first" >&2; exit 1; }
echo "checking dist/ against checksums.txt at $(git rev-parse --short "$commit"):"
check_builds dist
check_toolchain dist
echo "  all five match, built with $toolchain"

git fetch -q origin main
git merge-base --is-ancestor "$commit" origin/main || { echo "$commit is not on origin/main; push it first, so that the release's source can be fetched" >&2; exit 1; }
if gh release view "$tag" --repo "$repo" > /dev/null 2>&1; then
  echo "$repo already has a release $tag; a rebuilt release takes the next version" >&2
  exit 1
fi

gh release create "$tag" --repo "$repo" --target "$commit" --title "br-rationale ${version}" \
  --notes "The rationale command ${version}, built by scripts/release.sh from ${commit}. bin/rationale checks each build against checksums.txt in that commit." \
  dist/rationale_*

echo "verifying what ${repo} serves for ${tag}:"
fetched="$(mktemp -d)"
trap 'rm -rf "$fetched"' EXIT
gh release download "$tag" --repo "$repo" --dir "$fetched"
check_builds "$fetched"
check_toolchain "$fetched"
echo "published and verified ${tag} in ${repo}, at ${commit:0:12}"
