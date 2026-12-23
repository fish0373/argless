#!/usr/bin/env bash
set -euo pipefail

# Build the scanner for the host before selecting cross-compilation targets.
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
GOBIN="$bin" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0

status=0
for os in darwin linux; do
  for arch in amd64 arm64; do
    echo "Scanning $os/$arch"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "$bin/govulncheck" ./... || status=1
  done
done
exit "$status"
