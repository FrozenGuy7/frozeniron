package handlers

import (
	"strings"
	"testing"
)

func TestNormalizeMasterServerURL(t *testing.T) {
	tests := []struct {
		in, want string
		wantErr  bool
	}{
		{in: "http://192.168.10.101:6667", want: "http://192.168.10.101:6667/tppstm/gate"},
		{in: "http://192.168.10.101:6667/", want: "http://192.168.10.101:6667/tppstm/gate"},
		{in: "http://1.2.3.4:8080/tppstm/gate", want: "http://1.2.3.4:8080/tppstm/gate"},
		{in: "http://1.2.3.4:8080/other", wantErr: true},
		{in: "http://%zz", wantErr: true},
		// 55 characters fit, 56 don't
		{in: "http://" + strings.Repeat("a", 36) + "/tppstm/gate", want: "http://" + strings.Repeat("a", 36) + "/tppstm/gate"},
		{in: "http://" + strings.Repeat("a", 37) + "/tppstm/gate", wantErr: true},
	}
	for _, tt := range tests {
		got, err := normalizeMasterServerURL(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("%q: error %v, want error %v", tt.in, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.in, got, tt.want)
		}
	}
}
