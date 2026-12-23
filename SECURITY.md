# Security policy

## Report a vulnerability

If available, use [GitHub private vulnerability reporting](https://github.com/fish0373/argless/security/advisories/new) to contact the maintainers privately.

If that option is unavailable, open an [issue](https://github.com/fish0373/argless/issues/new) titled **Request for a private security contact**. Ask for a private channel and wait for a maintainer to respond. Keep vulnerability details, affected commands, logs and attachments out of the public issue.

Once a private channel is available, include the Argless version or commit, operating system, provider, execution mode, expected behavior, observed impact and minimal steps using synthetic data. Do not send real tokens, private keys or a copy of your configuration. If a credential was exposed, revoke or rotate it with its issuer.

## Scope and precautions

Reports about command execution, provider authentication, plugins, terminal output and released binaries are welcome. Mention whether you used a release or a development build.

- Use **Ask all** to review commands before execution. AI classifications can be wrong. Use **Edit** to change a command locally.
- Use `argless --print ask ...` to preview a command without local help probing. The request still goes to the selected provider.
- Argless sends your requests and **Edit with AI** instructions to the selected provider without masking them. Keep passwords, tokens and other sensitive information out of your input. Use environment variable names or placeholders instead.
- AI editing and failure analysis can send command text and diagnostic output to a provider. Automatic masking is best effort. Use synthetic examples and review debug logs before sharing them.
