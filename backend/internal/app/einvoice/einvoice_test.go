package einvoice

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/potibm/bilagsapparat/internal/app/domain"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()

	content, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)

	return content
}

// zugferdPDF builds a minimal PDF that embeds the XML Flate-compressed, like ZUGFeRD / Factur-X generators do.
func zugferdPDF(t *testing.T, xmlContent []byte) []byte {
	t.Helper()

	var compressed bytes.Buffer

	writer := zlib.NewWriter(&compressed)
	_, err := writer.Write(xmlContent)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	var pdf bytes.Buffer

	pdf.WriteString("%PDF-1.7\n%\xE2\xE3\xCF\xD3\n")
	pdf.WriteString("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	pdf.WriteString("3 0 obj\n<< /Length 44 >>\nstream\nBT /F1 12 Tf 72 712 Td (Rechnung) Tj ET\nendstream\nendobj\n")

	header := "4 0 obj\n<< /Type /EmbeddedFile /Subtype /text#2Fxml /Filter /FlateDecode /Length %d >>\nstream\n"
	fmt.Fprintf(&pdf, header, compressed.Len())
	pdf.Write(compressed.Bytes())
	pdf.WriteString("\nendstream\nendobj\n%%EOF\n")

	return pdf.Bytes()
}

func assertCII(t *testing.T, invoice *domain.EInvoice) {
	t.Helper()

	assert.Equal(t, "cii", invoice.Format)
	assert.Equal(t, "RE-2026-0815", invoice.Number)
	assert.Equal(t, "2026-08-15", invoice.IssueDate)
	assert.Equal(t, "2026-09-14", invoice.DueDate)
	assert.Equal(t, "EUR", invoice.Currency)
	assert.False(t, invoice.CreditNote)
	assert.Equal(t, "Hallen Vermietung GmbH", invoice.SellerName)
	assert.Equal(t, "DE123456789", invoice.SellerVATID)
	assert.Equal(t, "DE89370400440532013000", invoice.IBAN)
	assert.Equal(t, "RE-2026-0815 Evoke", invoice.PaymentReference)
	assert.Equal(t, []domain.EInvoiceLine{
		{TaxRateBP: 1900, NetAmount: 200000, TaxAmount: 38000, Category: "S"},
		{TaxRateBP: 700, NetAmount: 15000, TaxAmount: 1050, Category: "S"},
	}, invoice.TaxLines, "header breakdown only, not the line items")
	assert.EqualValues(t, 215000, invoice.NetTotal)
	assert.EqualValues(t, 39050, invoice.TaxTotal)
	assert.EqualValues(t, 254050, invoice.GrossTotal)
	assert.EqualValues(t, 254050, invoice.DuePayable)
}

func TestParseCII(t *testing.T) {
	invoice, err := Parse(readFixture(t, "xrechnung-cii.xml"))
	require.NoError(t, err)
	assertCII(t, invoice)
}

func TestParseZUGFeRDPDF(t *testing.T) {
	invoice, err := Parse(zugferdPDF(t, readFixture(t, "xrechnung-cii.xml")))
	require.NoError(t, err)
	assertCII(t, invoice)
}

func TestParseUBL(t *testing.T) {
	invoice, err := Parse(readFixture(t, "xrechnung-ubl.xml"))
	require.NoError(t, err)

	assert.Equal(t, "ubl", invoice.Format)
	assert.Equal(t, "2026-4711", invoice.Number)
	assert.Equal(t, "2026-08-20", invoice.IssueDate)
	assert.Equal(t, "2026-09-03", invoice.DueDate)
	assert.Equal(t, "Toilettenservice Nord", invoice.SellerName)
	assert.Equal(t, "DE987654321", invoice.SellerVATID)
	assert.Equal(t, "DE02120300000000202051", invoice.IBAN)
	assert.Equal(t, "4711", invoice.PaymentReference)
	assert.Equal(t, []domain.EInvoiceLine{{TaxRateBP: 1900, NetAmount: 50000, TaxAmount: 9500, Category: "S"}},
		invoice.TaxLines)
	assert.EqualValues(t, 59500, invoice.GrossTotal)
}

func TestParseZUGFeRD1(t *testing.T) {
	invoice, err := Parse(zugferdPDF(t, readFixture(t, "zugferd1.xml")))
	require.NoError(t, err)

	assert.Equal(t, "zugferd1", invoice.Format)
	assert.Equal(t, "471102", invoice.Number)
	assert.Equal(t, "2013-03-05", invoice.IssueDate)
	assert.Equal(t, "2013-04-04", invoice.DueDate)
	assert.Equal(t, "Lieferant GmbH", invoice.SellerName)
	assert.Equal(t, "DE08700901001234567890", invoice.IBAN)
	assert.Equal(t, []domain.EInvoiceLine{
		{TaxRateBP: 700, NetAmount: 27500, TaxAmount: 1925, Category: "S"},
		{TaxRateBP: 1900, NetAmount: 19800, TaxAmount: 3762, Category: "S"},
	}, invoice.TaxLines)
	assert.EqualValues(t, 52987, invoice.GrossTotal)
}

func TestPDFStreams(t *testing.T) {
	streams := PDFStreams(zugferdPDF(t, readFixture(t, "xrechnung-cii.xml")))
	require.Len(t, streams, 2)
	assert.Empty(t, streams[0].Root, "page content is no XML")
	assert.Equal(t, "CrossIndustryInvoice", streams[1].Root)
	assert.Contains(t, streams[1].Dictionary, "/EmbeddedFile")
}

func TestParseLatin1(t *testing.T) {
	content := bytes.Replace(readFixture(t, "xrechnung-cii.xml"),
		[]byte(`encoding="UTF-8"`), []byte(`encoding="ISO-8859-1"`), 1)
	content = bytes.Replace(content, []byte("Hallen Vermietung"), []byte("M\xFCller Hallen"), 1)

	invoice, err := Parse(content)
	require.NoError(t, err)
	assert.Equal(t, "Müller Hallen GmbH", invoice.SellerName)
}

func TestNotAnEInvoice(t *testing.T) {
	for name, content := range map[string][]byte{
		"plain PDF":  []byte("%PDF-1.4\n1 0 obj\n<< /Length 4 >>\nstream\nabcd\nendstream\nendobj\n%%EOF"),
		"other XML":  []byte(`<?xml version="1.0"?><note><to>x</to></note>`),
		"JPEG bytes": {0xFF, 0xD8, 0xFF, 0xE0},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(content)
			assert.ErrorIs(t, err, ErrNotEInvoice)
		})
	}
}

func TestAmountsAndRates(t *testing.T) {
	for input, want := range map[string]int64{
		"1234.5": 123450, "0.005": 1, "-12.00": -1200, "": 0, "19.999": 2000,
	} {
		got, err := amount(input)
		require.NoError(t, err, input)
		assert.Equal(t, want, got, input)
	}

	bp, err := rate("19.5")
	require.NoError(t, err)
	assert.Equal(t, 1950, bp)

	_, err = amount("12,50")
	assert.Error(t, err)
}
