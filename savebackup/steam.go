package savebackup

import (
	"os"
	"path/filepath"
	"strings"
)

// steamRoots lists directories where Steam may be installed, most likely first: the Steam directory the game was
// installed into (the installer runs from the game directory), then the platform's usual places.
func steamRoots() []string {
	var roots []string
	if wd, err := os.Getwd(); err == nil {
		if r := steamRootFromGameDir(wd); r != "" {
			roots = append(roots, r)
		}
	}

	return append(roots, platformSteamRoots()...)
}

// steamRootFromGameDir returns <root> for a game directory <root>/steamapps/common/<game>, and "" for anything else.
// <root> is a Steam library; it holds userdata only if it's also where Steam itself is installed.
func steamRootFromGameDir(dir string) string {
	dir = filepath.Clean(dir)
	common := filepath.Dir(dir)
	steamapps := filepath.Dir(common)
	if common == dir || !strings.EqualFold(filepath.Base(common), "common") ||
		!strings.EqualFold(filepath.Base(steamapps), "steamapps") {
		return ""
	}

	return filepath.Dir(steamapps)
}

// findUserdata returns the first <root>/userdata directory that exists.
func findUserdata(roots []string) (string, bool) {
	for _, r := range roots {
		if r == "" {
			continue
		}
		u := filepath.Join(r, "userdata")
		if st, err := os.Stat(u); err == nil && st.IsDir() {
			return u, true
		}
	}

	return "", false
}
