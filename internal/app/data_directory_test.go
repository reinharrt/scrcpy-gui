package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareDataDirectoryCreatesCurrentFolder(t *testing.T) {
	base := t.TempDir()
	directory, err := PrepareDataDirectory(base)
	if err != nil || directory != filepath.Join(base, "scrcpy-gui") {
		t.Fatalf("data directory: %q %v", directory, err)
	}
	if info, err := os.Stat(directory); err != nil || !info.IsDir() {
		t.Fatalf("data directory was not created: %v", err)
	}
}

func TestPrepareDataDirectoryMovesLegacyData(t *testing.T) {
	base := t.TempDir()
	legacy := filepath.Join(base, "Layar")
	profile := filepath.Join(legacy, "WebView2")
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(legacy, "settings.json"): `{"theme":"dark"}`,
		filepath.Join(profile, "Preferences"):  "existing profile",
	} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	directory, err := PrepareDataDirectory(base)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		filepath.Join(directory, "settings.json"):           `{"theme":"dark"}`,
		filepath.Join(directory, "WebView2", "Preferences"): "existing profile",
	} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Fatalf("migrated data changed: %q %v", got, err)
		}
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy folder was not moved: %v", err)
	}
	if again, err := PrepareDataDirectory(base); err != nil || again != directory {
		t.Fatalf("second launch changed the data directory: %q %v", again, err)
	}
}

func TestPrepareDataDirectoryKeepsExistingCurrentData(t *testing.T) {
	base := t.TempDir()
	for folder, content := range map[string]string{"Layar": "old", "scrcpy-gui": "current"} {
		directory := filepath.Join(base, folder)
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, "settings.json"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	directory, err := PrepareDataDirectory(base)
	if err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(filepath.Join(directory, "settings.json")); err != nil || string(content) != "current" {
		t.Fatalf("current settings were overwritten: %q %v", content, err)
	}
}

func TestPrepareDataDirectoryRejectsConflictingFile(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "scrcpy-gui")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareDataDirectory(base); err == nil {
		t.Fatal("a file was accepted as the data directory")
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "keep" {
		t.Fatalf("conflicting file was modified: %q %v", content, err)
	}
}
