package savebackup

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

// platformSteamRoots returns where Steam says it's installed (registry), then the default install directories.
func platformSteamRoots() []string {
	var roots []string
	keys := []struct {
		root  registry.Key
		path  string
		value string
	}{
		{registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"},
	}
	for _, k := range keys {
		key, err := registry.OpenKey(k.root, k.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := key.GetStringValue(k.value)
		_ = key.Close()
		if err == nil && v != "" {
			roots = append(roots, filepath.Clean(filepath.FromSlash(v)))
		}
	}

	for _, env := range []string{"PROGRAMFILES(X86)", "PROGRAMFILES"} {
		if p := os.Getenv(env); p != "" {
			roots = append(roots, filepath.Join(p, "Steam"))
		}
	}

	return roots
}
