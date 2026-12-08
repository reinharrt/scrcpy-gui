package app

import (
	"strings"
	"testing"
)

func TestCommonFailuresHaveRecoverySteps(t *testing.T) {
	for _, test := range []struct{ output, want string }{
		{"SecurityException: INJECT_EVENTS permission", "Security Settings"},
		{"device unauthorized", "Unlock the phone"},
		{"error: device offline", "Reconnect USB"},
		{"failed to authenticate to device", "six-digit code"},
		{"No connection could be made because the target machine actively refused it. (10061)", "connection address"},
		{"Connection timed out", "same Wi-Fi network"},
		{"adb server version (41) doesn't match this client (39)", "Close other Android tools"},
		{"ERROR: Could not find any ADB device", "USB data cable"},
		{"could not create encoder", "H.264"},
		{"exit status 0xc0000135", "DLLs"},
		{"Could not open /dev/uhid: Permission denied", "Standard (SDK)"},
	} {
		t.Run(test.output, func(t *testing.T) {
			if got := describeFailure(test.output, "fallback"); !strings.Contains(got, test.want) {
				t.Fatalf("diagnosis %q does not contain %q", got, test.want)
			}
		})
	}
	if got := describeFailure("unknown vendor error", "Read the session logs."); got != "Read the session logs." {
		t.Fatalf("unknown failure lost its fallback: %q", got)
	}
}
