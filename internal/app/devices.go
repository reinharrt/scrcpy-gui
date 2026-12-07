package app

import "strings"

type Device struct {
	Serial     string `json:"serial"`
	Name       string `json:"name"`
	State      string `json:"state"`
	Connection string `json:"connection"`
}

func ParseDevices(output string) []Device {
	devices := []Device{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[1] {
		case "device", "unauthorized", "offline", "recovery", "sideload", "bootloader", "no":
		default:
			continue
		}
		device := Device{Serial: fields[0], Name: fields[0], State: fields[1], Connection: "USB"}
		if strings.Contains(device.Serial, ":") || strings.Contains(device.Serial, "_adb-tls-") {
			device.Connection = "Wi-Fi"
		}
		if strings.HasPrefix(device.Serial, "emulator-") {
			device.Connection = "Emulator"
		}
		if fields[1] == "no" {
			device.State = "no permissions"
		}
		for _, field := range fields[2:] {
			if name, ok := strings.CutPrefix(field, "model:"); ok {
				device.Name = strings.ReplaceAll(name, "_", " ")
			}
		}
		devices = append(devices, device)
	}
	return devices
}
