package updatecheck

import "testing"

func TestNewer(t *testing.T) {
	tags := []RespEntry{{Name: "v0.9.0"}, {Name: "v0.10.0"}, {Name: "v0.10.0-rc.1"}, {Name: "three"}}
	tests := []struct {
		current string
		want    bool
		latest  string
		wantErr bool
	}{
		{current: "v0.9.0", want: true, latest: "v0.10.0"},
		{current: "v0.9.0-4-gabcdef0", want: true, latest: "v0.10.0"},
		{current: "v0.10.0", want: false},
		{current: "v0.10.0-2-gabcdef0", want: false},
		{current: "v0.10.0-rc.1", want: true, latest: "v0.10.0"},
		{current: "dev-abcdef0", wantErr: true},
	}
	for _, tt := range tests {
		got, latest, err := newer(tt.current, tags)
		if (err != nil) != tt.wantErr || got != tt.want || latest != tt.latest {
			t.Errorf("newer(%q) = %v, %q, %v; want %v, %q, error %v", tt.current, got, latest, err, tt.want, tt.latest, tt.wantErr)
		}
	}

	if _, _, err := newer("v0.9.0", []RespEntry{{Name: "three"}}); err == nil {
		t.Error("newer with no version tags: want an error")
	}
}
