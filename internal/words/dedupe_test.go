package words

import (
	"reflect"
	"testing"
)

func TestDedupePreferenceOrder(t *testing.T) {
	cases := []struct {
		name  string
		input []string
		want  []string
	}{
		{"oauth then OAuth prefers internal uppercase", []string{"oauth", "OAuth"}, []string{"OAuth"}},
		{"github then GitHub prefers internal uppercase", []string{"github", "GitHub"}, []string{"GitHub"}},
		{"accented duplicate keeps first seen", []string{"résumé", "résumé"}, []string{"résumé"}},
		{"no collision keeps both, in order", []string{"apple", "banana"}, []string{"apple", "banana"}},
		{"first seen wins when neither has internal uppercase", []string{"foo", "FOO"}, []string{"foo"}},
		{"internal uppercase wins even if seen second across three", []string{"oauth", "Oauth", "OAuth"}, []string{"OAuth"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Dedupe(c.input)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Dedupe(%v) = %v, want %v", c.input, got, c.want)
			}
		})
	}
}
