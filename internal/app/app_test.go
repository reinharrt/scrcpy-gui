package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestResolutionLimitsLongestEdge(t *testing.T) {
	options := DefaultOptions()
	options.MaxSize = 1280
	options.ScreenOff = true
	options.Audio = false
	args, err := options.Args("192.168.1.20:5555")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--max-size=1280", "--serial=192.168.1.20:5555", "--max-fps=30", "--video-bit-rate=4M", "--turn-screen-off", "--no-audio"} {
		if !contains(args, want) {
			t.Errorf("missing %q in %v", want, args)
		}
	}
	options.MaxSize = 0
	args, err = options.Args("USB123")
	if err != nil || !contains(args, "--max-size=0") {
		t.Fatalf("native resolution: %v %v", args, err)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestRejectInvalidSettings(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Options)
	}{
		{"negative resolution", func(o *Options) { o.MaxSize = -1 }},
		{"too small", func(o *Options) { o.MaxSize = 200 }},
		{"zero fps", func(o *Options) { o.MaxFPS = 0 }},
		{"zero bitrate", func(o *Options) { o.BitRate = 0 }},
		{"unrecognized codec", func(o *Options) { o.Codec = "h264 --record=unexpected.mkv" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := DefaultOptions()
			test.change(&options)
			if _, err := options.Args("USB123"); err == nil {
				t.Fatal("accepted invalid option")
			}
		})
	}
	for _, serial := range []string{"", "--help", "USB 123", "USB\n123"} {
		t.Run("serial "+serial, func(t *testing.T) {
			if _, err := DefaultOptions().Args(serial); err == nil {
				t.Fatal("accepted invalid serial")
			}
		})
	}
}

func TestParseDevicesIncludesUnavailableAndWifi(t *testing.T) {
	output := "* daemon not running; starting now at tcp:5037\n* daemon started successfully\nList of devices attached\nUSB001 device usb:1-1 product:phone model:Pixel_8 device:shiba transport_id:1\nUSB002 unauthorized usb:1-2\n192.168.1.3:5555 offline\nadb-serial-token._adb-tls-connect._tcp device model:SM_A525F\nemulator-5554 device model:sdk_gphone64_x86_64\n"
	devices := ParseDevices(output)
	if len(devices) != 5 {
		t.Fatalf("got %d devices: %+v", len(devices), devices)
	}
	if devices[0].Name != "Pixel 8" || devices[1].State != "unauthorized" || devices[2].State != "offline" || devices[3].Connection != "Wi-Fi" || devices[4].Connection != "Emulator" {
		t.Fatalf("unexpected devices: %+v", devices)
	}
	if devices := ParseDevices("List of devices attached\n\n"); len(devices) != 0 {
		t.Fatal(devices)
	}
}

func TestPersistSettingsAndRecoverCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "settings.json")
	controller := New(path)
	settings := controller.Snapshot().Settings
	settings.Options.MaxSize = 1920
	settings.Serial = "USB123"
	if err := controller.Save(settings); err != nil {
		t.Fatal(err)
	}
	settings.Options.MaxSize = 1280
	if err := controller.Save(settings); err != nil {
		t.Fatal(err)
	}
	if got := New(path).Snapshot().Settings; !reflect.DeepEqual(got, settings) {
		t.Fatalf("got %+v, want %+v", got, settings)
	}
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot := New(path).Snapshot()
	if snapshot.Settings.Options != DefaultOptions() || len(snapshot.Logs) == 0 {
		t.Fatalf("corrupt settings not recovered: %+v", snapshot)
	}
}

func TestLogsAreBoundedAndSafeDuringConcurrentWrites(t *testing.T) {
	var log Log
	var writers sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		writers.Add(1)
		go func() {
			defer writers.Done()
			for i := 0; i < 100; i++ {
				log.Write([]byte("INFO: sample\n"))
				log.Entries()
			}
		}()
	}
	writers.Wait()
	log.Write([]byte("ERROR: partial"))
	log.Flush()
	entries := log.Entries()
	if len(entries) != 200 {
		t.Fatalf("unbounded log: %d", len(entries))
	}
	if entries[len(entries)-1].Text != "ERROR: partial" {
		t.Fatal(entries[len(entries)-1])
	}
	for i := 1; i < len(entries); i++ {
		if entries[i].ID <= entries[i-1].ID {
			t.Fatal("log IDs are not ordered")
		}
	}
}

