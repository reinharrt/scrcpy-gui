package licenses

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNoticesAreWrittenAndReused(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "licenses")
	if err := Write(directory); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "PlusJakartaSans.txt")
	before, err := os.Stat(path)
	if err != nil || before.Size() == 0 {
		t.Fatalf("font notice missing: %v", err)
	}
	if err := Write(directory); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil || before.ModTime() != after.ModTime() {
		t.Fatal("unchanged notices were rewritten")
	}
}
