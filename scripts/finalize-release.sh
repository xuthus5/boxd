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
if [[ "${channel}" == "nightly" && "${tag}" != "nightly" ]]; then
  echo "nightly channel must use the nightly tag" >&2
  exit 2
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
    ([.[] | select(.tag_name == $tag and (.draft | not))] | sort_by(.created_at // "") | last)
    // ([.[] | select(.tag_name == $tag)] | sort_by(.created_at // "") | last)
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

write_release_json_by_id() {
  local id="$1"
  local destination="$2"
  gh api "repos/${GH_REPO}/releases/${id}" | jq '.' > "${destination}"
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

delete_release_assets() {
  local id="$1"
  local assets_json asset_id
  assets_json="$(gh api --paginate "repos/${GH_REPO}/releases/${id}/assets?per_page=100" | jq -s 'add // []')"
  while IFS= read -r asset_id; do
    if [[ -n "${asset_id}" ]]; then
      gh api --method DELETE "repos/${GH_REPO}/releases/assets/${asset_id}" >/dev/null
    fi
  done < <(jq -r '.[].id' <<<"${assets_json}")
}

cleanup_legacy_nightly_releases() {
  local releases_json release_id release_tag encoded_tag
  releases_json="$(list_releases_json)"
  while IFS=$'\t' read -r release_id release_tag; do
    [[ -n "${release_id}" ]] || continue
    echo "Removing legacy nightly release ${release_tag:-${release_id}}"
    gh api --method DELETE "repos/${GH_REPO}/releases/${release_id}" >/dev/null
    if [[ -n "${release_tag}" ]]; then
      encoded_tag="$(jq -rn --arg tag "${release_tag}" '$tag | @uri')"
      gh api --method DELETE "repos/${GH_REPO}/git/refs/tags/${encoded_tag}" >/dev/null 2>&1 || true
    fi
  done < <(jq -r '
    .[] | select(
      (((.tag_name // "") | startswith("untagged-")) and ((.tag_name // "") != "nightly"))
      or (((.name // "") == "BOXD Nightly") and ((.tag_name // "") != "nightly"))
    ) | [.id, (.tag_name // "")] | @tsv
  ' <<<"${releases_json}")
}

cleanup_duplicate_nightly_releases() {
  local keep_id="$1"
  local releases_json release_id
  releases_json="$(list_releases_json)"
  while IFS= read -r release_id; do
    [[ -n "${release_id}" && "${release_id}" != "${keep_id}" ]] || continue
    echo "Removing duplicate nightly release ${release_id}"
    gh api --method DELETE "repos/${GH_REPO}/releases/${release_id}" >/dev/null
  done < <(jq -r --arg tag "nightly" --argjson keep "${keep_id}" \
    '.[] | select(.tag_name == $tag and .id != $keep) | .id' <<<"${releases_json}")
}

prepare_nightly_release() {
  local release_json release_id
  release_json="$(resolve_release_json "${tag}")"
  if [[ -z "${release_json}" ]]; then
    echo "Creating release ${tag}"
    release_json="$(
      jq -n \
        --arg tag "${tag}" \
        --arg commit "${commit}" \
        '{
          tag_name: $tag,
          target_commitish: $commit,
          name: "BOXD Nightly",
          body: "",
          draft: false,
          prerelease: true,
          make_latest: "false",
          generate_release_notes: false
        }' | gh api --method POST "repos/${GH_REPO}/releases" --input -
    )"
  else
    release_id="$(jq -r '.id' <<<"${release_json}")"
    echo "Clearing release notes and assets for ${tag}"
    jq -n '{
      name: "BOXD Nightly",
      body: "",
      draft: false,
      prerelease: true,
      make_latest: "false"
    }' | gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
    delete_release_assets "${release_id}"
  fi
  release_id="$(jq -r '.id' <<<"${release_json}")"
  cleanup_duplicate_nightly_releases "${release_id}"
  write_release_json_by_id "${release_id}" "${work}/release-before.json"
}

if [[ "${channel}" == "nightly" ]]; then
  cleanup_legacy_nightly_releases
  prepare_nightly_release
  release_id="$(jq -r '.id' "${work}/release-before.json")"
fi

if [[ -n "${local_assets}" ]]; then
  if [[ ! -f "${local_assets}/artifacts.json" ]]; then
    echo "missing GoReleaser artifact index: ${local_assets}/artifacts.json" >&2
    exit 1
  fi
  while IFS=$'\t' read -r name path; do
    case "${name}" in
      checksums.txt|boxd-manifest.json) continue ;;
    esac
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
  if [[ "${channel}" == "nightly" ]]; then
    echo "Uploading release assets to ${tag}"
    gh release upload "${tag}" "${raw_assets}"/* --clobber
    write_release_json_by_id "${release_id}" "${work}/release-before.json"
  else
    echo "Uploading release assets to draft ${tag}"
    gh release upload "${tag}" "${raw_assets}"/* --clobber
    write_release_json "${tag}" "${work}/release-before.json"
    release_id="$(jq -r '.id' "${work}/release-before.json")"
  fi
  cp -f "${raw_assets}"/* "${downloaded}/"
  echo "Using uploaded local assets for ${tag}"
else
  echo "Downloading attached assets for ${tag}"
  gh release download "${tag}" --dir "${downloaded}" --clobber
  if [[ "${channel}" == "nightly" ]]; then
    write_release_json_by_id "${release_id}" "${work}/release-before.json"
  else
    write_release_json "${tag}" "${work}/release-before.json"
  fi
  release_id="$(jq -r '.id' "${work}/release-before.json")"
fi

normalize_release_json "${tag}" "${work}/release-before.json"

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
if [[ "${channel}" == "nightly" ]]; then
  gh release upload "${tag}" \
    "${generated}/boxd-manifest.json" \
    "${generated}/checksums.txt" \
    --clobber
  write_release_json_by_id "${release_id}" "${work}/release-final.json"
else
  gh release upload "${tag}" \
    "${generated}/boxd-manifest.json" \
    "${generated}/checksums.txt" \
    --clobber
  write_release_json "${tag}" "${work}/release-final.json"
fi
normalize_release_json "${tag}" "${work}/release-final.json"
cp -f "${generated}/boxd-manifest.json" "${generated}/checksums.txt" "${downloaded}/"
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
if [[ "${channel}" == "nightly" ]]; then
  jq -Rs '{body: ., name: "BOXD Nightly", draft: false, prerelease: true, make_latest: "false"}' \
    "${generated}/release-notes.md" | \
    gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
else
  jq -Rs '{body: .}' "${generated}/release-notes.md" | \
    gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
  if [[ "$(jq -r '.prerelease // false' "${work}/release-final.json")" == "true" ]]; then
    jq -n --arg tag "${tag}" --arg commit "${commit}" '{
      tag_name: $tag,
      target_commitish: $commit,
      draft: false
    }' | gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
  else
    jq -n --arg tag "${tag}" --arg commit "${commit}" '{
      tag_name: $tag,
      target_commitish: $commit,
      draft: false,
      make_latest: "true"
    }' | gh api --method PATCH "repos/${GH_REPO}/releases/${release_id}" --input - >/dev/null
  fi
  write_release_json "${tag}" "${work}/release-published.json"
  published_tag="$(jq -r '.tag_name // empty' "${work}/release-published.json")"
  if [[ "${published_tag}" != "${tag}" ]]; then
    echo "published release tag is ${published_tag:-unknown}, expected ${tag}" >&2
    exit 1
  fi
fi
echo "Release ${tag} is published"
