package safeio

import "testing"

func TestCheckWordCount(t *testing.T) {
	cases := []struct {
		name    string
		want    []string
		got     []string
		wantErr bool
	}{
		{"matching", []string{"a", "b"}, []string{"a", "b"}, false},
		{"matching different order", []string{"a", "b"}, []string{"b", "a"}, false},
		{"count mismatch", []string{"a", "b"}, []string{"a"}, true},
		{"unexpectedly empty", []string{"a", "b"}, nil, true},
		{"both empty ok", nil, nil, false},
		{"different words same count", []string{"a", "b"}, []string{"a", "c"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := CheckWordCount("path", c.want, c.got)
			if (err != nil) != c.wantErr {
				t.Fatalf("CheckWordCount() error = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}
