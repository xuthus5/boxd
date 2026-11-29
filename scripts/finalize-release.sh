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
fi

echo "Downloading attached assets for ${tag}"
gh release download "${tag}" --dir "${downloaded}" --clobber
gh api "repos/${GH_REPO}/releases/tags/${tag}" > "${work}/release-before.json"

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

gh api "repos/${GH_REPO}/releases/tags/${tag}" > "${work}/release-final.json"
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
gh release edit "${tag}" --notes-file "${generated}/release-notes.md"
if [[ "${channel}" == "stable" ]]; then
  if [[ "$(jq -r '.prerelease // false' "${work}/release-final.json")" == "true" ]]; then
    gh release edit "${tag}" --draft=false
  else
    gh release edit "${tag}" --draft=false --latest
  fi
else
  gh release edit "${tag}" --draft=false
fi
echo "Release ${tag} is published"
