package words

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		want   string
		wantOK bool
	}{
		{"trims whitespace", "  hello  ", "hello", true},
		{"empty rejected", "   ", "", false},
		{"BOM stripped", string(bomRune) + "hello", "hello", true},
		{"control char rejected", "hel\x00lo", "", false},
		{"tab control char rejected", "hel\tlo", "", false},
		{"backslash rejected", "foo\\bar", "", false},
		{"forward slash rejected", "foo/bar", "", false},
		{"too long rejected", strings.Repeat("a", 129), "", false},
		{"exactly max length ok", strings.Repeat("a", 128), strings.Repeat("a", 128), true},
		{"NFC normalizes decomposed accents", "résumé", "résumé", true},
		{"apostrophe preserved", "don't", "don't", true},
		{"hyphen preserved", "well-known", "well-known", true},
		{"phrase preserved", "  two words  ", "two words", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := Normalize(c.input)
			if ok != c.wantOK {
				t.Fatalf("Normalize(%q) ok = %v, want %v", c.input, ok, c.wantOK)
			}
			if ok && got != c.want {
				t.Fatalf("Normalize(%q) = %q, want %q", c.input, got, c.want)
			}
		})
	}
}
