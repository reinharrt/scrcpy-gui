# Changelog

## 1.3.2 - 2026-12-08

- Remove legacy app data migration; initialize `%APPDATA%\scrcpy-gui` directly.
- Remove the migration helper, its dedicated tests, and migration instructions from the current setup guide.

## 1.3.1 - 2026-12-08

- Store settings, WebView2 data, and component notices under `%APPDATA%\scrcpy-gui`.
- Move an existing legacy data folder on first launch when the new folder does not exist.
- Preserve current data when both locations already exist and report migration failures.

## 1.3.0 - 2026-12-08

- Rename the app to scrcpy GUI, including Windows metadata and executable filenames.
- Add Android wireless ADB pairing, connection, and targeted disconnection from the GUI.
- Explain common connection, authorization, input, dependency, and encoding failures while retaining technical logs.
- Clear stale ready devices after a failed scan and validate wireless readiness before enabling Start.
- Document USB and Wi-Fi setup, troubleshooting, building, and contributing for public users.
- Preserve existing preferences in the original settings directory.

## 1.2.1 - 2026-12-08

- Replace Inter with a locally embedded Plus Jakarta Sans variable font.
- Align quality fields in a consistent two-column form with 44 px controls.
- Increase supporting text size and soften control corners in both themes.

## 1.2.0 - 2026-12-08

- Add System, Light, and Dark themes under Settings, saved across launches.
- Switch all interface labels, help, and app-generated errors to English.
- Clarify scrcpy folder setup and confirm success after runtime validation.
- Add an optional UHID input mode and guidance for Android input permission errors.

## 1.1.0 - 2026-12-07

Initial repository release.

- Select an existing official scrcpy directory instead of shipping a runtime bundle.
- Choose a USB or connected ADB Wi-Fi device and configure resolution, FPS, bitrate, and codec.
- Enable mouse and keyboard control or switch to read-only mirroring.
- Use a compact neutral interface with advanced settings and logs collapsed by default.
- Include component license notices and an in-app link to the author.
