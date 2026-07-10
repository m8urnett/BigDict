package classify

import "testing"

func TestIsExclusionDictionary(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{`C:\Users\me\AppData\Roaming\Microsoft\Spelling\en-US\default.exc`, true},
		{`C:\dict\exclusion.dic`, true},
		{`C:\dict\prohibit_custom.txt`, true},
		{`C:\dict\default.dic`, false},
	}
	for _, c := range cases {
		if got := IsExclusionDictionary(c.path); got != c.want {
			t.Errorf("IsExclusionDictionary(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestClassifyAmbiguousName(t *testing.T) {
	cases := []struct {
		name        string
		filename    string
		trustedPath bool
		want        AmbiguityReason
	}{
		{"en_US.multi always skipped", "en_US.multi", false, ReasonAspellMulti},
		{"any .multi skipped", "foo.multi", false, ReasonAspellMulti},
		{"wordsEN skipped", "wordsEN", false, ReasonCSpellBuiltin},
		{"wordsEn skipped", "wordsEn", false, ReasonCSpellBuiltin},
		{"en_us ambiguous", "en_us", false, ReasonAmbiguousName},
		{"en_US.dic untrusted skipped", "en_US.dic", false, ReasonSystemDic},
		{"en_US.dic trusted path allowed", "en_US.dic", true, ReasonNotAmbiguous},
		{"spellfile skipped", "spellfile", false, ReasonNotAFilename},
		{"unrelated name not ambiguous", "Custom Dictionary.txt", false, ReasonNotAmbiguous},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ClassifyAmbiguousName(c.filename, c.trustedPath)
			if got != c.want {
				t.Errorf("ClassifyAmbiguousName(%q, %v) = %q, want %q", c.filename, c.trustedPath, got, c.want)
			}
		})
	}
}

func TestPathProvesTrustedDic(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{`C:\Users\me\AppData\Roaming\Microsoft\UProof\CUSTOM.DIC`, true},
		{`C:/Users/me/AppData/Roaming/microsoft/uproof/custom.dic`, true},
		{`C:\Users\me\AppData\Roaming\Microsoft\Office\RoamingCustom.dic`, true},
		{`C:\Users\me\AppData\Roaming\Microsoft\Office\FooCustom.dic`, false},
		{`C:\Users\me\AppData\Roaming\Microsoft\Spelling\en-US\default.dic`, true},
		{`C:\Users\me\AppData\Roaming\LibreOffice\4\user\wordbook\standard.dic`, true},
		{`C:\Users\me\AppData\Local\ONLYOFFICE\DesktopEditors\data\dictionaries\all\all.dic`, true},
		{`C:\Users\me\AppData\Roaming\SomeApp\en_US.dic`, false},
		{`C:\Users\me\AppData\Local\Adobe\Linguistics\UserDictionaries\Adobe Custom Dictionary\en-US\added.dic`, false},
	}
	for _, c := range cases {
		if got := PathProvesTrustedDic(c.path); got != c.want {
			t.Errorf("PathProvesTrustedDic(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestPathProvesTrustedAdobeDictionary(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{`C:\Users\me\AppData\Local\Adobe\Linguistics\UserDictionaries\Adobe Custom Dictionary\en-US\added.txt`, true},
		{`C:/Users/me/AppData/Local/Adobe/Linguistics/UserDictionaries/Adobe Custom Dictionary/en-US/added.dic`, true},
		{`C:\Users\me\AppData\Local\Adobe\Linguistics\UserDictionaries\Adobe Custom Dictionary\en-US\other.dic`, false},
		{`C:\Users\me\AppData\Roaming\SomeApp\added.txt`, false},
	}
	for _, c := range cases {
		if got := PathProvesTrustedAdobeDictionary(c.path); got != c.want {
			t.Errorf("PathProvesTrustedAdobeDictionary(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}
