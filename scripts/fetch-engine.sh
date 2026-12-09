#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

VERSION="v0.6.0-beta"
case "$(uname -m)" in
  arm64) ARCH="osx-arm64"; SHA256="ca181b7e8976564766c34e3cefe48fff409f58289ca970ade062668c01c53918" ;;
  x86_64) ARCH="osx-x64"; SHA256="" ;;
  *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

FILE="N_m3u8DL-RE_${VERSION}_${ARCH}_20260629.tar.gz"
URL="https://github.com/nilaoda/N_m3u8DL-RE/releases/download/${VERSION}/${FILE}"
TMP="$(mktemp -t vidtrawl-engine)"
trap 'rm -f "$TMP"' EXIT

echo "Downloading N_m3u8DL-RE ${VERSION} (${ARCH})"
curl -fL "$URL" -o "$TMP"

if [ -n "$SHA256" ]; then
  echo "${SHA256}  ${TMP}" | shasum -a 256 -c -
fi

mkdir -p app/bin
tar -xzf "$TMP" -C app/bin
chmod +x app/bin/N_m3u8DL-RE
app/bin/N_m3u8DL-RE --version
