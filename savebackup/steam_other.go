//go:build !windows

package savebackup

import (
	"os"
	"path/filepath"
)

// platformSteamRoots returns the usual Steam directories on Linux, the Steam Deck included, and the Flatpak's.
func platformSteamRoots() []string {
	home := os.Getenv("HOME")
	if home == "" {
		return nil
	}

	return []string{
		filepath.Join(home, ".steam", "steam"),
		filepath.Join(home, ".local", "share", "Steam"),
		filepath.Join(home, ".steam", "root"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
	}
}
