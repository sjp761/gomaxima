package util

import (
	"os"
	"path/filepath"
)

func Maxima_dir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".local", "share", "gomaxima")
}
