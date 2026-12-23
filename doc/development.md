# Development

The root `main.go` starts the CLI and maps errors to process exit codes. Tests live alongside the code they exercise.

| Directory | Responsibility |
| --- | --- |
| `internal/cli` | Argument parsing and command dispatch |
| `internal/ai` | Prompt construction, response validation and regeneration |
| `internal/provider` | API clients, credentials, model discovery and Codex CLI |
| `internal/config` | Interactive setup and settings menus |
| `internal/plugin` | Plugin definitions and local help lookup |
| `internal/redact` | Mask common credentials in local context and debug output |
| `internal/runner` | Command review, editing, copying, execution and failure handling |
| `internal/menu` | Terminal rendering and keyboard navigation |
| `internal/settings` | Configuration types, execution modes, YAML reads and atomic writes |
| `internal/shell` | Command policy, pipeline handling, environment filtering and help capture |
| `internal/testutil` | Shared test fixtures for mock providers, local tools and menu input |
| `examples/plugins` | Example plugin definitions |

Use the `dev` branch for day-to-day work. Run `go test ./...` and `go vet ./...`. Tests use a simulated Codex executable and a local mock provider and require no API key.

## Vulnerability checks

Run `bash .github/govulncheck.sh` from the repository root with a current stable Go toolchain. The suggested Go toolchain in `go.mod` also applies to local scans. The script installs a pinned [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) in a temporary directory and queries the Go vulnerability database. It scans the source for macOS and Linux on AMD64 and ARM64 with CGO disabled, matching the release builds.

CI runs tests and scans on Ubuntu. The scan runs on pushes to `dev`, pull requests targeting `dev` or `main` and release tags. A failed scan or a known vulnerability in reachable code blocks publication. Review the affected symbols and suggested fixes in the job log, then rerun the scan after updating the dependency or Go toolchain.

[Argless usage](../README.md) · [Documentation](README.md)
