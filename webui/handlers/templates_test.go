package handlers

import (
	"bytes"
	"frozeniron/util"
	"strings"
	"testing"
)

// Every page shares the header and footer; a mistake in either breaks the whole web UI.
func TestSharedTemplatesRender(t *testing.T) {
	Init() // panics if any template fails to parse

	data := pageData{Version: &util.Version{Tag: "v0.0.0", Date: "2026-01-01T00:00:00Z"}, HasUpdate: true}
	for _, name := range []string{"header", "footer"} {
		var b bytes.Buffer
		if err := tmpl.ExecuteTemplate(&b, name, data); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(strings.ToLower(b.String()), "donate") {
			t.Errorf("%s still links to a donation page", name)
		}
	}
}
