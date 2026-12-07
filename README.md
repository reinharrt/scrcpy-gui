# Layar

A Windows frontend for [scrcpy](https://github.com/Genymobile/scrcpy). Choose an Android device, adjust display quality, and mirror or control it from your PC.

**[Download Layar for Windows x64](https://github.com/reinharrt/scrcpy-gui/releases/latest)**

![Layar settings window](docs/images/main-window.png)

*Screenshot uses a simulated device. The current interface uses Indonesian labels.*

## Requirements

- Windows 11 x64.
- A separate [official scrcpy Windows installation](https://github.com/Genymobile/scrcpy/blob/master/doc/windows.md). Development targets scrcpy 5.0.1.
- USB debugging enabled on the Android device, or an existing ADB Wi-Fi connection.
- Microsoft WebView2 Evergreen Runtime, normally included with Windows 11. If missing, install it from [Microsoft](https://developer.microsoft.com/en-us/microsoft-edge/webview2/).

Layar does not include or download scrcpy, ADB, the scrcpy server, or their supporting DLLs.

## Get started

1. Download and extract the Windows x64 package from the [official scrcpy releases](https://github.com/Genymobile/scrcpy/releases).
2. Keep the whole package together, including `scrcpy.exe`, `adb.exe`, `scrcpy-server`, DLLs, and license files.
3. Run `Layar-1.1.0-Windows-x64.exe`. Click **Pilih folder scrcpy** and select that extracted directory.
4. Connect your phone, unlock it, and approve the USB debugging prompt.
5. Click **Pindai ulang**, select the device, then **Mulai mirroring**.

The phone appears in a separate scrcpy window. Use **Hentikan sesi** or close that window to stop. Closing Layar also stops the session it launched.

## Controls

**Kontrol dari PC** enables mouse and keyboard input in the scrcpy window. Clear it for read-only mirroring. Stop the session before changing its settings. Some phones require an additional input permission in Developer options.

**Audio ke PC** forwards device audio when supported. Audio capture requires Android 11 or newer.

| Preset | Maximum longest edge | Maximum FPS | Video bitrate |
| --- | --- | --- | --- |
| Hemat | 1024 px | 30 | 4 Mbps |
| Seimbang | 1600 px | 60 | 8 Mbps |
| Tajam | 1920 px | 60 | 12 Mbps |

Resolution preserves the phone's aspect ratio. A 1280 px limit does not force 1280 x 720. FPS values are limits, not live measurements. Resolution, FPS, and bitrate can also be set manually.

**Opsi lanjutan** contains H.264, H.265 and AV1 codec selection, screen-off, stay-awake, always-on-top, and fullscreen options. Codec support depends on the device. Screen-off and stay-awake require control to be enabled.

## Local data

Settings are saved automatically in `%APPDATA%\Layar\settings.json`. WebView2 data and component license notices are stored in the same Layar directory. Logs are held in memory and limited to 200 entries.

Layar launches the selected external installation without copying or modifying its files. It does not install an Android app. Devices already connected through ADB Wi-Fi also appear in the device list; wireless pairing is handled separately through ADB.

## Build from source

Use Go 1.26.4 or newer. Release builds use the current stable Go toolchain recorded in their release notes.

```powershell
git clone https://github.com/reinharrt/scrcpy-gui.git
cd scrcpy-gui
.\scripts\build.ps1
```

The result is `dist/Layar.exe`. The Windows icon and DPI resource is checked in alongside its source in `assets/windows`.

For tests and UI checks, see [Development](docs/DEVELOPMENT.md).

## Limitations

- DRM-protected video, including Netflix, can appear black through standard Android capture APIs.
- Release executables are unsigned. Windows ARM64 and 32-bit builds are not provided.
- Automated browser tests use simulated devices. Physical-device mirroring and audio still require a hardware check on Windows.

## Credits and licensing

Created by [reinharrt](https://github.com/reinharrt). The same profile link is available in the app's **Bantuan** dialog.

Layar's own code is [MIT licensed](LICENSE). scrcpy is a separate project under [Apache-2.0](https://github.com/Genymobile/scrcpy/blob/v5.0.1/LICENSE) and is not redistributed here. Font, icon, Go dependency, and WebView2Loader notices are retained in [THIRD_PARTY.md](THIRD_PARTY.md) and [licenses](licenses).

Read the [licensing and packaging policy](docs/LICENSING.md) for the upstream terms reviewed for this release.
