# Troubleshooting

Start with the app's **Help** dialog and **Session logs**. The GUI translates recognized failures into recovery steps and retains technical output in the log. It does not automatically restart the shared ADB server or change phone permissions.

## Installation and startup

| Message or symptom | Recovery |
| --- | --- |
| Choose the extracted scrcpy folder | Download the official Windows x64 ZIP, extract it, then choose its extracted directory. Selecting the ZIP or a shortcut does not install scrcpy. |
| scrcpy.exe, adb.exe, or scrcpy-server missing | Extract the entire official package again. Keep the executable, server, supporting DLLs, and license files together. |
| Missing DLL, `0xc0000135`, or `0xc000007b` | Use the complete official Windows x64 package. Mixing files from different architectures or releases can prevent startup. |
| Not a valid Win32 application | Use the Windows x64 release on Windows 11 x64. A Linux executable or another architecture will not run. |
| WebView2 Runtime unavailable | Install Microsoft's WebView2 Evergreen Runtime and reopen the app. |
| Unknown scrcpy option | Update the full official scrcpy package and select its directory again. Development targets scrcpy 5.0.1. |
| Settings cannot be saved | Check write access and free space in `%APPDATA%\scrcpy-gui`. The app's save status will report failure rather than claiming the change was saved. |

## USB and device selection

| Message or symptom | Recovery |
| --- | --- |
| No devices found | Enable USB debugging, use a cable that carries data, unlock the phone, and approve the authorization prompt. Try another USB port. Install the phone manufacturer's Windows USB driver if necessary. |
| Unauthorized | Unlock the phone and allow this computer. If authorization was revoked, approve it again. Wireless devices may need pairing again. |
| Offline | Reconnect the cable or wireless connection and Refresh. A stale ADB entry can remain after a disconnect. |
| Multiple devices | Select the intended device in the Device list. The GUI passes an explicit serial to scrcpy. |
| ADB server/client version mismatch or port 5037 conflict | Close other Android tools that use a different ADB installation. Use one complete scrcpy package and Refresh. Restarting a shared ADB server can interrupt other tools, so the GUI does not do this automatically. |
| Device disconnected | Check the cable or Wi-Fi connection, Refresh, and reselect the device. A failed refresh clears stale ready entries in the GUI. |

## Wireless ADB

Android 11 and later can pair directly using **Wireless debugging**. Earlier Android versions require an initial USB setup to enable TCP/IP mode. Both devices must share a suitable local network.

| Message or symptom | Recovery |
| --- | --- |
| Invalid address or port | Enter an IP address and port exactly as displayed on the phone, such as `192.168.1.10:37123`. For IPv6, use `[address]:port`. Ports must be between 1 and 65535. |
| Pairing failed or authentication failed | Reopen **Pair device with pairing code**. Enter its current pairing address and six-digit code, and keep the dialog open while pairing. |
| Connection refused | Enable Wireless debugging and copy the connection address from its main screen. Do not use the pairing dialog's port for Connect. |
| Connection timed out or phone unreachable | Check the current address, same Wi-Fi network, VPN, firewall, and access-point isolation. Guest or corporate networks may prevent devices from talking to each other. |
| Paired, but no device appears | Pairing authorizes the computer. Use **Connect** with the main screen's connection address, then Refresh. Discovery may list the device under an ADB service name rather than an IP address. |
| Address stopped working after reconnecting or rebooting | Reopen Wireless debugging and copy its current IP address and port. The port can change. |
| ADB connected, but phone not ready | Unlock the phone and check its Wireless debugging authorization. Reconnect and Refresh. The GUI enables Start only for a ready device. |
| Wireless controls disabled | Choose a valid scrcpy folder first. Stop the active mirroring session before changing a wireless connection. |

Pairing codes are sent to ADB through standard input, omitted from process arguments, redacted from retained pairing failure output, and not saved in the app's settings. ADB itself manages its authorization keys.

## Input, video, and audio

| Message or symptom | Recovery |
| --- | --- |
| Phone picture appears, but clicks or typing do nothing | Enable **Control from PC** before starting, then click inside the separate scrcpy window. The GUI's settings window is not the phone display. |
| INJECT_EVENTS permission error | On affected Xiaomi, Redmi, and POCO devices, enable **USB debugging (Security Settings)** and reboot. This permission differs from USB debugging. Alternatively, try UHID input. |
| UHID unavailable or `/dev/uhid` permission denied | Stop the session and switch to **Standard (SDK)** under Input mode. Older Android versions may not support UHID. |
| Mouse is captured in UHID mode | Press Alt or Super to release it. Configure the phone's physical keyboard layout if typing uses the wrong layout. |
| Video encoder failed | Select **H.264** and **Low usage**, then retry. Other codecs and higher settings depend on device support. |
| Audio failed or silent | Audio forwarding requires Android 11 or later and device support. Try disabling **Audio on PC** and restarting the session. Some apps restrict capture. |
| Netflix or another protected video is black | DRM-protected surfaces can be excluded from Android capture. Changing the GUI, connection, font, or resolution does not enable protected capture. |

## Reporting a problem

Include the app version, scrcpy version, Windows build, phone model and Android version, connection type, reproduction steps, and relevant Session logs. State whether a similar session works when running the selected scrcpy executable directly. Remove pairing codes and personal information before posting logs.

Sources: [Android ADB documentation](https://developer.android.com/tools/adb), [scrcpy connection guide](https://github.com/Genymobile/scrcpy/blob/v5.0.1/doc/connection.md), [scrcpy FAQ](https://github.com/Genymobile/scrcpy/blob/v5.0.1/FAQ.md), [input prerequisites](https://github.com/Genymobile/scrcpy/tree/v5.0.1#prerequisites), and [UHID mouse behavior](https://github.com/Genymobile/scrcpy/blob/v5.0.1/doc/mouse.md).
