package adapters

// The following formats are all plain one-word-per-line files with no
// format-specific header or structure, so they reuse PlainTextLineAdapter's
// behavior directly. They are kept as distinct types so callers can select
// an adapter by target.FormatKind without a shared fallback case masking a
// missing mapping.

// WindowsDefaultDicAdapter handles %APPDATA%\Microsoft\Spelling\*\default.dic.
type WindowsDefaultDicAdapter struct{ PlainTextLineAdapter }

// FirefoxPersdictAdapter handles Firefox/Thunderbird persdict.dat.
type FirefoxPersdictAdapter struct{ PlainTextLineAdapter }

// ChromiumCustomDictionaryAdapter handles Chromium-family Custom
// Dictionary.txt files, including Electron-style copies (Slack, Notion, etc).
type ChromiumCustomDictionaryAdapter struct{ PlainTextLineAdapter }

// EWSoftwareUserDicAdapter handles en-US_User.dic. Discovery only ever
// emits this target from trusted EWSoftware/Visual Studio Spell Checker
// paths, so the adapter itself does not re-derive path trust.
type EWSoftwareUserDicAdapter struct{ PlainTextLineAdapter }

// AdobeAddedTxtAdapter handles added.txt and added.dic. Discovery only ever
// emits this target from trusted Adobe Linguistics/UserDictionaries paths, so
// the adapter itself does not re-derive path trust.
type AdobeAddedTxtAdapter struct{ PlainTextLineAdapter }

// OnlyOfficeAllDicAdapter handles ONLYOFFICE Desktop Editors all.dic files.
// Discovery only ever emits this target from the trusted per-user ONLYOFFICE
// dictionary path.
type OnlyOfficeAllDicAdapter struct{ PlainTextLineAdapter }
