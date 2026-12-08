# Contributing

For a bug report, include the app and scrcpy versions, Windows and Android versions, USB or Wi-Fi connection type, reproduction steps, and relevant Session logs. Check [Troubleshooting](docs/TROUBLESHOOTING.md) first. Remove pairing codes and personal information before posting.

## Development

Use Go 1.26.4 or later. Node.js 24 or later is used for the browser checks. See [Development](docs/DEVELOPMENT.md) for setup, Windows builds, and browser dependencies.

Before submitting a change, run:

```text
go test -race ./...
go vet ./...
```

Also export the UI and run `npm run test:ui` as described in Development. Browser and subprocess fixtures do not replace a physical-device check. For changes to wireless connections, input, video, or audio, include the hardware and Android versions tested when available.

Keep changes focused. Preserve argument-array process launches, validate inputs at the native bridge, and keep one-time pairing codes out of settings, process arguments, and logs. Include a regression check for new behavior or a fixed bug.

## Distribution

Do not commit scrcpy, ADB, supporting DLLs, server binaries, runtime archives, credentials, or private keys. Runtime installation remains separate. Retain the applicable license notices when updating fonts, icons, or dependencies.

For pull requests, describe the user-visible problem, the resulting behavior, and the checks you ran. See [AGENTS.md](AGENTS.md) for additional repository rules.
