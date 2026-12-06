#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "usage: $0 <desktop-binary> <version> <arch>" >&2
  exit 2
fi

exe="$1"
version="${2#v}"
arch="$3"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
if [[ "${exe}" != /* && ! "${exe}" =~ ^[A-Za-z]:[\\/] ]]; then
  exe="${root}/${exe}"
fi
script="${root}/packaging/windows/boxd-desktop.nsi"
icon="${root}/cmd/boxd-desktop/rsrc_windows_amd64.ico"
out_dir="${root}/dist/nsis"
out="${out_dir}/boxd-desktop-windows-${arch}-setup.exe"

if [[ ! -f "${exe}" ]]; then
  echo "desktop binary does not exist: ${exe}" >&2
  exit 1
fi
if [[ ! -f "${icon}" ]]; then
  echo "Windows icon does not exist: ${icon}" >&2
  exit 1
fi

makensis_bin="${MAKENSIS:-}"
if [[ -z "${makensis_bin}" ]]; then
  if command -v makensis >/dev/null 2>&1; then
    makensis_bin="$(command -v makensis)"
  elif [[ -x "/c/Program Files (x86)/NSIS/makensis.exe" ]]; then
    makensis_bin="/c/Program Files (x86)/NSIS/makensis.exe"
  elif [[ -x "/mnt/c/Program Files (x86)/NSIS/makensis.exe" ]]; then
    makensis_bin="/mnt/c/Program Files (x86)/NSIS/makensis.exe"
  else
    echo "makensis is required to build the Windows installer" >&2
    exit 1
  fi
fi

version_digits="$(printf '%s' "${version%%-*}" | tr -cd '0-9.')"
IFS=. read -r major minor patch build <<<"${version_digits}."
major="${major:-0}"
minor="${minor:-0}"
patch="${patch:-0}"
build="${build:-0}"
version4="${major}.${minor}.${patch}.${build}"

native_path() {
  if command -v cygpath >/dev/null 2>&1; then
    cygpath -w "$1"
  else
    printf '%s' "$1"
  fi
}

mkdir -p "${out_dir}"
echo "building Windows installer ${out} (version ${version4}, ${arch})"
"${makensis_bin}" -V2 -INPUTCHARSET UTF8 \
  -DAPP_VERSION="${version4}" \
  -DAPP_ARCH="${arch}" \
  -DAPP_EXE="$(native_path "${exe}")" \
  -DAPP_ICON="$(native_path "${icon}")" \
  -DAPP_OUT="$(native_path "${out}")" \
  "$(native_path "${script}")"

if [[ ! -s "${out}" ]]; then
  echo "NSIS did not produce ${out}" >&2
  exit 1
fi
echo "created ${out}"
