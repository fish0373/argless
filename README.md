# Argless

Describe a task in plain language and Argless suggests a shell command for macOS or Linux. Start with a familiar tool like `find` or `awk`, or let the model choose. By default, you review the command before it runs.

```console
$ argless find 'list all .log files under the current directory'
find . -type f -name '*.log'
Command  [Up/Down] Move  [Enter] Select
> Execute
  Edit
  Edit with AI
  Copy
  Cancel
```

Use ↑ and ↓ to move and Enter to select. **Execute** is highlighted first. Press ↑ to jump to **Cancel**, or use `--print` to get only the suggested command.

> **Privacy** — Argless sends your requests and **Edit with AI** instructions to the selected provider without masking them. Keep passwords, tokens and other sensitive information out of your input. Use environment variable names or placeholders instead.

## Install with Homebrew (recommended)

On macOS or Linux, install Argless with the following command.

```sh
brew install fish0373/argless/argless
```

Homebrew installs a verified prebuilt binary for ARM64 or x86-64. No Go installation is required. See the [installation guide](doc/installation.md) for upgrades and manual installation.

## Quick start

### 1. Initialize Argless

If you use a subscription, sign in first with `claude auth login` or `codex login`. If you use an API provider, have your API key ready.

Start the interactive setup wizard in your terminal.

```sh
argless init
```

Use ↑ and ↓ to move and Enter to confirm each choice.

1. **Provider** — Choose Claude Code or Codex CLI for subscription access. For OpenAI, Google Gemini or Anthropic API access, Argless checks [supported environment variables](doc/providers.md#api-providers) and prompts for a key if needed.
2. **Model** — Select a model or use the subscription CLI’s default.
3. **Execution mode** — Choose **Ask all** to review every command before it runs.
4. **Explain command** — Choose **Yes** to see a short explanation before each interactive command preview.

Argless saves your choices to `~/.argless/config.yaml`. Run `argless config` to change them later.

### 2. Preview your first command

Use `--print` to check that your provider responds without executing the suggested command.

```sh
argless --print find 'list all .go files under the current directory'
```

## Everyday examples

The examples below show possible model responses. With `--print`, the second line is the proposed command. Argless leaves execution to you.

### Find files by name and modification time

```console
$ argless --print find 'show .log files under ./logs modified in the last 24 hours'
find ./logs -type f -name '*.log' -mtime -1
```

The quotes around `'*.log'` let `find` match names in every subdirectory. Without them, your shell could expand the pattern before `find` runs.

### Sum a column with awk

For a tab-separated file with a header, specify the delimiter and which rows to skip.

```console
$ argless --print awk 'sum column 3 of sales.tsv, using tabs as separators and skipping the header'
awk -F '\t' 'NR > 1 { total += $3 } END { print total }' sales.tsv
```

For example, with the following `sales.tsv`, running the proposed command prints `42`.

```text
item	quantity	amount
coffee	2	12
tea	5	30
```

### Search a log without choosing a tool

```console
$ argless --print 'show the last 20 lines containing ERROR in app.log'
grep 'ERROR' app.log | tail -n 20
```

If the first word is also a local program name, use `ask` to skip help lookup. Here, “find” describes the task and the model can choose a text search tool.

```console
$ argless --print ask 'find lines containing timeout in app.log, ignoring case'
grep -i 'timeout' app.log
```

Both `argless --print ask ...` and `argless ask --print ...` preview the command. Unknown options at the start or immediately after `ask` stop the request before contacting AI. Use `argless ask -- ...` for a description that starts with a dash. After the first request word, flags belong to the request, so place `--print` before that word.

Check the installed version with `argless --version` or `argless -v`.

## How to phrase a request

| Input | What Argless sends |
| --- | --- |
| `argless find 'list empty files here'` | The full request, including `find`, plus local help when available. |
| `argless 'show the longest line in app.log'` | The full description. A quoted sentence is a single shell argument. |
| `argless ask 'find duplicate lines in app.log'` | The description after `ask`, without local help. |
| `argless awk` | If `awk` is installed, Argless prompts for the task in an interactive terminal. |

Argless checks the first argument after any `--print` flag for a program on `PATH`. If there is no match, it sends the full description to the model. Local help is optional context, so the model can suggest a different tool. Quote requests containing shell metacharacters.

**Help lookup can run a local program even with `--print`.** Use `ask` to skip lookup or [configure static help](doc/plugins.md). Keep secrets out of requests and help text.

## Review a command

| Action | What happens |
| --- | --- |
| Execute | Run the displayed command. |
| Edit | Open the command in your editor. Save one line and close the editor to review it again. |
| Edit with AI | Send the current command and an additional instruction to AI, then review the revision. |
| Copy | Copy the command to the clipboard and exit without running it. |
| Cancel | Exit without running the command. |

If a command fails, you can **Regenerate with AI**, **Edit**, **Ask AI why it failed** or **Cancel**. Only the AI options send failure details to the provider. Check for partial changes before trying again.

## Change settings

Run `argless config` to switch providers, change the model, adjust the command color or enable debug logs. Under **Argless → Execution mode**, choose **Ask all** (default), **Execute read-only (AI-determined)**, **Execute all** or **Print only**. Use **Ask all** when you want to review every command. AI classifications can be wrong, and **Execute all** can run destructive commands without confirmation.

Enable **Argless → Explain command** to see a short explanation before each interactive command preview.

Argless stores settings in `~/.argless/config.yaml` and [plugins](doc/plugins.md) in `~/.argless/plugins/*.yaml`.

[Configuration guide](doc/configuration.md) · [All documentation](doc/README.md)

For pull requests, see [Contributing](CONTRIBUTING.md). To report a vulnerability, follow the [security policy](SECURITY.md).

## License

Copyright (C) 2026 RongWu (fish0373)

Argless is licensed under the [GNU General Public License, version 3 only](LICENSE) (`GPL-3.0-only`) and comes without warranty. See [NOTICE](NOTICE) for the project notice.

Each [release](https://github.com/fish0373/argless/releases) includes the corresponding source in `argless_source.tar.gz`. Third-party components retain their own licenses, documented in `THIRD_PARTY_NOTICES.txt` in the release archives.
