#!/bin/sh
# render.sh <tag> <checksums.txt> - render cell.rb from the template and release checksums
set -eu

tag="${1:?usage: render.sh <tag> <checksums.txt>}"
checksums="${2:?usage: render.sh <tag> <checksums.txt>}"
template="$(cd "$(dirname "$0")" && pwd)/cell.rb.template"

sha() {
  name="$1"
  value="$(awk -v n="$name" '$2 == n {print $1}' "$checksums")"
  if [ -z "$value" ]; then
    echo "render.sh: no sha256 for $name in $checksums" >&2
    exit 1
  fi
  printf '%s' "$value"
}

version="${tag#v}"
darwin_arm64="$(sha cell_Darwin_arm64.tar.gz)"
darwin_x86_64="$(sha cell_Darwin_x86_64.tar.gz)"
linux_arm64="$(sha cell_Linux_arm64.tar.gz)"
linux_x86_64="$(sha cell_Linux_x86_64.tar.gz)"

sed \
  -e "s/{{TAG}}/$tag/g" \
  -e "s/{{VERSION}}/$version/g" \
  -e "s/{{DARWIN_ARM64_SHA256}}/$darwin_arm64/g" \
  -e "s/{{DARWIN_X86_64_SHA256}}/$darwin_x86_64/g" \
  -e "s/{{LINUX_ARM64_SHA256}}/$linux_arm64/g" \
  -e "s/{{LINUX_X86_64_SHA256}}/$linux_x86_64/g" \
  "$template"
