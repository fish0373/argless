# Install Argless

Argless supports macOS and Linux on AMD64 and ARM64. Run `uname -s` and `uname -m` to identify your platform.

## Homebrew

Run these commands once to add the tap and install Argless. Skip the trust step if your Homebrew version predates it.

```sh
brew tap fish0373/argless
brew trust --formula fish0373/argless/argless
brew install argless
argless --version
```

Homebrew verifies the SHA-256 checksum and installs the prebuilt binary for your platform. You do not need Go. To upgrade, run `brew update` followed by `brew upgrade argless`.

## Release binaries

Choose an archive from [GitHub Releases](https://github.com/fish0373/argless/releases) matching your OS and architecture. Use `darwin` for macOS and `linux` for Linux. Choose `amd64` for x86-64 or `arm64` for Apple Silicon and other ARM64 systems. Compare the archive's SHA-256 checksum with the entry in `SHA256SUMS` before extracting it. Place the extracted `argless` executable in a directory on your `PATH`.

Run `argless --version` or `argless -v` to check the installed version. Each release archive includes `LICENSE` (GNU GPL version 3 only), `NOTICE` (project attribution) and `THIRD_PARTY_NOTICES.txt` (Go and dependency notices).

## Build from source

Download `argless_source.tar.gz` from the same release as the binary and verify it against `SHA256SUMS`. The archive contains the source, build scripts and vendored Go dependencies. Extract it and enter the `argless-vX.Y.Z` directory. You can also use a Git checkout.

From the project root, install with Go 1.26 or later. Make sure the Go binary directory (`go env GOBIN`, or usually `$(go env GOPATH)/bin` when unset) is on your `PATH`.

```sh
go install .
argless --help
```

In `argless init`, choose [Codex CLI with ChatGPT](providers.md#codex-cli-with-chatgpt) or an [API provider](providers.md#api-providers), then select a model. Run `argless config` to change these settings later.

For an offline build from the source archive, use an installed Go toolchain that meets the minimum version. Run the following from the extracted directory.

```sh
GOTOOLCHAIN=local GOPROXY=off go build -mod=vendor -o argless .
```

From a Git checkout, run `go build -o argless .` and use `./argless` in the examples. The compiled binary runs without Go. Local builds display `argless version dev`.

[Argless usage](../README.md) · [Documentation](README.md)
