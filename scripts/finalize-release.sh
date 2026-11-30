#!/usr/bin/env bash
set -euo pipefail

channel="${1:?release channel is required: stable or nightly}"
tag="${2:-}"
local_assets="${3:-}"

if [[ "${channel}" != "stable" && "${channel}" != "nightly" ]]; then
  echo "unsupported release channel: ${channel}" >&2
  exit 2
fi
if [[ -z "${tag}" ]]; then
  if [[ "${channel}" == "nightly" ]]; then
    tag="nightly"
  else
    tag="${GITHUB_REF_NAME:?GITHUB_REF_NAME is required}"
  fi
fi

export GH_REPO="${GH_REPO:-${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is required}}"
for required in gh jq; do
  if ! command -v "${required}" >/dev/null 2>&1; then
    echo "${required} is required to finalize a release" >&2
    exit 1
  fi
done

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
work="${root}/dist/release-finalize/${tag//\//-}"
raw_assets="${work}/raw-assets"
generated="${work}/generated"
downloaded="${work}/assets"
case "${work}" in
  "${root}"/dist/release-finalize/*) ;;
  *) echo "refusing to clean unexpected release work directory: ${work}" >&2; exit 1 ;;
esac
rm -rf -- "${work}"
mkdir -p "${raw_assets}" "${generated}" "${downloaded}"

if [[ -n "${local_assets}" ]]; then
  if [[ ! -f "${local_assets}/artifacts.json" ]]; then
    echo "missing GoReleaser artifact index: ${local_assets}/artifacts.json" >&2
    exit 1
  fi
  while IFS=$'\t' read -r name path; do
    source_path="${path}"
    if [[ "${source_path}" != /* ]]; then
      source_path="${root}/${source_path}"
    fi
    cp -f "${source_path}" "${raw_assets}/${name}"
  done < <(jq -r '.[] | select(.extra.Format != null) | [.name, .path] | @tsv' "${local_assets}/artifacts.json")
  while IFS= read -r -d '' file; do
    cp -f "${file}" "${raw_assets}/$(basename "${file}")"
  done < <(find "${local_assets}/nsis" -maxdepth 1 -type f -name '*.exe' -print0 2>/dev/null)
  asset_count="$(find "${raw_assets}" -mindepth 1 -maxdepth 1 -type f | wc -l)"
  if [[ "${asset_count}" -eq 0 ]]; then
    echo "no release assets found under ${local_assets}" >&2
    exit 1
  fi
  echo "Uploading release assets to draft ${tag}"
  gh release upload "${tag}" "${raw_assets}"/* --clobber
  cp -f "${raw_assets}"/* "${downloaded}/"
  echo "Using uploaded local assets for ${tag}"
else
  echo "Downloading attached assets for ${tag}"
  gh release download "${tag}" --dir "${downloaded}" --clobber
fi

resolve_release_json() {
  local target_tag="$1"
  local response
  if response="$(gh api "repos/${GH_REPO}/releases/tags/${target_tag}" 2>/dev/null)"; then
    printf '%s\n' "${response}"
    return 0
  fi
  response="$(gh api "repos/${GH_REPO}/releases?per_page=100")"
  jq -c --arg tag "${target_tag}" '[.[] | select(.tag_name == $tag)][0] // empty' <<<"${response}"
}

write_release_json() {
  local target_tag="$1"
  local destination="$2"
  local response
  local download_base
  response="$(resolve_release_json "${target_tag}")"
  if [[ -z "${response}" ]]; then
    echo "release ${target_tag} could not be resolved" >&2
    exit 1
  fi
  download_base="https://github.com/${GH_REPO}/releases/download/${target_tag}"
  jq --arg base "${download_base}" \
    '.assets |= map(.browser_download_url = ($base + "/" + .name))' \
    <<<"${response}" > "${destination}"
}

write_release_json "${tag}" "${work}/release-before.json"
release_id="$(jq -r '.id' "${work}/release-before.json")"

published_at="${PUBLISHED_AT:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
version="${VERSION:-${tag}}"
commit="${GITHUB_SHA:-$(git rev-parse HEAD)}"
image="${CONTAINER_IMAGE:-ghcr.io/${GH_REPO,,}}"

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
gh release upload "${tag}" \
  "${generated}/boxd-manifest.json" \
  "${generated}/checksums.txt" \
  --clobber
cp -f "${generated}/boxd-manifest.json" "${generated}/checksums.txt" "${downloaded}/"

write_release_json "${tag}" "${work}/release-final.json"
render_args=(
  --release-json "${work}/release-final.json"
  --assets "${downloaded}"
  --repository "${GH_REPO}"
  --version "${version}"
  --commit "${commit}"
  --channel "${channel}"
  --published-at "${published_at}"
  --container-image "${image}"
)
if [[ "${channel}" == "stable" ]]; then
  render_args+=(--verify-urls)
fi
go run ./cmd/release-notes render "${render_args[@]}" --out "${generated}/release-notes.md"

echo "Updating release notes"
jq -Rs '{body: .}' "${generated}/release-notes.md" | \
  gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
if [[ "${channel}" == "stable" ]]; then
  if [[ "$(jq -r '.prerelease // false' "${work}/release-final.json")" == "true" ]]; then
    jq -n '{draft: false}' | gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
  else
    jq -n '{draft: false, make_latest: "true"}' | gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
  fi
else
  jq -n '{draft: false}' | gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
fi
echo "Release ${tag} is published"
