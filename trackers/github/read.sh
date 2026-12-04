#!/bin/sh
# Prints the issue whose number is $1, in the GitHub repository that
# RATIONALE_TRACKER_PROJECT names, as Markdown: "# <title>", a blank line, and its
# body.
set -eu
exec gh issue view "$1" --repo "$RATIONALE_TRACKER_PROJECT" --json title,body \
  --jq '"# \(.title)\n\n\(.body)"'
