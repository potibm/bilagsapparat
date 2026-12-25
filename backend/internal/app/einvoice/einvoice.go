// Package einvoice reads electronic invoices: XRechnung and ZUGFeRD / Factur-X in the UN/CEFACT Cross
// Industry Invoice syntax (CII), XRechnung in UBL, and the CII XML embedded in a ZUGFeRD / Factur-X PDF.
package einvoice

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/potibm/bilagsapparat/internal/app/domain"
)

// ErrNotEInvoice means the file holds no electronic invoice (a plain PDF or another XML document).
var ErrNotEInvoice = errors.New("not an electronic invoice")

const (
	formatCII = "cii"
	formatUBL = "ubl"

	minorUnitsPerUnit = 100
	roundingFactor    = 2
	basisPointsPerPct = 100

	// ciiDateFormat102 is the only CII date format in use for invoices: YYYYMMDD.
	ciiDateFormat102Length = 8
)

// Parse reads an electronic invoice from an uploaded file (PDF with embedded XML, or XML).
func Parse(content []byte) (*domain.EInvoice, error) {
	content = bytes.TrimPrefix(content, []byte("\xEF\xBB\xBF"))

	if bytes.HasPrefix(content, []byte("%PDF")) {
		embedded, ok := xmlFromPDF(content)
		if !ok {
			return nil, ErrNotEInvoice
		}

		content = embedded
	}

	switch rootElement(content) {
	case "CrossIndustryInvoice":
		return parseCII(content, false)
	case "CrossIndustryDocument":
		return parseCII(content, true)
	case "Invoice":
		return parseUBL(content, false)
	case "CreditNote":
		return parseUBL(content, true)
	default:
		return nil, ErrNotEInvoice
	}
}

// rootElement returns the local name of the XML document's root element ("" when it is not XML).
func rootElement(content []byte) string {
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(content, []byte("\xEF\xBB\xBF"))))
	decoder.CharsetReader = charsetReader

	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}

		if start, ok := token.(xml.StartElement); ok {
			return start.Name.Local
		}
	}
}

// amount parses a decimal amount ("1234.5", "-12.00") into minor units, rounding half away from zero
// beyond two decimals. Empty is zero.
func amount(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	rat, ok := new(big.Rat).SetString(value)
	if !ok {
		return 0, fmt.Errorf("invalid amount %q", value)
	}

	return roundRat(rat.Mul(rat, big.NewRat(minorUnitsPerUnit, 1))), nil
}

// rate parses a VAT percentage ("19", "7.00", "19.5") into basis points.
func rate(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	rat, ok := new(big.Rat).SetString(value)
	if !ok {
		return 0, fmt.Errorf("invalid rate %q", value)
	}

	return int(roundRat(rat.Mul(rat, big.NewRat(basisPointsPerPct, 1)))), nil
}

func roundRat(rat *big.Rat) int64 {
	num := new(big.Int).Set(rat.Num())
	den := rat.Denom()

	negative := num.Sign() < 0
	num.Abs(num)

	quotient, remainder := new(big.Int).QuoRem(num, den, new(big.Int))
	// Half away from zero: round up when twice the remainder reaches the denominator.
	if remainder.Mul(remainder, big.NewInt(roundingFactor)).Cmp(den) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}

	if negative {
		quotient.Neg(quotient)
	}

	return quotient.Int64()
}

// cleanDate accepts YYYY-MM-DD and CII's YYYYMMDD and returns YYYY-MM-DD ("" when unknown).
func cleanDate(value string) string {
	value = strings.TrimSpace(value)

	switch {
	case len(value) == ciiDateFormat102Length && !strings.Contains(value, "-"):
		return value[0:4] + "-" + value[4:6] + "-" + value[6:8]
	case len(value) >= len("2006-01-02"):
		return value[:len("2006-01-02")]
	default:
		return ""
	}
}

// finish fills the totals and normalizes the invoice.
func finish(invoice *domain.EInvoice) {
	invoice.Number = strings.TrimSpace(invoice.Number)
	invoice.SellerName = strings.TrimSpace(invoice.SellerName)
	invoice.IBAN = domain.NormalizeIBAN(invoice.IBAN)
	invoice.PaymentReference = strings.TrimSpace(invoice.PaymentReference)
	invoice.Currency = strings.ToUpper(strings.TrimSpace(invoice.Currency))

	if invoice.NetTotal == 0 && invoice.TaxTotal == 0 {
		for _, line := range invoice.TaxLines {
			invoice.NetTotal += line.NetAmount
			invoice.TaxTotal += line.TaxAmount
		}
	}

	if invoice.GrossTotal == 0 {
		invoice.GrossTotal = invoice.NetTotal + invoice.TaxTotal
	}

	if invoice.DuePayable == 0 {
		invoice.DuePayable = invoice.GrossTotal
	}
}
