package savebackup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSteamRootFromGameDir(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Games", "SteamLibrary")
	tests := map[string]string{
		filepath.Join(root, "steamapps", "common", "MGS_TPP"):  root,
		filepath.Join(root, "SteamApps", "Common", "MGS_TPP"):  root,
		filepath.Join(root, "steamapps", "common", "MGS_TPP/"): root,
		filepath.Join(root, "MGS_TPP"):                         "",
		filepath.Join(root, "steamapps", "MGS_TPP"):            "",
	}
	for dir, want := range tests {
		if got := steamRootFromGameDir(dir); got != want {
			t.Errorf("steamRootFromGameDir(%q) = %q, want %q", dir, got, want)
		}
	}
}

func TestFindUserdata(t *testing.T) {
	base := t.TempDir()
	library := filepath.Join(base, "SteamLibrary") // a library on another drive: no userdata
	steam := filepath.Join(base, "Steam")
	for _, d := range []string{library, filepath.Join(steam, "userdata")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	got, ok := findUserdata([]string{"", library, filepath.Join(base, "missing"), steam})
	if !ok || got != filepath.Join(steam, "userdata") {
		t.Errorf("findUserdata = %q, %v; want %q", got, ok, filepath.Join(steam, "userdata"))
	}

	if _, ok = findUserdata([]string{library}); ok {
		t.Error("findUserdata found userdata in a library without one")
	}
}
