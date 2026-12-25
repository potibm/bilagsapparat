package einvoice

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// unmarshal decodes XML in UTF-8 or ISO-8859-1 / Windows-1252 (older ZUGFeRD generators use Latin-1).
func unmarshal(content []byte, target any) error {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.CharsetReader = charsetReader

	return decoder.Decode(target)
}

func charsetReader(label string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(label) {
	case "utf-8", "utf8", "us-ascii":
		return input, nil
	case "iso-8859-1", "iso8859-1", "latin1", "latin-1", "windows-1252", "cp1252":
		return latin1Reader(input)
	default:
		return nil, fmt.Errorf("unsupported XML encoding %q", label)
	}
}

// latin1Reader converts Latin-1 to UTF-8 (each byte is the code point; close enough for Windows-1252 names).
func latin1Reader(input io.Reader) (io.Reader, error) {
	raw, err := io.ReadAll(input)
	if err != nil {
		return nil, fmt.Errorf("reading XML: %w", err)
	}

	out := make([]byte, 0, len(raw))
	for _, b := range raw {
		out = utf8.AppendRune(out, rune(b))
	}

	return bytes.NewReader(out), nil
}
