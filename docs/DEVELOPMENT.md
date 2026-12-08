# Development

## Go checks

```text
go test -race -shuffle=on ./...
go vet ./...
```

The subprocess fixture runs on Linux and uses temporary test scripts. No scrcpy installation or phone is needed for unit tests. Tests cover settings persistence, external runtime validation, device states, argument generation, read-only control, subprocess shutdown, license extraction, wireless command validation, exit-zero ADB failures, cancellation, and pairing-code redaction, legacy data migration, and existing-data preservation.

On Windows, `go test ./...` also checks native folder-dialog setup without displaying the dialog. It does not replace an interactive file-picker test or a physical-device session.

## Browser checks

Use Node.js 24 or newer. From Linux:

```text
mkdir -p build
go run ./cmd/layar -export-ui build/preview.html
npm ci
npx playwright install --with-deps chromium
npm run test:ui
```

The tests use explicitly simulated devices. They check saved settings, presets, manual values, invalid bitrate, control dependencies, unavailable devices, missing runtime selection, safe log rendering, the author link, responsive layouts, theme persistence, live system appearance changes, setup success and failure, SDK/UHID control arguments, wireless pairing and targeted disconnection, wrong codes, offline readiness, and failed-scan recovery. Readability checks verify embedded Plus Jakarta Sans rendering, a 12 px text floor, 14 px primary controls, and calculated text contrast of at least 4.5:1. This is not a full accessibility certification.

Set `CHROMIUM_PATH` to an installed Chromium-compatible browser when needed. Screenshots are written to `ui-test-results` and are not included in Git.

The browser fixtures use a loopback HTTP origin so mocked reload persistence does not depend on the browser's undefined `file:` storage behavior. This server exists only in the test runner. Desktop settings persistence is tested separately in Go. See [localStorage origin behavior](https://developer.mozilla.org/en-US/docs/Web/API/Window/localStorage).

Wireless ADB commands use validated address arguments and bounded subprocess contexts. Pairing codes go through standard input; the output parser handles ADB's inline pairing prompt. See the [ADB command implementation](https://android.googlesource.com/platform/packages/modules/adb/+/refs/heads/main/client/commandline.cpp) for the prompt and stdin behavior.

## Windows build

```powershell
.\scripts\build.ps1
```

Cross-compilation from Linux:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist/scrcpy-gui.exe ./cmd/layar
```

The checked-in `cmd/layar/resource_windows_amd64.syso` contains the icon, version information, and DPI manifest. If those inputs change, regenerate it from `assets/windows`:

```text
x86_64-w64-mingw32-windres -i layar.rc -o ../../cmd/layar/resource_windows_amd64.syso
```

## UI decisions

This is a single-session utility. Device and preset choices use compact selects. Secondary controls and logs use disclosure sections. The default view avoids decorative SVG icons and duplicated session panels. The neutral palette reserves blue for actions and selected controls. Plus Jakarta Sans is embedded locally without a font CDN. Quality fields share a two-column grid, controls use a 44 px height, and supporting text uses 13 px medium type. Font source and conversion details are recorded in `ui/fonts/README.md`.

Theme styling uses semantic CSS colors, `color-scheme`, and a `prefers-color-scheme` listener. Theme preference is stored with the existing settings file. References: [CSS color-scheme](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/color-scheme) and [system theme detection](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/prefers-color-scheme).

References: [Windows commanding](https://learn.microsoft.com/en-us/windows/apps/design/basics/commanding-basics), [combo boxes](https://learn.microsoft.com/en-us/windows/apps/develop/ui/controls/combo-box), [expanders](https://learn.microsoft.com/en-us/windows/apps/develop/ui/controls/expander), and [typography](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/typography).

## Releases

Update the visible version in `ui/index.html` and the Windows resource files together. Build from the tagged source, run the checks, and attach only `scrcpy-gui-VERSION-Windows-x64.exe` and `SHA256SUMS.txt` to the GitHub release. Use the matching notes under `docs/releases`.

Do not add a scrcpy runtime, an ADB binary, DLLs, or a third-party runtime ZIP to the source tree or release assets. Follow [LICENSING.md](LICENSING.md) when updating components.
