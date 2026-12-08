package app

import "strings"

func describeFailure(output, fallback string) string {
	text := strings.ToLower(output)
	for _, problem := range []struct {
		patterns []string
		message  string
	}{
		{[]string{"inject_events", "injecting input events requires"}, "Android blocked mouse or keyboard input. On Xiaomi, Redmi, and POCO phones, enable USB debugging (Security Settings) and reboot. You can also stop the session and try UHID under Advanced options > Input mode."},
		{[]string{"/dev/uhid", "could not open uhid", "failed to open uhid"}, "UHID input is unavailable on this device. Stop the session and choose Standard (SDK) under Advanced options > Input mode."},
		{[]string{"unauthorized", "unauthorised"}, "The device has not authorized this computer. Unlock the phone, allow USB debugging, and click Refresh. For Wi-Fi, pair the device again if authorization was revoked."},
		{[]string{"device offline", "device is offline"}, "The device is offline. Reconnect USB, or check Wireless debugging and reconnect using its current connection port, then click Refresh."},
		{[]string{"failed to authenticate", "authentication failed", "wrong password", "wrong pairing code", "incorrect pairing code"}, "Pairing failed. Open Pair device with pairing code again and enter the current six-digit code and pairing address. Keep that phone dialog open until pairing finishes."},
		{[]string{"connection refused", "actively refused", "10061"}, "The phone refused the connection. Enable Wireless debugging and use the current connection address from its main screen. The pairing port is different."},
		{[]string{"no route to host", "network is unreachable", "10065"}, "The phone cannot be reached. Connect the PC and phone to the same Wi-Fi network and check whether a VPN, firewall, or guest network blocks device connections."},
		{[]string{"timed out", "timeout", "10060"}, "The connection timed out. Keep the phone unlocked, check that both devices are on the same Wi-Fi network, and copy the current address and port from Wireless debugging."},
		{[]string{"doesn't match this client", "cannot bind to 127.0.0.1:5037", "cannot bind listener"}, "Another ADB installation may be using the local server. Close other Android tools, keep the selected official scrcpy package together, and click Refresh."},
		{[]string{"could not find any adb device", "no devices/emulators found", "no devices found"}, "No device was found. Connect a USB data cable and allow debugging, or use Connect over Wi-Fi. Then click Refresh."},
		{[]string{"more than one device", "multiple adb devices", "multiple devices"}, "More than one device is available. Click Refresh and choose the device you want in the Device list."},
		{[]string{"could not find video encoder", "could not find encoder", "could not find any h265 encoder", "could not find any av1 encoder", "failed to configure video", "failed to initialize video", "could not create encoder", "video encoder error", "could not open video codec", "video encoding error"}, "The phone could not start the video encoder. Choose H.264 under Advanced options and the Low usage preset, then try again."},
		{[]string{"audio capture failed", "could not initialize audio", "could not open audio device"}, "Audio could not start. Turn off Audio on PC and retry. Audio forwarding requires Android 11 or later and device support."},
		{[]string{"0xc0000135", "0xc000007b", "dll was not found", "missing dll"}, "scrcpy could not load its Windows dependencies. Extract the entire official Windows x64 ZIP, keep its DLLs with scrcpy.exe, and choose that folder again."},
		{[]string{"not a valid win32 application", "exec format error", "error 193"}, "This scrcpy executable is incompatible with Windows x64. Download and extract the official Windows x64 package, then choose its folder."},
		{[]string{"device disconnected", "device not found"}, "The device disconnected. Check the USB cable or Wi-Fi connection, click Refresh, and select the device again."},
		{[]string{"unknown option", "unrecognized option"}, "This scrcpy version does not support a selected option. Update the complete official scrcpy package and choose its folder again."},
	} {
		for _, pattern := range problem.patterns {
			if strings.Contains(text, pattern) {
				return problem.message
			}
		}
	}
	return fallback
}
