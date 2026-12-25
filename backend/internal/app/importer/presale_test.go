package importer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAmount(t *testing.T) {
	for input, want := range map[string]int64{
		"1.234,56": 123456, "1,234.56": 123456, "12,5": 1250, "€ 12.50": 1250, "-3": -300,
		"1.234": 123400, "0,005": 1, "7,00": 700, "": 0,
	} {
		got, err := ParseAmount(input)
		require.NoError(t, err, input)
		assert.Equal(t, want, got, input)
	}

	_, err := ParseAmount("abc")
	assert.Error(t, err)
}

func TestParseDate(t *testing.T) {
	assert.Equal(t, "2026-08-14", ParseDate("14.08.2026 12:00"))
	assert.Equal(t, "2026-08-14", ParseDate("2026-08-14T10:00:00Z"))
	assert.Empty(t, ParseDate("soon"))
}

func TestParsePresaleCSV(t *testing.T) {
	csv := "Datum;Artikel;Anzahl;Einzelpreis;Gebühren;MwSt\n" +
		"01.06.2026;Ticket;2;45,00;1,80;19\n" +
		"03.06.2026;Ticket;1;45,00;0,90;19\n" +
		"02.06.2026;Supporter;1;100,00;2,00;19\n" +
		";;;;;\n"

	result, err := ParsePresaleCSV(strings.NewReader(csv), 1900)
	require.NoError(t, err)
	assert.Equal(t, 3, result.Rows)
	require.Len(t, result.Sources, 2)

	ticket := result.Sources[0]
	assert.Equal(t, "Ticket", ticket.Name)
	assert.Equal(t, 3, ticket.Count)
	assert.EqualValues(t, 13500, ticket.GrossAmount)
	assert.EqualValues(t, 270, ticket.Fees)
	assert.Equal(t, 1900, ticket.TaxRateBP)
	require.NotNil(t, ticket.Date)
	assert.Equal(t, "2026-06-03", *ticket.Date, "the latest date")

	t.Run("gross column, comma separated, no article", func(t *testing.T) {
		result, err := ParsePresaleCSV(strings.NewReader("date,gross,fees\n2026-06-01,90.00,1.80\n"), 700)
		require.NoError(t, err)
		require.Len(t, result.Sources, 1)
		assert.Equal(t, "Presale", result.Sources[0].Name)
		assert.Equal(t, 700, result.Sources[0].TaxRateBP, "default rate")
	})

	t.Run("errors name the line", func(t *testing.T) {
		_, err := ParsePresaleCSV(strings.NewReader("gross\n12,00\nzwölf\n"), 1900)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "line 3")
	})

	t.Run("no amount column", func(t *testing.T) {
		_, err := ParsePresaleCSV(strings.NewReader("date,article\n2026-06-01,Ticket\n"), 1900)
		assert.ErrorIs(t, err, ErrNoAmountColumn)
	})
}
