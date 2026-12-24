package installer

import (
	"frozeniron/moddata"
	"reflect"
	"slices"
	"testing"

	"github.com/unknown321/datfpk/fpk"
)

func entries(names ...string) []fpk.Entry {
	res := make([]fpk.Entry, len(names))
	for i, n := range names {
		res[i].FilePath.Data = n
	}
	return res
}

func names(e []fpk.Entry) []string {
	res := make([]string, len(e))
	for i, v := range e {
		res[i] = v.FilePath.Data
	}
	return res
}

func TestDeleteEntries(t *testing.T) {
	tests := []struct {
		name        string
		entries     []string
		delete      []string
		wantKept    []string
		wantMissing []string
	}{
		{"one", []string{"a", "b", "c"}, []string{"b"}, []string{"a", "c"}, nil},
		{"several, any order", []string{"a", "b", "c", "d"}, []string{"d", "a"}, []string{"b", "c"}, nil},
		{"nothing to delete", []string{"a"}, nil, []string{"a"}, nil},
		{"missing names in order", []string{"a"}, []string{"y", "a", "x"}, []string{}, []string{"y", "x"}},
		{"only the first duplicate", []string{"a", "b", "a"}, []string{"a"}, []string{"b", "a"}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := entries(tt.entries...)
			del := slices.Clone(tt.delete)

			kept, missing := deleteEntries(in, del)
			if got := names(kept); !reflect.DeepEqual(got, tt.wantKept) {
				t.Errorf("kept %q, want %q", got, tt.wantKept)
			}
			if !reflect.DeepEqual(missing, tt.wantMissing) {
				t.Errorf("missing %q, want %q", missing, tt.wantMissing)
			}
			if !reflect.DeepEqual(del, tt.delete) && !(len(del) == 0 && len(tt.delete) == 0) {
				t.Errorf("names to delete changed to %q", del)
			}
			if got := names(in); !reflect.DeepEqual(got, tt.entries) {
				t.Errorf("entries changed to %q", got)
			}
		})
	}
}

// Installing twice in one installer session used to fail: the first run deleted from moddata.ReplaceInFPK's lists in
// place and left empty names behind.
func TestDeleteEntriesKeepsModdataIntact(t *testing.T) {
	before := make([][]string, len(moddata.ReplaceInFPK))
	for i, f := range moddata.ReplaceInFPK {
		before[i] = slices.Clone(f.Delete)
	}

	for run := 0; run < 2; run++ {
		for i, f := range moddata.ReplaceInFPK {
			_, missing := deleteEntries(entries(before[i]...), f.Delete)
			if len(missing) != 0 {
				t.Fatalf("run %d, %s: missing %q", run+1, f.Source.NameInQar, missing)
			}
		}
	}

	for i, f := range moddata.ReplaceInFPK {
		if !reflect.DeepEqual(f.Delete, before[i]) {
			t.Errorf("%s: delete list changed to %q", f.Source.NameInQar, f.Delete)
		}
	}
}
