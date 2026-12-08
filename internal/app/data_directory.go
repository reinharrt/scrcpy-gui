package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func PrepareDataDirectory(base string) (string, error) {
	directory := filepath.Join(base, "scrcpy-gui")
	_, err := os.Stat(directory)
	if errors.Is(err, os.ErrNotExist) {
		legacy := filepath.Join(base, "Layar")
		info, legacyErr := os.Stat(legacy)
		if legacyErr == nil && info.IsDir() {
			if err := os.Rename(legacy, directory); err != nil {
				return "", fmt.Errorf("Could not move app data to scrcpy-gui. Close any older copy of the app and try again: %w", err)
			}
			return directory, nil
		}
		if legacyErr != nil && !errors.Is(legacyErr, os.ErrNotExist) {
			return "", fmt.Errorf("Could not read the previous app data folder: %w", legacyErr)
		}
	} else if err != nil {
		return "", fmt.Errorf("Could not read the scrcpy-gui app data folder: %w", err)
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return "", fmt.Errorf("Could not create the scrcpy-gui app data folder: %w", err)
	}
	return directory, nil
}
