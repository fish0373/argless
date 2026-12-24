# Edit settings

Run `argless config` to edit multiple settings in one session. Use ↑ and ↓ to move and Enter to select. Boolean settings display **Yes** or **No** and are stored as `true` or `false` in YAML. Each change is saved immediately. When you exit through **End** in the main menu, Argless prints a single save confirmation if you saved any settings. Each section starts on its first option. After you change a setting or cancel a selection, the cursor stays on that setting. Choose **Return** in a submenu to go back one level. Press Ctrl+C to exit at any time. Previously saved changes remain in effect. The menu shows the key source, never the key itself.

- **Provider & Model** lists **Provider** and **Model** first, followed by options specific to the selected provider. Provider labels indicate API or subscription access. Claude Code and Codex CLI display the local login status in green when signed in and red when login cannot be confirmed. OpenAI, Google Gemini and Anthropic show **API key** with its source. Select it to replace the key and verify the current model. API model verification can incur a small charge.
- **Argless** contains **Execution mode**, **Explain command** and **Command color** with a live preview.
- **Debug** contains **Enabled**, **Log requests** and **Log Prompts**. Press Enter to toggle a value. The section stays open after saving. Choose **Return** to go back to the main menu.

Execution and debug settings can be changed offline. Changes are saved immediately after selection or successful verification. Environment overrides still take precedence.

## Configuration file

You can also edit `~/.argless/config.yaml` directly. Use a single YAML mapping. The menu preserves comments, key order and unrelated fields, though spacing may change.

```yaml
provider: codex
model: default
mode: ask_all
commandColor: blue
explainCommand: false
debug:
  enabled: false
  requests: true
  prompt: false  # Prompts can contain sensitive input.
```

## Explain command

Toggle **Argless → Explain command** or set `explainCommand: true`. In `argless init`, **Yes** is highlighted first. If the YAML field is absent, explanations are off. Argless asks the model to explain the command and key flags in the language of your request. The explanation and the command come from the same response.

The explanation appears before the interactive preview, including AI-generated corrections. Only the command goes to the editor, clipboard or shell. Manual edits do not request a new explanation. Print-only mode, `--print` and non-interactive output skip explanations.

## Execution

Select **Argless → Execution mode** in `argless config` or set `mode` in `~/.argless/config.yaml`.

| Menu choice | YAML value | Behavior |
| --- | --- | --- |
| Ask all (default) | `ask_all` | Confirm every generated command. |
| Execute read-only (AI-determined) | `execute_read_only` | Run a command directly only if the model marks it read-only and it passes local checks. |
| Execute all | `execute_all` | Run the initial command without confirmation, including commands that modify or delete data. |
| Print only | `print_only` | Display the command without running it. |

In **Execute read-only (AI-determined)** mode, the same generation request asks for both the command and a boolean `readOnly`. There is no separate classification call. Only an explicit `true` can skip review. Missing or non-boolean classifications require confirmation. Malformed JSON and duplicate fields are rejected.

For example, `grep ERROR app.log` can run directly when classified as read-only. The [find and awk examples](../README.md#everyday-examples) still need confirmation in this mode because they contain quotes. The log pipeline also needs confirmation because it contains a pipe.

The local check accepts simple argument lists for any program name, including custom CLIs. It requires review for explicit executable paths, quotes, pipes, redirection, shell expansions, command chaining and common high-risk operations such as `push`, `kill`, `dd` and `scale`. Ambiguous flags such as `-f` also require review. Eligible commands run directly without a shell. Edited or regenerated commands always require confirmation. The model can misclassify commands and local checks cannot guarantee safety. Use **Ask all** for untrusted tools or sensitive environments.

Use ↑ and ↓ to choose an action and Enter to confirm. **Execute** is selected by default, including after editing. Press ↑ to highlight **Cancel**.

- **Execute** runs the displayed command through the shell.
- **Edit** opens the command in `$VISUAL`, `$EDITOR` or `vi`, in that order. Save a single line and close the editor to review it again. If the edited command fails, you choose whether to share it with the provider. Keep secrets out of commands.
- **Edit with AI** lets you describe a change such as `only include files larger than 10 MB`. Press Enter on a blank line to keep the command without contacting AI. Submitting a change sends the current command (including manual edits), the original request, prior accepted changes and any local help to your provider. Keep secrets out of these inputs. Review the result before executing it or repeat the action to refine it further. If the request fails, the previous command stays available.
- **Copy** copies the command without a trailing newline and exits without executing it. macOS uses `pbcopy`. On Linux, install `wl-copy` for Wayland or `xclip` or `xsel` for X11.
- **Cancel** stops without running the displayed command.

Interactive command previews default to standard blue. In `argless config`, choose **Argless → Command color** and move with ↑ and ↓ to preview a sample command. Enter saves the highlighted color. **Return** keeps the previous setting. In `~/.argless/config.yaml`, `commandColor` accepts `blue`, `green`, `yellow`, `magenta`, `cyan`, `red`, `white` or `none`. Explanations keep the terminal’s default color. Set `NO_COLOR=1` to disable highlighting. Print-only output, redirected output and clipboard text always stay plain.

The `--print` flag and non-terminal streams always prevent execution of generated commands. Local help lookup still runs. Legacy modes `ask` and `print` map to Ask all and Print only. Legacy `autoExecute` and `allow` fields are ignored and removed when you save a new mode.

## Debug logging

Add a `debug` object to `~/.argless/config.yaml`. Debug and prompt logging are off by default. Request metadata defaults to on for compatibility and is only shown when debugging is enabled.

```yaml
debug:
  enabled: true
  requests: true
  prompt: true
```

With `enabled` set, Argless writes diagnostics to stderr, including the tool, help size and execution mode. The `requests` flag controls provider and model details, message counts, HTTP status and timing. Independently, set `prompt` to true to see the outgoing messages in order, including system instructions, local help and user input. This includes the model check during `argless init`. Setting `enabled` to false disables all debug output.

Argless sends your requests and **Edit with AI** instructions to the selected provider without masking them. Keep passwords, tokens and other sensitive information out of your input. Use environment variable names or placeholders instead. This also applies when you regenerate a command.

Argless applies best-effort masking to local help, the current command included in an AI edit, and failure diagnostics before sending them to a provider. Debug logs also apply masking, so logged prompts can differ from the actual requests. Examples include authorization headers, passwords, tokens and credentials in connection URLs. Local commands and terminal error output remain unchanged. Argless rejects generated commands containing the `[REDACTED]` placeholder.

Masking can miss custom formats, truncated values or encoded secrets. It can also hide ordinary text that resembles credentials. Keep secrets out of requests and plugin files, and inspect logs before sharing them. See the [security policy](../SECURITY.md).

[Argless usage](../README.md) · [Documentation](README.md)
