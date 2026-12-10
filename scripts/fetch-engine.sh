#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

# N_m3u8DL-RE is bundled into VidTrawl. The default fetches the engine for
# this machine; "universal" fetches both macOS builds and combines them for a
# universal VidTrawl.app that runs on Apple silicon and Intel.
#
# Targets: host, universal, osx-arm64, osx-x64, linux-x64, linux-arm64,
#          win-x64, win-arm64
VERSION="v0.6.0-beta"
RELEASE_DATE="20260629"

usage() {
  echo "usage: $0 [host|universal|osx-arm64|osx-x64|linux-x64|linux-arm64|win-x64|win-arm64]" >&2
  exit 2
}

asset_info() {
  case "$1" in
    osx-arm64)   echo "tar osx-arm64 ca181b7e8976564766c34e3cefe48fff409f58289ca970ade062668c01c53918" ;;
    osx-x64)     echo "tar osx-x64 4dab8d256ae3164557f48a3326c8fa60da99e37536ee1589ce6c841180fa8204" ;;
    linux-arm64) echo "tar linux-arm64 17f3c2c2372cbb859bf42e77bf59f7a049e5642fc4f6d234195e70bbea178299" ;;
    linux-x64)   echo "tar linux-x64 2ebcd450594a08c0de0bcd502a80c5d3f89a702a0fa6604199527bb8d6eee4db" ;;
    win-arm64)   echo "zip win-arm64 3a13527812a5f18b9981b3cd6f7f36bd17cd7d76b5f3273281a58354e5fcebd6" ;;
    win-x64)     echo "zip win-x64 3825fd42ee502f98a9378f6fdddb2f7822709f521806214f466db6935c950f1a" ;;
    *) usage ;;
  esac
}

host_target() {
  local os arch
  case "$(uname -s)" in
    Darwin) os="osx" ;;
    Linux) os="linux" ;;
    MINGW*|MSYS*|CYGWIN*) os="win" ;;
    *) echo "unsupported system: $(uname -s)" >&2; exit 1 ;;
  esac
  case "$(uname -m)" in
    arm64|aarch64) arch="arm64" ;;
    x86_64|amd64) arch="x64" ;;
    *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
  esac
  echo "${os}-${arch}"
}

winpath() {
  if command -v cygpath >/dev/null 2>&1; then
    cygpath -w "$1"
  else
    printf '%s' "$1"
  fi
}

fetch_engine() {
  local target="$1" dest="$2"
  local kind plat sha file url tmp
  read -r kind plat sha <<<"$(asset_info "$target")"
  if [ "$kind" = "zip" ]; then
    file="N_m3u8DL-RE_${VERSION}_${plat}_${RELEASE_DATE}.zip"
  else
    file="N_m3u8DL-RE_${VERSION}_${plat}_${RELEASE_DATE}.tar.gz"
  fi
  base="${VIDTRAWL_ENGINE_MIRROR:-https://github.com/nilaoda/N_m3u8DL-RE/releases/download}"
  url="${base}/${VERSION}/${file}"
  tmp="$(mktemp -t vidtrawl-engine)"

  echo "Downloading N_m3u8DL-RE ${VERSION} (${plat})"
  curl -fL "$url" -o "$tmp"
  if command -v sha256sum >/dev/null 2>&1; then
    echo "${sha}  ${tmp}" | sha256sum -c -
  else
    echo "${sha}  ${tmp}" | shasum -a 256 -c -
  fi
  mkdir -p "$dest"
  if [ "$kind" = "zip" ]; then
    if command -v unzip >/dev/null 2>&1; then
      unzip -q "$tmp" -d "$dest"
    elif command -v 7z >/dev/null 2>&1; then
      7z x -y -o"$(winpath "$dest")" "$(winpath "$tmp")" >/dev/null
    else
      powershell -NoProfile -Command "Expand-Archive -LiteralPath '$(winpath "$tmp")' -DestinationPath '$(winpath "$dest")' -Force"
    fi
  else
    tar -xzf "$tmp" -C "$dest"
  fi
  rm -f "$tmp"
}

TARGET="${1:-host}"
if [ "$TARGET" = "host" ]; then
  TARGET="$(host_target)"
fi
if [ "$TARGET" != "universal" ]; then
  asset_info "$TARGET" >/dev/null
fi

WORK="$(mktemp -d -t vidtrawl-engine)"
trap 'rm -rf "$WORK"' EXIT

rm -rf app/bin
mkdir -p app/bin
if [ "$TARGET" = "universal" ]; then
  fetch_engine osx-arm64 "$WORK/arm64"
  fetch_engine osx-x64 "$WORK/x64"
  echo "Combining macOS arm64 and x64 engines"
  lipo -create "$WORK/arm64/N_m3u8DL-RE" "$WORK/x64/N_m3u8DL-RE" -output app/bin/N_m3u8DL-RE
  chmod +x app/bin/N_m3u8DL-RE
  lipo -info app/bin/N_m3u8DL-RE
else
  fetch_engine "$TARGET" app/bin
  chmod +x app/bin/N_m3u8DL-RE* 2>/dev/null || true
fi
ls -lh app/bin
