package adapters

import (
	"bytes"
	"os"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

// textEncoding identifies which encoding a file was detected/written as, so
// the same encoding can be reused on write-back.
type textEncoding int

const (
	encUTF8 textEncoding = iota
	encUTF16LE
	encUTF16BE
	encANSI
)

var (
	bomUTF8    = []byte{0xEF, 0xBB, 0xBF}
	bomUTF16LE = []byte{0xFF, 0xFE}
	bomUTF16BE = []byte{0xFE, 0xFF}
)

// detected combines the detected charset with whether a BOM was present,
// so encodeText only re-adds a BOM on write when one existed on read.
type detected struct {
	enc textEncoding
	bom bool
}

// detectEncoding inspects a BOM if present, otherwise falls back to ANSI
// (Windows-1252) heuristically when the bytes aren't valid UTF-8.
func detectEncoding(raw []byte) detected {
	switch {
	case bytes.HasPrefix(raw, bomUTF8):
		return detected{enc: encUTF8, bom: true}
	case bytes.HasPrefix(raw, bomUTF16LE):
		return detected{enc: encUTF16LE, bom: true}
	case bytes.HasPrefix(raw, bomUTF16BE):
		return detected{enc: encUTF16BE, bom: true}
	}

	if utf8.Valid(raw) {
		return detected{enc: encUTF8, bom: false}
	}
	return detected{enc: encANSI, bom: false}
}

// decodeText converts raw file bytes (with any BOM stripped) to a UTF-8
// Go string using the given encoding.
func decodeText(raw []byte, d detected) (string, error) {
	switch d.enc {
	case encUTF8:
		raw = bytes.TrimPrefix(raw, bomUTF8)
		return string(raw), nil
	case encUTF16LE:
		raw = bytes.TrimPrefix(raw, bomUTF16LE)
		return decodeWith(raw, unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM))
	case encUTF16BE:
		raw = bytes.TrimPrefix(raw, bomUTF16BE)
		return decodeWith(raw, unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM))
	default: // ANSI
		return decodeWith(raw, charmap.Windows1252)
	}
}

func decodeWith(raw []byte, e encoding.Encoding) (string, error) {
	out, err := e.NewDecoder().Bytes(raw)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// encodeText converts a UTF-8 Go string back to raw bytes for the given
// encoding, re-adding the BOM only if one was present when the file was
// read.
func encodeText(s string, d detected) ([]byte, error) {
	switch d.enc {
	case encUTF8:
		if d.bom {
			return append(append([]byte{}, bomUTF8...), []byte(s)...), nil
		}
		return []byte(s), nil
	case encUTF16LE:
		b, err := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewEncoder().Bytes([]byte(s))
		if err != nil {
			return nil, err
		}
		if d.bom {
			return append(append([]byte{}, bomUTF16LE...), b...), nil
		}
		return b, nil
	case encUTF16BE:
		b, err := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewEncoder().Bytes([]byte(s))
		if err != nil {
			return nil, err
		}
		if d.bom {
			return append(append([]byte{}, bomUTF16BE...), b...), nil
		}
		return b, nil
	default: // ANSI
		return charmap.Windows1252.NewEncoder().Bytes([]byte(s))
	}
}

func readFile(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, asLockedErr(err)
	}
	return b, nil
}
