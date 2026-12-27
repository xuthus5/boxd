#!/usr/bin/env bash
set -euo pipefail

channel="${1:?release channel is required: stable or nightly}"
tag="${2:-}"

if [[ "${channel}" != "stable" && "${channel}" != "nightly" ]]; then
  echo "unsupported release channel: ${channel}" >&2
  exit 2
fi
if [[ -z "${tag}" ]]; then
  if [[ "${channel}" == "stable" ]]; then
    tag="${GITHUB_REF_NAME:?GITHUB_REF_NAME is required}"
  else
    echo "nightly finalization needs its immutable release tag" >&2
    exit 2
  fi
fi
if [[ "${channel}" == "nightly" && "${tag}" != v0.0.0-nightly.* ]]; then
  echo "nightly tags must use the v0.0.0-nightly.<run>.<attempt> format" >&2
  exit 2
fi

export GH_REPO="${GH_REPO:-${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is required}}"
for required in gh jq sha256sum; do
  if ! command -v "${required}" >/dev/null 2>&1; then
    echo "${required} is required to finalize a release" >&2
    exit 1
  fi
done

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
work="${root}/dist/release-finalize/${tag//\//-}"
generated="${work}/generated"
downloaded="${work}/assets"
case "${work}" in
  "${root}"/dist/release-finalize/*) ;;
  *) echo "refusing to clean unexpected release work directory: ${work}" >&2; exit 1 ;;
esac
rm -rf -- "${work}"
mkdir -p "${generated}" "${downloaded}"

published_at="${PUBLISHED_AT:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
version="${VERSION:-${tag}}"
commit="${GITHUB_SHA:-$(git rev-parse HEAD)}"
image="${CONTAINER_IMAGE:-ghcr.io/${GH_REPO,,}}"

list_releases_json() {
  gh api --paginate "repos/${GH_REPO}/releases?per_page=100" | jq -s 'add // []'
}

resolve_release_json() {
  local target_tag="$1"
  local response
  if response="$(gh api "repos/${GH_REPO}/releases/tags/${target_tag}" 2>/dev/null)"; then
    printf '%s\n' "${response}"
    return 0
  fi
  response="$(list_releases_json)"
  jq -c --arg tag "${target_tag}" '
    ([.[] | select(.tag_name == $tag)] | sort_by(.created_at // "") | last)
    // empty
  ' <<<"${response}"
}

write_release_json() {
  local target_tag="$1"
  local destination="$2"
  local response
  response="$(resolve_release_json "${target_tag}")"
  if [[ -z "${response}" ]]; then
    echo "release ${target_tag} could not be resolved" >&2
    exit 1
  fi
  jq '.' <<<"${response}" > "${destination}"
}

normalize_release_json() {
  local target_tag="$1"
  local file="$2"
  local tmp="${file}.tmp"
  jq --arg tag "${target_tag}" '
    .tag_name = $tag |
    .assets |= map(
      .browser_download_url |=
        (if test("/releases/download/[^/]+/") then
           sub("/releases/download/[^/]+/"; "/releases/download/" + ($tag | @uri) + "/")
         else . end)
    )
  ' "${file}" > "${tmp}"
  mv -f -- "${tmp}" "${file}"
}

release_json="$(resolve_release_json "${tag}")"
if [[ -z "${release_json}" ]]; then
  echo "release ${tag} does not exist; run the build and upload jobs first" >&2
  exit 1
fi
jq '.' <<<"${release_json}" > "${work}/release-before.json"
normalize_release_json "${tag}" "${work}/release-before.json"
release_id="$(jq -r '.id' "${work}/release-before.json")"

echo "Downloading attached assets for ${tag}"
gh release download "${tag}" --repo "${GH_REPO}" --dir "${downloaded}" --clobber
if [[ ! -f "${downloaded}/SHA256SUMS" ]]; then
  echo "release ${tag} is missing SHA256SUMS from the MyGo desktop builds" >&2
  exit 1
fi
(
  cd "${downloaded}"
  sha256sum -c --ignore-missing SHA256SUMS
)

go run ./cmd/release-notes manifest \
  --release-json "${work}/release-before.json" \
  --assets "${downloaded}" \
  --out-dir "${generated}" \
  --repository "${GH_REPO}" \
  --version "${version}" \
  --commit "${commit}" \
  --channel "${channel}" \
  --published-at "${published_at}" \
  --container-image "${image}"

echo "Uploading manifest and checksums"
go run ./cmd/release-notes mysums \
  --assets "${downloaded}" \
  --out "${generated}/SHA256SUMS"
gh release upload "${tag}" \
  "${generated}/SHA256SUMS" \
  "${generated}/boxd-manifest.json" \
  "${generated}/checksums.txt" \
  --clobber
write_release_json "${tag}" "${work}/release-final.json"
normalize_release_json "${tag}" "${work}/release-final.json"
cp -f "${generated}/SHA256SUMS" "${generated}/boxd-manifest.json" "${generated}/checksums.txt" "${downloaded}/"

go run ./cmd/release-notes render \
  --release-json "${work}/release-final.json" \
  --assets "${downloaded}" \
  --repository "${GH_REPO}" \
  --version "${version}" \
  --commit "${commit}" \
  --channel "${channel}" \
  --published-at "${published_at}" \
  --container-image "${image}" \
  --verify-urls \
  --out "${generated}/release-notes.md"

echo "Updating release notes"
if [[ "${channel}" == "nightly" ]]; then
  jq -Rs --arg name "BOXD Nightly ${version}" '{
    body: .,
    name: $name,
    draft: false,
    prerelease: true,
    make_latest: "false"
  }' "${generated}/release-notes.md" |
    gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
else
  prerelease=false
  if [[ "${version#v}" == *-* ]]; then
    prerelease=true
  fi
  if [[ "${prerelease}" == "true" ]]; then
    jq -Rs '{
      body: .,
      draft: false,
      prerelease: true,
      make_latest: "false"
    }' "${generated}/release-notes.md" |
      gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
  else
    jq -Rs '{
      body: .,
      draft: false,
      prerelease: false,
      make_latest: "true"
    }' "${generated}/release-notes.md" |
      gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
  fi
fi

write_release_json "${tag}" "${work}/release-published.json"
published_tag="$(jq -r '.tag_name // empty' "${work}/release-published.json")"
if [[ "${published_tag}" != "${tag}" ]]; then
  echo "published release tag is ${published_tag:-unknown}, expected ${tag}" >&2
  exit 1
fi
if [[ "$(jq -r '.draft // false' "${work}/release-published.json")" != "false" ]]; then
  echo "release ${tag} is still a draft" >&2
  exit 1
fi
echo "Release ${tag} is published"
