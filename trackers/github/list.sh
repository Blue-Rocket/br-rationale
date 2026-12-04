#!/bin/sh
# Prints each open issue of the GitHub repository that RATIONALE_TRACKER_PROJECT
# names, such as owner/repo, as a line of JSON: its number as the ID, its title, and
# its milestone as the group the item is listed under. It runs gh, which holds the
# credentials.
set -eu
exec gh issue list --repo "$RATIONALE_TRACKER_PROJECT" --state open --limit 1000 \
  --json number,title,state,milestone,labels \
  --jq '.[] | {id: (.number | tostring), title: .title, group: (.milestone.title // "")}'
