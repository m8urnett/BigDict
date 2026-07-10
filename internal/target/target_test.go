package target

import "testing"

func TestEligible(t *testing.T) {
	cases := []struct {
		name string
		t    Target
		want bool
	}{
		{"eligible", Target{Kind: PositiveDictionary, Confidence: High, Writable: true}, true},
		{"not writable", Target{Kind: PositiveDictionary, Confidence: High, Writable: false}, false},
		{"medium confidence", Target{Kind: PositiveDictionary, Confidence: Medium, Writable: true}, false},
		{"exclusion kind", Target{Kind: ExclusionDictionary, Confidence: High, Writable: true}, false},
		{"candidate unsafe", Target{Kind: CandidateUnsafe, Confidence: High, Writable: true}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.t.Eligible(); got != c.want {
				t.Errorf("Eligible() = %v, want %v", got, c.want)
			}
		})
	}
}
