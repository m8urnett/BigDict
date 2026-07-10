// Package target defines the data model describing a discovered dictionary file.
package target

// TargetKind classifies what a discovered file represents.
type TargetKind int

const (
	Unsupported TargetKind = iota
	PositiveDictionary
	ExclusionDictionary
	CandidateUnsafe
)

func (k TargetKind) String() string {
	switch k {
	case PositiveDictionary:
		return "PositiveDictionary"
	case ExclusionDictionary:
		return "ExclusionDictionary"
	case CandidateUnsafe:
		return "CandidateUnsafe"
	default:
		return "Unsupported"
	}
}

// FormatKind identifies which adapter understands a target's file format.
type FormatKind int

const (
	UnknownFormat FormatKind = iota
	PlainWordList
	OfficeDic
	WindowsDefaultDic
	FirefoxPersdict
	ChromiumCustomDictionary
	LibreOfficeDic
	VSCodeSettingsJson
	CSpellJson
	AspellPersonalDictionary
	VimSpellAdd
	EWSoftwareUserDic
	AdobeAddedTxt
	SublimeSettingsJson
	CSpellWordList
	NotepadPPUserDic
	OnlyOfficeAllDic
)

// Confidence expresses how sure discovery/classification is that a target is
// a genuine, safe-to-write user dictionary.
type Confidence int

const (
	Low Confidence = iota
	Medium
	High
)

func (c Confidence) String() string {
	switch c {
	case High:
		return "High"
	case Medium:
		return "Medium"
	default:
		return "Low"
	}
}

// Target describes one discovered candidate dictionary file.
type Target struct {
	AppName    string
	Path       string
	Kind       TargetKind
	Format     FormatKind
	Writable   bool
	Discovery  string
	Confidence Confidence
}

// Eligible reports whether this target may be merged into and written with
// the combined word list.
func (t Target) Eligible() bool {
	return t.Kind == PositiveDictionary && t.Confidence == High && t.Writable
}

// Readable reports whether this target may contribute words to the merge.
// Some trusted formats are intentionally source-only and therefore readable
// even though they are not eligible for write-back.
func (t Target) Readable() bool {
	return t.Kind == PositiveDictionary && t.Confidence == High
}
