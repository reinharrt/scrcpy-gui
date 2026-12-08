# scrcpy GUI

A Windows frontend for [scrcpy](https://github.com/Genymobile/scrcpy). Connect an Android phone over USB or Wi-Fi, choose display settings, and control it with your PC's mouse and keyboard.

**[Download for Windows x64](https://github.com/reinharrt/scrcpy-gui/releases/latest)**

![scrcpy GUI on Windows](docs/images/main-window.png)

*The screenshot uses a simulated device. The app interface is in English.*

## Why this exists

scrcpy exposes many useful options through command-line flags. This project puts the common ones into a small Windows interface so device selection, display settings, and Wi-Fi setup are easier to find and repeat. It also explains common failures in the app, so users can see what to try next.

## Features

- USB device selection and wireless ADB pairing, connection, and disconnection.
- Resolution, frame rate, bitrate, and H.264, H.265, or AV1 video settings.
- Mouse and keyboard control, optional UHID input, and read-only mirroring.
- Audio forwarding, screen-off, stay-awake, fullscreen, and always-on-top options.
- System, light, and dark themes with a locally embedded Plus Jakarta Sans font.
- Saved preferences, session logs, and recovery instructions for common errors.

The phone opens in a separate scrcpy window. This app is an independent frontend, not an official Genymobile product. **scrcpy and ADB are installed separately.**

## Requirements

| Component | Requirement |
| --- | --- |
| PC | Windows 11 x64 |
| scrcpy | Complete official Windows x64 package; development targets scrcpy 5.0.1 |
| Phone | Android 5.0 or later for standard mirroring; Android 11 or later for wireless pairing and audio forwarding |
| Connection | USB debugging authorized on the phone, or an ADB connection over the same Wi-Fi network |
| WebView2 | Microsoft Edge WebView2 Evergreen Runtime, normally included with Windows 11 |

Device support varies for audio, video codecs, and UHID. If WebView2 is missing, install it from [Microsoft](https://developer.microsoft.com/en-us/microsoft-edge/webview2/).

## Get started over USB

1. Download `scrcpy-gui-1.3.1-Windows-x64.exe` from [Releases](https://github.com/reinharrt/scrcpy-gui/releases/latest).
2. Download the Windows x64 ZIP from the [official scrcpy releases](https://github.com/Genymobile/scrcpy/releases) and extract the entire package.
3. Run scrcpy GUI. Click **Choose scrcpy folder** and select the extracted folder containing `scrcpy.exe`, `adb.exe`, `scrcpy-server`, and the included DLLs. Wait for **scrcpy setup successful**.
4. Enable **USB debugging** in the phone's Developer options. Connect a USB data cable, unlock the phone, and allow this computer.
5. Click **Refresh**, choose the phone, and click **Start mirroring**.

Keep the official package's files, licenses, and notices together. The GUI does not bundle or download scrcpy, ADB, the server, or their supporting DLLs.

To check a download, compare the hash with the release's `SHA256SUMS.txt`:

```powershell
Get-FileHash .\scrcpy-gui-1.3.1-Windows-x64.exe -Algorithm SHA256
```

## Connect over Wi-Fi

### Android 11 or later

1. Connect the phone and PC to the same Wi-Fi network. Enable **Wireless debugging** in the phone's Developer options.
2. In the app, click **Connect over Wi-Fi**. For a new computer, expand **Pair a new device**. On the phone, open **Pair device with pairing code** and enter that dialog's **pairing address** and **six-digit code** in the app. Keep the phone dialog open, then click **Pair device**.
3. Return to the phone's main **Wireless debugging** screen. Enter its **connection address** in the app and click **Connect**. The pairing and connection ports are different and may change.
4. Once the device is ready, close the dialog and click **Start mirroring**. If ADB lists the phone under a discovery name instead of the entered address, choose the Wi-Fi device in the Device list first.

The GUI clears the pairing code after each submitted attempt and does not save it in settings or session logs. ADB manages the paired computer's authorization. Already connected wireless devices also appear after **Refresh**. Use **Disconnect** with the connection address to disconnect that device after stopping the session.

### Older Android versions or an existing TCP/IP setup

An initial authorized USB connection is required to enable legacy TCP/IP debugging. From the extracted scrcpy directory:

```powershell
.\adb.exe devices
.\adb.exe -s DEVICE_SERIAL tcpip 5555
```

Replace `DEVICE_SERIAL` with the phone's serial from the first command. Find the phone's Wi-Fi IP address, then use **Connect over Wi-Fi** with `PHONE_IP:5555`. Keep both devices on a trusted local network.

See [Android's wireless ADB documentation](https://developer.android.com/tools/adb#wireless) and [scrcpy's connection guide](https://github.com/Genymobile/scrcpy/blob/v5.0.1/doc/connection.md).

## Controls and quality

Enable **Control from PC**, start mirroring, then **click inside the scrcpy window** to send mouse and keyboard input to the phone. Clear that option for read-only mirroring. Stop the session before changing mirroring settings or wireless connections.

On some Xiaomi, Redmi, and POCO phones, standard input requires **USB debugging (Security Settings)** as well as regular USB debugging. Enable it if available, then reboot the phone. Alternatively, try **Advanced options > Input mode > Physical keyboard and mouse (UHID)**. In UHID mode, press Alt or Super to release the mouse and configure the phone's physical keyboard layout if needed.

| Preset | Longest screen edge | Maximum FPS | Video bitrate |
| --- | --- | --- | --- |
| Low usage | 1024 px | 30 | 4 Mbps |
| Balanced | 1600 px | 60 | 8 Mbps |
| High quality | 1920 px | 60 | 12 Mbps |

Resolution preserves the phone's aspect ratio. A 1280 px limit does not force 1280 x 720. FPS values are limits, not live measurements. You can adjust these values manually. Screen-off and stay-awake require control to be enabled.

Use **Stop session**, close the scrcpy window, or close the GUI to end the session launched by the app.

## Troubleshooting

The app explains recognized errors and keeps technical output in **Session logs**. The **Help** dialog also lists common recovery steps.

| Problem | First thing to check |
| --- | --- |
| No devices found | Use a data-capable USB cable, authorize debugging, or connect over Wi-Fi, then Refresh. |
| Unauthorized or offline | Unlock the phone, approve this computer, and reconnect. For Wi-Fi, check the current address and authorization. |
| Pairing failed | Reopen the phone's pairing dialog and use its fresh pairing port and six-digit code. |
| Wi-Fi refused or timed out | Use the connection port from the main Wireless debugging screen; check the network, VPN, and firewall. |
| Picture works, input does not | Enable Control from PC, click the scrcpy window, then check Android input permissions or try UHID. |
| scrcpy closes immediately | Read Session logs. Check the complete x64 installation and try H.264 with Low usage if encoding fails. |
| No audio or protected video is black | Check Android and device support. DRM-protected video, including Netflix, may remain black. |

See the [full troubleshooting guide](docs/TROUBLESHOOTING.md) for additional errors, including missing DLLs, ADB version conflicts, unsupported options, and save failures.

If the problem persists, [open a bug report](https://github.com/reinharrt/scrcpy-gui/issues/new/choose) with app and scrcpy versions, Windows and Android versions, connection type, reproduction steps, and relevant logs. Remove pairing codes and personal information before posting.

## Appearance and local data

Open **Settings > Theme** and choose **System**, **Light**, or **Dark**. The preference is saved automatically and can be changed during a session.

Settings are saved in `%APPDATA%\scrcpy-gui\settings.json`. WebView2 data and component notices are stored in the same directory. On the first launch after upgrading, the app moves an existing legacy data folder to this location if the new folder does not exist. Close older copies of the app before upgrading. If both folders already exist, the app uses the new one without overwriting it. The GUI keeps up to 200 log entries in memory and does not modify the selected scrcpy installation.

## Build and contribute

Use Go 1.26.4 or later. Release builds use the Go toolchain recorded in the release notes.

```powershell
git clone https://github.com/reinharrt/scrcpy-gui.git
cd scrcpy-gui
.\scripts\build.ps1
```

The result is `dist/scrcpy-gui.exe`. See [Development](docs/DEVELOPMENT.md) for browser checks and cross-compilation, and [Contributing](CONTRIBUTING.md) for changes and bug reports.

Automated tests use simulated devices and subprocess fixtures. Physical-device control, wireless pairing, video, and audio still require a hardware check on Windows. Release executables are unsigned; ARM64, 32-bit Windows, and other desktop platforms are not provided.

## Credits and license

Created by [reinharrt](https://github.com/reinharrt). The same profile is linked from the app's **Help** dialog.

The GUI's own code is [MIT licensed](LICENSE), with original copyright notices retained. [scrcpy](https://github.com/Genymobile/scrcpy) is a separate project by Genymobile and contributors, licensed under [Apache-2.0](https://github.com/Genymobile/scrcpy/blob/v5.0.1/LICENSE). Font, icon, Go dependency, and WebView2Loader notices are listed in [THIRD_PARTY.md](THIRD_PARTY.md).

Read the [licensing and packaging policy](docs/LICENSING.md) for the external runtime policy and reviewed upstream sources.
