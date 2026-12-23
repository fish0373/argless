# Contributing to Argless

Use `dev` for changes and target it with pull requests. The `main` branch records releases. For a suspected vulnerability, follow [SECURITY.md](SECURITY.md) before opening an issue or pull request.

## Start a change

1. Fork the repository and clone your fork. Add the upstream remote once.
2. Create a branch from the latest upstream `dev`. Use a descriptive name such as `fix/command-preview` or `feature/provider-picker`.

```sh
git remote add upstream https://github.com/fish0373/argless.git
git fetch upstream
git switch -c fix/command-preview upstream/dev
```

Use Go 1.26 or later. The [development guide](doc/development.md) describes the packages and recommended toolchain. Build with `go build -o argless .` and run `./argless --help` to check your local binary.

## Prepare a pull request

- Keep each change focused. Add regression tests next to the affected Go code and update the relevant English documentation.
- Use mock providers and synthetic data. Keep credentials, private hostnames, account IDs, raw debug logs and local configuration out of commits. Check your Git author email before publishing.
- Preserve the command review flow. Document any change to automatic execution, subprocess handling or data sent to a provider.
- Format changed Go files with `gofmt`. Run the following checks from the repository root on macOS or Linux.

```sh
git diff --check
go test -race -count=1 ./...
go vet ./...
bash .github/govulncheck.sh
```

The tests run without a paid AI account. The vulnerability scan requires network access. In the pull request, explain what changed, how to reproduce the original behavior and which checks you ran. Include a sanitized terminal example for visible CLI changes.

## Releases

Maintainers squash the reviewed changes from `dev` into one release commit on `main`. Tag that commit with `vMAJOR.MINOR.PATCH` and merge `main` back into `dev` to keep a shared history. Avoid rebasing published contributor branches.

## License

Contribute only work you have the right to share under [GPL-3.0-only](LICENSE). Identify any third-party material and preserve its license and attribution notices.
