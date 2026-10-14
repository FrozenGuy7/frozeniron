package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFromString(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		wantID   uint64
		wantNote string
		wantErr  bool
	}{
		{name: "regular", in: "76561197960287930 (friend)", wantID: 76561197960287930, wantNote: "friend"},
		{name: "parentheses in note", in: "76561197960287930 (bob (griefer))", wantID: 76561197960287930, wantNote: "bob (griefer)"},
		{name: "empty note", in: "76561197960287930 ()", wantID: 76561197960287930, wantNote: ""},
		{name: "no note", in: "76561197960287930", wantID: 76561197960287930, wantNote: ""},
		{name: "surrounding spaces", in: " 76561197960287930 (friend) ", wantID: 76561197960287930, wantNote: "friend"},
		{name: "not a number", in: "abc (friend)", wantErr: true},
		{name: "out of range", in: "123 (friend)", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FromString(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("FromString(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if got.SteamID != tt.wantID || got.Note != tt.wantNote {
				t.Errorf("FromString(%q) = %d, %q; want %d, %q", tt.in, got.SteamID, got.Note, tt.wantID, tt.wantNote)
			}
		})
	}
}

// entries must survive save/load and stay parseable by the hook,
// which reads list values as is and expects every entry to start with a steamID
func TestLimitListSaveLoad(t *testing.T) {
	Filename = filepath.Join(t.TempDir(), "dynamite.ini")

	notes := []string{"friend", "bob (griefer)", "squad #1", "a;b", "back`tick", "a,b", "multi\nline"}

	c := &Config{}
	c.Dynamite.MasterKey = "ZOOM_CHANGE"
	c.Dynamite.ReloadKey = "ACTION"
	c.Coop.Host = true
	for i, n := range notes {
		c.Coop.Blacklist = append(c.Coop.Blacklist, LimitListEntry{SteamID: 76561197960287930 + uint64(i), Note: n}.String())
	}

	if err := c.Save(); err != nil {
		t.Fatalf("save: %s", err)
	}

	data, err := os.ReadFile(Filename)
	if err != nil {
		t.Fatalf("read: %s", err)
	}

	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != "Blacklist" {
			continue
		}

		value = strings.TrimSpace(value)
		for _, entry := range strings.Split(value, ",") {
			if entry == "" || entry[0] < '0' || entry[0] > '9' {
				t.Errorf("hook cannot parse entry %q in %q", entry, value)
			}
		}
	}

	loaded := &Config{}
	if err = loaded.Load(); err != nil {
		t.Fatalf("load: %s", err)
	}

	if len(loaded.Coop.Blacklist) != len(notes) {
		t.Fatalf("got %d entries, want %d", len(loaded.Coop.Blacklist), len(notes))
	}

	for i, v := range loaded.Coop.Blacklist {
		ll, err := FromString(v)
		if err != nil {
			t.Fatalf("entry %q: %s", v, err)
		}

		if ll.SteamID != 76561197960287930+uint64(i) {
			t.Errorf("entry %q: got steamID %d", v, ll.SteamID)
		}
	}
}
