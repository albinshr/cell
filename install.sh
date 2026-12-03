#!/bin/sh
# Install cell from the latest GitHub release.
set -eu

base="https://github.com/albinshr/cell/releases/latest/download"

case "$(uname -s)" in
  Darwin) os="Darwin" ;;
  Linux) os="Linux" ;;
  *) echo "install.sh: unsupported OS; download an archive from https://github.com/albinshr/cell/releases" >&2; exit 1 ;;
esac

case "$(uname -m)" in
  arm64|aarch64) arch="arm64" ;;
  x86_64|amd64) arch="x86_64" ;;
  *) echo "install.sh: unsupported architecture $(uname -m); see https://github.com/albinshr/cell/releases" >&2; exit 1 ;;
esac

archive="cell_${os}_${arch}.tar.gz"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

curl -fsSL -o "$tmp/$archive" "$base/$archive"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"

if command -v sha256sum >/dev/null; then
  hasher="sha256sum"
else
  hasher="shasum -a 256"
fi

expected="$(awk -v n="$archive" '$2 == n {print $1}' "$tmp/checksums.txt")"
actual="$($hasher "$tmp/$archive" | awk '{print $1}')"
if [ "$expected" != "$actual" ]; then
  echo "install.sh: checksum mismatch for $archive" >&2
  exit 1
fi

dir="${CELL_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$dir"
tar -xzf "$tmp/$archive" -C "$tmp"
install -m 755 "$tmp/cell" "$dir/cell"

echo "Installed $dir/cell"
"$dir/cell" --version

case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "Add $dir to your PATH, e.g. export PATH=\"$dir:\$PATH\"" ;;
esac
