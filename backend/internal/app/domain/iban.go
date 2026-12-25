package domain

import (
	"math/big"
	"regexp"
	"strings"
)

const (
	ibanLetterOffset = 10 // A = 10, B = 11, …
	ibanModulus      = 97
	ibanCheckBase    = 98
	decimalBase      = 10
)

var ibanFormat = regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z0-9]{11,30}$`)

// NormalizeIBAN removes spaces and upper-cases the IBAN.
func NormalizeIBAN(iban string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(iban), " ", ""))
}

// ValidIBAN checks the format and the ISO 13616 check digits (mod 97).
func ValidIBAN(iban string) bool {
	if !ibanFormat.MatchString(iban) {
		return false
	}

	remainder, ok := ibanRemainder(iban[4:] + iban[:4])

	return ok && remainder == 1
}

// IBANWithCheckDigits builds an IBAN from country code and BBAN (bank code + account number), computing the
// check digits. Used for realistic test data.
func IBANWithCheckDigits(country, bban string) string {
	remainder, _ := ibanRemainder(bban + country + "00")
	check := ibanCheckBase - remainder

	digits := big.NewInt(check).String()
	if check < decimalBase {
		digits = "0" + digits
	}

	return country + digits + bban
}

// ibanRemainder converts letters to numbers (A = 10 …) and returns the value mod 97.
func ibanRemainder(value string) (int64, bool) {
	var digits strings.Builder

	for _, r := range value {
		if r >= 'A' && r <= 'Z' {
			digits.WriteString(big.NewInt(int64(r-'A') + ibanLetterOffset).String())
		} else {
			digits.WriteRune(r)
		}
	}

	number, ok := new(big.Int).SetString(digits.String(), decimalBase)
	if !ok {
		return 0, false
	}

	return new(big.Int).Mod(number, big.NewInt(ibanModulus)).Int64(), true
}
