#!/bin/sh
# Creates an issue with the title $1 and the body in the file $2, in the GitHub
# repository that RATIONALE_TRACKER_PROJECT names, and prints its number. gh prints
# the new issue's address, which ends with the number.
set -eu
url=$(gh issue create --repo "$RATIONALE_TRACKER_PROJECT" --title "$1" --body-file "$2")
printf '%s\n' "${url##*/}"
