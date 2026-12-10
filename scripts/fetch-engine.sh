#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

# N_m3u8DL-RE is bundled into VidTrawl.app. The default fetches the engine
# for this Mac; "universal" fetches both macOS builds and combines them so a
# universal VidTrawl.app runs on Apple silicon and Intel.
VERSION="v0.6.0-beta"
RELEASE_DATE="20260629"

usage() {
  echo "usage: $0 [host|arm64|x64|universal]" >&2
  exit 2
}

engine_arch() {
  case "$1" in
    arm64) echo "osx-arm64" ;;
    x64) echo "osx-x64" ;;
    *) usage ;;
  esac
}

host_arch() {
  case "$(uname -m)" in
    arm64) echo "arm64" ;;
    x86_64) echo "x64" ;;
    *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
  esac
}

engine_sha() {
  case "$1" in
    arm64) echo "ca181b7e8976564766c34e3cefe48fff409f58289ca970ade062668c01c53918" ;;
    x64) echo "4dab8d256ae3164557f48a3326c8fa60da99e37536ee1589ce6c841180fa8204" ;;
    *) usage ;;
  esac
}

fetch_engine() {
  local arch="$1" dest="$2"
  local plat file url tmp sha
  plat="$(engine_arch "$arch")"
  file="N_m3u8DL-RE_${VERSION}_${plat}_${RELEASE_DATE}.tar.gz"
  url="https://github.com/nilaoda/N_m3u8DL-RE/releases/download/${VERSION}/${file}"
  tmp="$(mktemp -t vidtrawl-engine)"

  echo "Downloading N_m3u8DL-RE ${VERSION} (${plat})"
  curl -fL "$url" -o "$tmp"
  sha="$(engine_sha "$arch")"
  if [ -n "$sha" ]; then
    echo "${sha}  ${tmp}" | shasum -a 256 -c -
  fi
  mkdir -p "$dest"
  tar -xzf "$tmp" -C "$dest"
  rm -f "$tmp"
}

MODE="${1:-host}"
case "$MODE" in
  host) MODE="$(host_arch)" ;;
  arm64|x64|universal) ;;
  *) usage ;;
esac

WORK="$(mktemp -d -t vidtrawl-engine)"
trap 'rm -rf "$WORK"' EXIT

mkdir -p app/bin
if [ "$MODE" = "universal" ]; then
  fetch_engine arm64 "$WORK/arm64"
  fetch_engine x64 "$WORK/x64"
  echo "Combining macOS arm64 and x64 engines"
  lipo -create "$WORK/arm64/N_m3u8DL-RE" "$WORK/x64/N_m3u8DL-RE" -output app/bin/N_m3u8DL-RE
  chmod +x app/bin/N_m3u8DL-RE
  lipo -info app/bin/N_m3u8DL-RE
  app/bin/N_m3u8DL-RE --version
else
  fetch_engine "$MODE" app/bin
  chmod +x app/bin/N_m3u8DL-RE
  if [ "$MODE" = "$(host_arch)" ]; then
    app/bin/N_m3u8DL-RE --version
  else
    lipo -info app/bin/N_m3u8DL-RE
  fi
fi
