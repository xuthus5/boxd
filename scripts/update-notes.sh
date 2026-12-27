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
  section_body() {
    awk -v heading="$1" '
      index($0, heading) == 1 {
        found = 1
        next
      }
      found && /^## / { exit }
      found { print }
    ' "$source"
  }
  body="$(section_body "## [Unreleased]")"
  if [[ -z "$(printf '%s' "$body" | tr -d '[:space:]')" ]]; then
    fallback="$(awk '
      /^## \[Unreleased\]/ {
        unreleased = 1
        next
      }
      unreleased && /^## \[/ {
        print
        exit
      }
    ' "$source")"
    if [[ -z "$fallback" ]]; then
      echo "CHANGELOG.md has no notes for ${version}" >&2
      exit 1
    fi
    body="$(section_body "$fallback")"
  fi
  if [[ -z "$(printf '%s' "$body" | tr -d '[:space:]')" ]]; then
    echo "CHANGELOG.md has no notes for ${version}" >&2
    exit 1
  fi
  {
    printf '## [%s] - %s\n\n' "$version" "$released_at"
    printf '%s\n' "$body"
  } >"$output"
fi
