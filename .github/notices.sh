#!/usr/bin/env bash
set -euo pipefail

# Use the actual build toolchain and module cache, not a separate license list.
printf 'Third-party notices for Argless\n\nThese terms apply to the components named below.\n'
notice() {
  local name=$1 dir=$2 file
  printf '\n=== %s ===\n' "$name"
  cat "$dir/LICENSE"
  for file in NOTICE PATENTS; do
    if [[ -f "$dir/$file" ]]; then
      printf '\n--- %s ---\n' "$file"
      cat "$dir/$file"
    fi
  done
}

goroot=$(go env GOROOT)
# Homebrew places the Go license one directory above libexec.
license_dir=$goroot
if [[ ! -f "$goroot/LICENSE" && "$goroot" == */libexec ]]; then
  license_dir=$goroot/..
fi
notice "Go runtime and standard library ($(go env GOVERSION))" "$license_dir"
if [[ "$license_dir" != "$goroot" && -f "$goroot/PATENTS" ]]; then
  cat "$goroot/PATENTS"
fi

go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' . |
  LC_ALL=C sort -u |
  while read -r module version dir; do
    notice "$module $version" "$dir"
  done