func TestRejectUnknownNativeMethod(t *testing.T) {
	controller := New(filepath.Join(t.TempDir(), "settings.json"))
	if _, err := controller.Handle(context.Background(), "executeShell", json.RawMessage(`{}`)); err == nil {
		t.Fatal("accepted unsupported native method")
	}
}

func TestSessionLifecycle(t *testing.T) {
	if isWindows {
		t.Skip("The process fixture uses POSIX shell. Windows UI needs a hardware smoke test.")
	}
	directory := t.TempDir()
	adb := "#!/bin/sh\nprintf 'List of devices attached\\nUSB123 device model:Test_Phone\\n'\n"
	scrcpy := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then printf 'scrcpy 5.0.1\\n'; exit 0; fi\nprintf 'INFO: Renderer started\\n'\ntrap 'exit 0' INT TERM\nwhile :; do sleep 0.05; done\n"
	for name, script := range map[string]string{"adb": adb, "scrcpy": scrcpy, "scrcpy-server": "fixture"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	controller := New(filepath.Join(t.TempDir(), "settings.json"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	settings := controller.Snapshot().Settings
	settings.Serial = "USB123"
	settings.ToolPath = filepath.Join(directory, "scrcpy")
	if err := controller.Start(ctx, settings); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := controller.Stop(); err != nil {
			t.Error(err)
		}
	})
	if state := controller.Snapshot(); !state.Running || state.ActiveSerial != "USB123" {
		t.Fatal(state)
	}
	if err := controller.Start(ctx, settings); err == nil {
		t.Fatal("second session was started")
	}
	settings.Theme = "dark"
	if err := controller.Save(settings); err != nil {
		t.Fatal(err)
	}
	if !controller.Snapshot().Running || New(controller.configPath).Snapshot().Settings.Theme != "dark" {
		t.Fatal("changing theme interrupted the session or did not persist")
	}
	if err := controller.Stop(); err != nil {
		t.Fatal(err)
	}
	if controller.Snapshot().Running {
		t.Fatal("session still running after stop")
	}
	if err := controller.Start(ctx, settings); err != nil {
		t.Fatal(err)
	}
	cancel()
	deadline := time.After(5 * time.Second)
	for controller.Snapshot().Running {
		select {
		case <-deadline:
			t.Fatal("process not reaped after cancellation")
		case <-time.After(10 * time.Millisecond):
		}
	}
	settings.Serial = "MISSING"
	if err := controller.Start(context.Background(), settings); err == nil || !strings.Contains(err.Error(), "not ready") {
		t.Fatalf("unexpected missing-device result: %v", err)
	}
}

func TestMissingToolPathRequiresFolderSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	settings := Settings{ToolPath: filepath.Join(t.TempDir(), toolName("scrcpy")), Options: DefaultOptions()}
	content, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	controller := New(path)
	if _, err := controller.resolveTools(); err == nil {
		t.Fatal("missing installation was silently replaced")
	}
	if controller.Snapshot().Settings.ToolPath != "" {
		t.Fatal("missing tool path was retained")
	}
}

