package einvoice

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strings"
)

// maxEmbeddedXMLBytes bounds the decompressed size of one PDF stream that is checked for an invoice.
const maxEmbeddedXMLBytes = 10 << 20

var (
	streamStart = regexp.MustCompile(`>>\s*stream\r?\n`)
	objectStart = regexp.MustCompile(`\d+\s+\d+\s+obj\b`)
)

// xmlFromPDF finds the invoice XML that ZUGFeRD / Factur-X embed in a PDF/A-3. Instead of a full PDF parser it
// looks at every stream: plain or Flate-compressed ones whose content is a CII or UBL invoice are taken. The
// embedded file stream cannot live inside an object stream, so it is always found this way.
func xmlFromPDF(pdf []byte) ([]byte, bool) {
	for _, match := range streamStart.FindAllIndex(pdf, -1) {
		dict := dictionaryBefore(pdf, match[0])
		start := match[1]

		end := bytes.Index(pdf[start:], []byte("endstream"))
		if end < 0 {
			continue
		}

		data := pdf[start : start+end]

		content, ok := streamContent(dict, data)
		if !ok {
			continue
		}

		if isInvoiceRoot(rootElement(content)) {
			return content, true
		}
	}

	return nil, false
}

func isInvoiceRoot(root string) bool {
	switch root {
	case "CrossIndustryInvoice", "CrossIndustryDocument", "Invoice", "CreditNote":
		return true
	default:
		return false
	}
}

// StreamInfo describes one stream of a PDF, for diagnosing files whose invoice is not found.
type StreamInfo struct {
	Offset     int
	Dictionary string
	Root       string // root element when the stream is XML
	Skipped    string // why the content was not read
}

// PDFStreams lists the streams of a PDF the way xmlFromPDF sees them.
func PDFStreams(pdf []byte) []StreamInfo {
	var streams []StreamInfo

	for _, match := range streamStart.FindAllIndex(pdf, -1) {
		dict := dictionaryBefore(pdf, match[0])
		info := StreamInfo{Offset: match[1], Dictionary: strings.Join(strings.Fields(string(dict)), " ")}

		end := bytes.Index(pdf[match[1]:], []byte("endstream"))

		switch content, ok := streamContent(dict, pdfSlice(pdf, match[1], end)); {
		case end < 0:
			info.Skipped = "no endstream"
		case !ok:
			info.Skipped = "filter not readable"
		default:
			info.Root = rootElement(content)
		}

		streams = append(streams, info)
	}

	return streams
}

func pdfSlice(pdf []byte, start, length int) []byte {
	if length < 0 {
		return nil
	}

	return pdf[start : start+length]
}

// dictionaryBefore returns the object dictionary that ends at position end (up to the object's header).
func dictionaryBefore(pdf []byte, end int) []byte {
	begin := max(0, end-4096) //nolint:mnd // dictionaries of embedded files are short

	window := pdf[begin:end]

	headers := objectStart.FindAllIndex(window, -1)
	if len(headers) > 0 {
		window = window[headers[len(headers)-1][1]:]
	}

	return window
}

func streamContent(dict, data []byte) ([]byte, bool) {
	switch {
	case bytes.Contains(dict, []byte("/FlateDecode")):
		if bytes.Contains(dict, []byte("/DecodeParms")) {
			return nil, false // predictors are used for images, not for embedded XML
		}

		reader, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, false
		}

		content, err := io.ReadAll(io.LimitReader(reader, maxEmbeddedXMLBytes))
		if err != nil && len(content) == 0 {
			return nil, false
		}

		return content, true
	case bytes.Contains(dict, []byte("/Filter")):
		return nil, false
	default:
		return bytes.TrimSpace(data), true
	}
}
