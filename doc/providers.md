# Configure a provider

Run `argless init` in a terminal, or open **Provider & Model → Provider** in `argless config` to switch providers.

After model selection, `argless init` asks for [**Execution mode** and **Explain command**](configuration.md). Choose **Ask all** to review commands before execution and **Yes** to see a short explanation before each interactive preview. Setup saves all choices together at the end. Cancelling either menu leaves your previous configuration unchanged.

## Codex CLI with ChatGPT

Install the [Codex CLI](https://developers.openai.com/codex/cli/) and sign in with ChatGPT using `codex login`. Check that `codex login status` reports `Logged in using ChatGPT`. In `argless init` or **Provider & Model → Provider** in `argless config`, choose **Codex CLI (Subscription)**, then use ↑ and ↓ to choose **Default (Codex CLI)** or a model from the signed-in CLI's [model/list](https://learn.chatgpt.com/docs/app-server) catalog. Argless saves the model ID, not the display name. Listing models does not start a generation request. If the catalog is unavailable, you can still select the default or enter an exact model ID manually. Codex checks model access on first use.

Older saved names containing spaces are resolved against the catalog at runtime when there is a unique match. Reselect the model in `argless config` to save its ID and skip this lookup on subsequent commands. Switching providers removes the previous saved API key.

```yaml
provider: codex
model: default
mode: ask_all
```

Argless checks the login before each request. Generation, regeneration and explanations use [codex exec](https://learn.chatgpt.com/docs/non-interactive-mode) with ChatGPT authentication. **There is no API fallback.** Missing tools, API-key logins, quota errors and timeouts fail locally or return an error. API keys, `ARGLESS_BASE_URL` and `ARGLESS_MODEL` do not override this provider. Codex still sends prompts to OpenAI and uses your [plan allowance](https://learn.chatgpt.com/docs/pricing). Check account settings for paid credits or usage-based billing.

Use a recent Codex CLI with `--ignore-user-config` (tested with 0.177.4). Argless runs it in a temporary directory with ephemeral sessions, a read-only sandbox, and shell tools, apps, plugins, hooks and web search disabled. The default model is the CLI built-in default because user configuration is ignored. Only the final message is used. Each invocation has a two-minute timeout. Open **Provider & Model** to see **Login Status**. Select the status to refresh it.

## Claude Code with a Claude subscription

Install the official [Claude Code CLI](https://code.claude.com/docs/en/setup) and sign in directly with your Claude account.

```sh
claude auth login
claude auth status
argless config
```

Choose **Provider & Model → Provider → Claude Code (Subscription)**, or select it during `argless init`. Choose the CLI default, Sonnet, Opus, Haiku or a custom model ID. These shortcuts are not a live account catalog. Claude Code checks availability on first use.

```yaml
provider: claude
model: default
```

Argless checks the local login before each request. It runs `claude -p` in a temporary directory with restricted mode, built-in tools disabled, MCP tools denied and session persistence off. Use a recent CLI supporting `--restricted`. Argless does not store subscription tokens or fall back to an API provider. For API keys, choose **Anthropic (API)** separately.

Prompts go to Anthropic. Your plan limits and [usage credit settings](https://support.claude.com/en/articles/12429409-manage-usage-credits-for-paid-claude-plans) apply. Check your account before using this integration if you want to avoid additional charges.

## API providers

In `argless init`, choose **OpenAI (API)**, **Google Gemini (API)** or **Anthropic (API)**. Argless detects the selected provider's environment variable, prints its name and skips the key prompt. Otherwise, paste the API key without the `Bearer` prefix at the hidden prompt. Argless checks the credential using the provider's model list endpoint and shows the returned model IDs. Use ↑ and ↓ to move through the list, and Enter to select. Both menus end with **Cancel** (press ↑ from the first row). Select it or press Ctrl+C to exit without saving. To use an unlisted model, select **Enter model ID manually...** above Cancel (press ↑ twice from the first row). Submit a blank ID to return to the list. Some listed models may not support Chat Completions. If a check fails, choose another model without re-entering your key. The key must have permission to list models.

Each model check sends a short Chat Completions request and may incur a small charge. The response is never executed. Invalid input or a failed check repeats the relevant prompt. An HTTP 401 during model verification returns you to token entry. Press Ctrl+C to cancel. Existing settings remain unchanged until both checks pass. Verification ignores custom endpoint and model overrides, which still apply at runtime.

| Provider | Environment variable |
| --- | --- |
| [OpenAI](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create) | `OPENAI_API_KEY` |
| [Google Gemini](https://ai.google.dev/gemini-api/docs/api-key) | `GOOGLE_API_KEY` first, then `GEMINI_API_KEY` |
| [Anthropic Claude](https://platform.claude.com/docs/en/cli-sdks-libraries/libraries/openai-sdk) | `ANTHROPIC_API_KEY` |

Argless uses each API provider's Chat Completions endpoint. It stores one active provider, model and optional **plaintext** key in `~/.argless/config.yaml` with owner-only permissions (0600). Successful setup with an environment token removes any previously saved key and never writes the environment token to disk. If verification fails, press Enter to retry the environment token or enter a replacement. Update or unset the invalid environment variable before using the replacement. Use **Provider & Model → Provider** in `argless config` to switch providers without changing execution settings.

Provider environment variables override saved keys. `ARGLESS_MODEL` overrides the model. Without configuration, Argless uses OpenAI and `gpt-4o-mini`. For backward compatibility, `ARGLESS_API_KEY` overrides the OpenAI key when no custom endpoint is set. With a custom endpoint, initialization never sends its key to OpenAI. Setting `ARGLESS_BASE_URL` overrides API provider selection and uses only `ARGLESS_API_KEY` for authentication. Include the API prefix (such as `/v1`) in a custom URL.

[Argless usage](../README.md) · [Documentation](README.md)
