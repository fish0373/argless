# Plugins

Argless checks the first argument after any `--print` flag for an executable on `PATH`. Shell aliases are not expanded. By default it tries `--help`, `-help`, `-h` and `-H`, then the local manual. Flags can have side effects. Use trusted programs or skip lookup with `argless ask`.

The provider receives your request and up to 24,000 characters of help or plugin text. If the first response with help is `UNSURE`, Argless retries generation once without help. This can use additional quota.

Use `~/.argless/plugins/<program>.yaml` to customize the help sent with a request. For example, save this as `~/.argless/plugins/awk.yaml` to describe local file conventions without probing `awk`.

```yaml
usage: |-
  Use portable awk syntax.
  Sales reports are tab-separated with a header.
  Column 3 contains the amount.
```

For a custom CLI that provides help through a subcommand, adapt [the myctl plugin](../examples/plugins/myctl.yaml).

```yaml
usage: |-
  myctl jobs list --team <team> [--status running|failed]
  List jobs for a team, optionally filtered by status.
helpArgs: [jobs, list, -h]
```

- Set only `usage` to supply static text without executing a help command.
- Set `helpArgs` to run the named tool with those arguments directly, without a shell. The example runs `myctl jobs list -h`. Use `["-h"]` for `myctl -h`.
- With both fields, Argless sends the static text followed by the help output. If lookup fails, it uses the static text or stops if none is available.

A plugin replaces default probing. It cannot authorize execution. Delete the file to restore automatic lookup.

[Argless usage](../README.md) · [Documentation](README.md)
