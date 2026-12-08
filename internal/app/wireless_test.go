package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestWirelessArgumentsValidateAddressesAndCodes(t *testing.T) {
	for _, test := range []struct {
		method  string
		request WirelessRequest
		want    []string
	}{
		{"wireless-pair", WirelessRequest{Address: "192.168.1.10:40321", Code: "123456"}, []string{"pair", "192.168.1.10:40321"}},
		{"wireless-connect", WirelessRequest{Address: " 192.168.1.10:37123 "}, []string{"connect", "192.168.1.10:37123"}},
		{"wireless-connect", WirelessRequest{Address: "[fd00::1234]:37123"}, []string{"connect", "[fd00::1234]:37123"}},
		{"wireless-disconnect", WirelessRequest{Address: "192.168.1.10:37123"}, []string{"disconnect", "192.168.1.10:37123"}},
		{"wireless-connect", WirelessRequest{Address: "192.168.1.10"}, nil},
		{"wireless-connect", WirelessRequest{Address: "192.168.1.10:0"}, nil},
		{"wireless-connect", WirelessRequest{Address: "192.168.1.10:65536"}, nil},
		{"wireless-connect", WirelessRequest{Address: "--help"}, nil},
		{"wireless-connect", WirelessRequest{Address: "192.168.1.10:37123;calc.exe"}, nil},
		{"wireless-disconnect", WirelessRequest{}, nil},
		{"wireless-pair", WirelessRequest{Address: "192.168.1.10:40321", Code: "12345"}, nil},
		{"wireless-pair", WirelessRequest{Address: "192.168.1.10:40321", Code: "12a456"}, nil},
		{"wireless-connect", WirelessRequest{Address: "192.168.1.10:37123", Code: "123456"}, nil},
		{"shell", WirelessRequest{Address: "192.168.1.10:37123"}, nil},
	} {
		got, err := wirelessArgs(test.method, test.request)
		if test.want == nil {
			if err == nil {
				t.Errorf("accepted invalid request: %+v", test)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: %v %v, want %v", test.method, got, err, test.want)
		}
	}
}

func wirelessFixture(t *testing.T, script string) *Controller {
	t.Helper()
	if isWindows {
		t.Skip("The ADB subprocess fixture uses a POSIX shell.")
	}
	directory := t.TempDir()
	for name, content := range map[string]string{
		"adb":           "#!/bin/sh\n" + script,
		"scrcpy":        "#!/bin/sh\nprintf 'scrcpy 5.0.1\\n'\n",
		"scrcpy-server": "fixture",
	} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0700); err != nil {
			t.Fatal(err)
		}
	}
	controller := New(filepath.Join(t.TempDir(), "settings.json"))
	settings := controller.Snapshot().Settings
	settings.ToolPath = filepath.Join(directory, "scrcpy")
	if err := controller.Save(settings); err != nil {
		t.Fatal(err)
	}
	return controller
}

func TestWirelessPairConnectDisconnectAndSemanticFailures(t *testing.T) {
	controller := wirelessFixture(t, `
case "$1" in
pair)
  printf 'Enter pairing code: '
  read -r code
  if [ "$code" != "123456" ]; then printf 'failed to authenticate with code %s\n' "$code"; exit 1; fi
  if [ "$#" != 2 ]; then exit 1; fi
  printf 'Successfully paired to %s [guid=fixture]\n' "$2" ;;
connect)
  case "$2" in
  *:40321) printf 'failed to connect: connection refused\n' ;;
  *:40000) printf 'not connected to %s\n' "$2" ;;
  *) printf 'already connected to %s\n' "$2" ;;
  esac ;;
disconnect) printf 'disconnected %s\n' "$2" ;;
esac
`)
	ctx := context.Background()
	if _, err := controller.Wireless(ctx, "wireless-pair", WirelessRequest{Address: "192.168.1.10:40321", Code: "123456"}); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Wireless(ctx, "wireless-pair", WirelessRequest{Address: "192.168.1.10:40321", Code: "654321"}); err == nil || !strings.Contains(err.Error(), "Pairing failed") {
		t.Fatalf("wrong code was not explained: %v", err)
	}
	for _, method := range []string{"wireless-connect", "wireless-disconnect"} {
		if _, err := controller.Wireless(ctx, method, WirelessRequest{Address: "192.168.1.10:37123"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := controller.Wireless(ctx, "wireless-connect", WirelessRequest{Address: "192.168.1.10:40321"}); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("exit-zero connection failure was accepted: %v", err)
	}
	if _, err := controller.Wireless(ctx, "wireless-connect", WirelessRequest{Address: "192.168.1.10:40000"}); err == nil {
		t.Fatal("negative connection message was treated as success")
	}
	for _, entry := range controller.Snapshot().Logs {
		if strings.Contains(entry.Text, "654321") || strings.Contains(entry.Text, "123456") {
			t.Fatal("pairing code leaked into session logs")
		}
	}
	content, err := os.ReadFile(controller.configPath)
	if err != nil || strings.Contains(string(content), "654321") || strings.Contains(string(content), "123456") {
		t.Fatalf("pairing code leaked into settings: %v", err)
	}
}

func TestWirelessHonorsCancellationAndRunningSession(t *testing.T) {
	controller := wirelessFixture(t, "exec sleep 5\n")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := controller.Wireless(ctx, "wireless-connect", WirelessRequest{Address: "192.168.1.10:37123"}); err == nil {
		t.Fatal("cancelled connection succeeded")
	}
	if time.Since(started) > 2*time.Second {
		t.Fatal("cancelled ADB process was not reaped promptly")
	}
	controller.current = &session{}
	if _, err := controller.Wireless(context.Background(), "wireless-disconnect", WirelessRequest{Address: "192.168.1.10:37123"}); err == nil || !strings.Contains(err.Error(), "Stop the mirroring") {
		t.Fatalf("running session was not protected: %v", err)
	}
}

func TestSessionFailureUsesOnlyCurrentProcessLogs(t *testing.T) {
	controller := wirelessFixture(t, "printf 'List of devices attached\\nUSB123 device model:Test_Phone\\n'\n")
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then printf 'scrcpy 5.0.1\\n'; exit 0; fi\nprintf 'ERROR: could not create encoder\\n'\nexit 1\n"
	settings := controller.Snapshot().Settings
	settings.Serial = "USB123"
	if err := os.WriteFile(settings.ToolPath, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	controller.log.Add("error", "INJECT_EVENTS from a previous session")
	if err := controller.Start(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := controller.Stop(); err != nil {
			t.Error(err)
		}
	})
	deadline := time.After(2 * time.Second)
	for controller.Snapshot().Running {
		select {
		case <-deadline:
			t.Fatal("failed session was not reaped")
		case <-time.After(10 * time.Millisecond):
		}
	}
	if got := controller.Snapshot().LastError; !strings.Contains(got, "H.264") {
		t.Fatalf("current encoder error was masked by old logs: %q", got)
	}
}
