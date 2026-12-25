package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidIBAN(t *testing.T) {
	for _, iban := range []string{"DE89370400440532013000", "GB82WEST12345698765432", "NO9386011117947"} {
		assert.True(t, ValidIBAN(iban), iban)
	}

	for _, iban := range []string{"", "DE00370400440532013000", "DE8937040044053201300!", "1234"} {
		assert.False(t, ValidIBAN(iban), iban)
	}

	assert.Equal(t, "DE89370400440532013000", NormalizeIBAN(" de89 3704 0044 0532 0130 00 "))
}

func TestIBANWithCheckDigits(t *testing.T) {
	assert.Equal(t, "DE89370400440532013000", IBANWithCheckDigits("DE", "370400440532013000"))
	assert.Equal(t, "GB82WEST12345698765432", IBANWithCheckDigits("GB", "WEST12345698765432"))

	for _, bban := range []string{"100000000000000000", "500105175407324931", "120300000000202051"} {
		assert.True(t, ValidIBAN(IBANWithCheckDigits("DE", bban)), bban)
	}
}
