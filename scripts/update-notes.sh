#!/usr/bin/env bash
set -euo pipefail

version="${1:?version is required}"
version="${version#v}"
source="${2:-CHANGELOG.md}"
output="${3:-dist/desktop/CHANGELOG.md}"
released_at="${RELEASED_AT:-$(date -u +%F)}"

mkdir -p "$(dirname -- "$output")"
if grep -Fq "## [${version}]" "$source"; then
  awk -v heading="## [${version}]" '
    index($0, heading) == 1 {
      found = 1
      print
      next
    }
    found && /^## / { exit }
    found { print }
    END {
      if (!found) {
        print "CHANGELOG.md has no " heading " section" > "/dev/stderr"
        exit 1
      }
    }
  ' "$source" >"$output"
else
  awk -v version="$version" -v released_at="$released_at" '
    /^## \[Unreleased\]/ {
      found = 1
      print "## [" version "] - " released_at
      next
    }
    found && /^## / { exit }
    found { print }
    END {
      if (!found) {
        print "CHANGELOG.md has no Unreleased section" > "/dev/stderr"
        exit 1
      }
    }
  ' "$source" >"$output"
fi
