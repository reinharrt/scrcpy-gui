package licenses

import (
	"bytes"
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed *.txt THIRD_PARTY.md
var notices embed.FS

func Write(directory string) error {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	entries, err := fs.ReadDir(notices, ".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		content, err := notices.ReadFile(entry.Name())
		if err != nil {
			return err
		}
		path := filepath.Join(directory, entry.Name())
		existing, err := os.ReadFile(path)
		if err == nil && bytes.Equal(existing, content) {
			continue
		}
		if err := os.WriteFile(path, content, 0600); err != nil {
			return err
		}
	}
	return nil
}