func TestSelectedFolderMustContainCompleteRuntime(t *testing.T) {
	directory := t.TempDir()
	executable := filepath.Join(directory, toolName("scrcpy"))
	if err := os.WriteFile(executable, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := toolsAt(executable); err == nil {
		t.Fatal("missing ADB accepted")
	}
	if err := os.WriteFile(filepath.Join(directory, toolName("adb")), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := toolsAt(executable); err == nil {
		t.Fatal("missing server accepted")
	}
	if err := os.WriteFile(filepath.Join(directory, "scrcpy-server"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	controller := New(filepath.Join(t.TempDir(), "settings.json"))
	settings := controller.Snapshot().Settings
	settings.ToolPath = executable
	if err := controller.Save(settings); err != nil {
		t.Fatal(err)
	}
	loaded := New(controller.configPath)
	tools, err := loaded.resolveTools()
	if err != nil || tools.Scrcpy != executable {
		t.Fatalf("selected installation did not persist: %+v %v", tools, err)
	}
}

func TestControlFlagAndPowerDependencies(t *testing.T) {
	options := DefaultOptions()
	args, err := options.Args("USB123")
	if err != nil || contains(args, "--no-control") {
		t.Fatalf("default control disabled: %v %v", args, err)
	}
	options.Control = false
	args, err = options.Args("USB123")
	if err != nil || !contains(args, "--no-control") {
		t.Fatalf("read-only mode missing: %v %v", args, err)
	}
	options.ScreenOff = true
	if err := options.Validate(); err == nil {
		t.Fatal("screen-off accepted without control")
	}
	options.ScreenOff = false
	options.StayAwake = true
	if err := options.Validate(); err == nil {
		t.Fatal("stay-awake accepted without control")
	}
}

func TestExistingSettingsKeepControlEnabled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	original := []byte(`{"options":{"maxSize":1024,"maxFps":30,"bitRate":4,"codec":"h264","audio":true,"screenOff":true}}`)
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	loaded := New(path).Snapshot().Settings.Options
	if !loaded.Control || !loaded.ScreenOff {
		t.Fatalf("existing settings changed: %+v", loaded)
	}
	loaded.Control = false
	loaded.ScreenOff = false
	controller := New(path)
	settings := controller.Snapshot().Settings
	settings.Options = loaded
	if err := controller.Save(settings); err != nil {
		t.Fatal(err)
	}
	if New(path).Snapshot().Settings.Options.Control {
		t.Fatal("explicit control=false did not persist")
	}
}

func TestThemePersistsAndRejectsUnknownValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	controller := New(path)
	settings := controller.Snapshot().Settings
	if settings.Theme != "system" {
		t.Fatalf("default theme = %q", settings.Theme)
	}
	for _, theme := range []string{"dark", "light", "system"} {
		settings.Theme = theme
		if err := controller.Save(settings); err != nil {
			t.Fatal(err)
		}
		if got := New(path).Snapshot().Settings.Theme; got != theme {
			t.Fatalf("loaded theme = %q, want %q", got, theme)
		}
	}
	settings.Theme = "unknown"
	if err := controller.Save(settings); err == nil {
		t.Fatal("accepted an unknown theme")
	}
	if got := New(path).Snapshot().Settings.Theme; got != "system" {
		t.Fatalf("invalid save changed theme to %q", got)
	}
	legacy := []byte(`{"serial":"USB123","options":{"maxSize":1600,"maxFps":60,"bitRate":8,"codec":"h264","control":false}}`)
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	loaded := New(path).Snapshot().Settings
	if loaded.Theme != "system" || loaded.Serial != "USB123" || loaded.Options.MaxSize != 1600 || loaded.Options.Control {
		t.Fatalf("legacy settings were not preserved: %+v", loaded)
	}
}

func TestInputModesRespectControl(t *testing.T) {
	options := DefaultOptions()
	options.InputMode = "uhid"
	args, err := options.Args("USB123")
	if err != nil || !contains(args, "--keyboard=uhid") || !contains(args, "--mouse=uhid") {
		t.Fatalf("UHID input missing: %v %v", args, err)
	}
	options.Control = false
	args, err = options.Args("USB123")
	if err != nil || !contains(args, "--no-control") || contains(args, "--keyboard=uhid") || contains(args, "--mouse=uhid") {
		t.Fatalf("read-only mode enabled input: %v %v", args, err)
	}
	options.InputMode = "sdk --record=unexpected.mkv"
	if _, err := options.Args("USB123"); err == nil {
		t.Fatal("accepted an unsupported input mode")
	}
}
