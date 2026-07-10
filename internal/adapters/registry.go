package adapters

import "github.com/m8urnett/BigDict/internal/target"

// For determines which Adapter handles a given FormatKind, or nil if no
// adapter is registered for that format.
func For(format target.FormatKind) Adapter {
	switch format {
	case target.PlainWordList:
		return PlainTextLineAdapter{}
	case target.OfficeDic:
		return OfficeDicAdapter{}
	case target.WindowsDefaultDic:
		return WindowsDefaultDicAdapter{}
	case target.FirefoxPersdict:
		return FirefoxPersdictAdapter{}
	case target.ChromiumCustomDictionary:
		return ChromiumCustomDictionaryAdapter{}
	case target.LibreOfficeDic:
		return LibreOfficeDicAdapter{}
	case target.VSCodeSettingsJson:
		return VSCodeSettingsJsonAdapter{}
	case target.CSpellJson:
		return CSpellJsonAdapter{}
	case target.AspellPersonalDictionary:
		return AspellPersonalDictionaryAdapter{}
	case target.VimSpellAdd:
		return VimSpellAddAdapter{}
	case target.EWSoftwareUserDic:
		return EWSoftwareUserDicAdapter{}
	case target.AdobeAddedTxt:
		return AdobeAddedTxtAdapter{}
	case target.SublimeSettingsJson:
		return SublimeSettingsJsonAdapter{}
	case target.CSpellWordList:
		return CSpellWordListAdapter{}
	case target.NotepadPPUserDic:
		return NotepadPPUserDicAdapter{}
	case target.OnlyOfficeAllDic:
		return OnlyOfficeAllDicAdapter{}
	default:
		return nil
	}
}
