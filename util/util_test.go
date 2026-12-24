package util

import "testing"

func TestGetSteamID(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    uint64
		wantErr bool
	}{
		{name: "steamID", in: "76561197960287930", want: 76561197960287930},
		{name: "profile url", in: "https://steamcommunity.com/profiles/76561197960287930/", want: 76561197960287930},
		{name: "profile url without slash", in: "https://steamcommunity.com/profiles/76561197960287930", want: 76561197960287930},
		{name: "out of range steamID", in: "7", wantErr: true},
		{name: "out of range profile url", in: "https://steamcommunity.com/profiles/0/", wantErr: true},
		{name: "garbage", in: "hello", wantErr: true},
		{name: "empty", in: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetSteamID(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetSteamID(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("GetSteamID(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
