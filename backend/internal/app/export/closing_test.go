package export

import (
	"testing"
	"time"

	"github.com/potibm/bilagsapparat/internal/app/closing"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
	"github.com/potibm/bilagsapparat/internal/app/xlsx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCashIncomeSheet(t *testing.T) {
	l := LabelsFor("en")
	countedAt := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	c := &Closing{
		CashRegister: true,
		Register: &store.CashRegister{
			OpeningBalance: 20000, Counts: map[string]int{"5000": 4}, CountedAt: &countedAt,
		},
		Handovers: []store.CashHandover{{Amount: 30000}},
		Summary:   closing.Summary{Handovers: 30000, RegisterIncome: 30000},
	}

	assert.Equal(t, [][]any{
		{"Opening balance", int64(20000), int64(20000)},
		{"Handovers", xlsx.Formula("SUM(Handovers[Amount])"), int64(30000)},
		{"Final count", xlsx.Formula("SUM(CashCount[Amount])"), int64(20000)},
		{"Cash income", xlsx.Formula("B3+B4-B2"), int64(30000)},
	}, cashIncomeSheet(c, l).Rows)

	income := incomeSheet(c, l).Rows
	require.Len(t, income, 1)
	assert.Equal(t, xlsx.Formula("'Cash income'!B5"), income[0][4])
}

// Without a final count the income is the handovers; a count saved but not finished does not enter it.
func TestCashIncomeWithoutFinalCount(t *testing.T) {
	l := LabelsFor("en")
	c := &Closing{
		CashRegister: true,
		Register:     &store.CashRegister{OpeningBalance: 20000, Counts: map[string]int{"5000": 4}},
		Handovers:    []store.CashHandover{{Amount: 30000}},
		Summary:      closing.Summary{Handovers: 30000, RegisterIncome: 10000},
	}

	assert.Equal(t, []any{"Final count", int64(0), int64(0)}, cashIncomeSheet(c, l).Rows[2])
	assert.Len(t, incomeSheet(c, l).Rows, 1)
}

func TestNoCashIncomeBeforeCountOrHandover(t *testing.T) {
	l := LabelsFor("de")
	c := &Closing{CashRegister: true, Register: &store.CashRegister{OpeningBalance: 20000}}

	assert.Len(t, cashIncomeSheet(c, l).Rows, 3)
	assert.Empty(t, incomeSheet(c, l).Rows)
}
