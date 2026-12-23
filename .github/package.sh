#!/usr/bin/env bash
set -euo pipefail

out=${1:?Specify a new output directory}
tag=${2:?Specify a release tag such as v1.2.3}
if [[ ! "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "Expected a release tag in vMAJOR.MINOR.PATCH format" >&2
  exit 1
fi
mkdir "$out"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
# Collect only tracked project files and the license documents. Include
# dependencies so the source can be built without a module proxy.
src="$stage/argless-$tag"
mkdir "$src"
git ls-files -z -- .github .gitignore README.md CONTRIBUTING.md SECURITY.md doc examples go.mod go.sum internal main.go |
  tar -cf - --null -T - | tar -xf - -C "$src"
cp LICENSE NOTICE "$src/"
go mod vendor -o "$src/vendor"
bash .github/notices.sh > "$src/THIRD_PARTY_NOTICES.txt"
tar -czf "$out/argless_source.tar.gz" -C "$stage" "argless-$tag"

for os in darwin linux; do
  for arch in amd64 arm64; do
    export CGO_ENABLED=0 GOOS="$os" GOARCH="$arch"
    bash .github/notices.sh > "$stage/THIRD_PARTY_NOTICES.txt"
    go build -trimpath -ldflags="-s -w -X github.com/fish0373/argless/internal/cli.version=${tag#v}" -o "$stage/argless" .
    tar -czf "$out/argless_${os}_${arch}.tar.gz" -C "$stage" argless THIRD_PARTY_NOTICES.txt -C "$src" LICENSE NOTICE
  done
done
cd "$out"
sha256sum *.tar.gz > SHA256SUMS
