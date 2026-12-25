package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTax(t *testing.T) {
	assert.EqualValues(t, 2346, TaxFromNet(12345, 1900))
	assert.EqualValues(t, 0, TaxFromNet(5000, 0))

	for _, tc := range []struct {
		gross    int64
		rate     int
		net, vat int64
	}{
		{11900, 1900, 10000, 1900},
		{2380, 1900, 2000, 380},
		{107, 700, 100, 7},
		{999, 1900, 839, 160},
		{500, 0, 500, 0},
	} {
		net, vat := SplitGross(tc.gross, tc.rate)
		assert.Equal(t, tc.net, net, tc.gross)
		assert.Equal(t, tc.vat, vat, tc.gross)
		assert.Equal(t, tc.gross, net+vat, "net + VAT is always the gross")
	}
}
