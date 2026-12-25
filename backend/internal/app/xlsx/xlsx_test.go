package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleWorkbook() *Workbook {
	date := "2026-08-15"

	return &Workbook{
		Currency: "EUR",
		Sheets: []*Sheet{
			{
				Name:  "Expenses",
				Table: "Expenses",
				Columns: []Column{
					{Name: "Date", Kind: Date},
					{Name: "Category", Kind: Text},
					{Name: "Net", Kind: Money, Total: true},
					{Name: "VAT rate", Kind: Percent},
					{Name: "VAT", Kind: Money, Formula: "ROUND(@Net*@VAT rate,2)", Total: true, CompareWith: "App VAT"},
					{Name: "App VAT", Kind: Money},
					{Name: "Gross", Kind: Money, Formula: "@Net+@VAT", Total: true},
				},
				Rows: [][]any{
					{&date, "Venue & <Infra>", int64(200000), 1900, nil, int64(38000)},
					{"2026-08-16", "Catering", int64(1000), 700, nil, int64(71)},
				},
				TotalLabel: "Total",
			},
			{
				Name:  "Categories",
				Table: "Categories",
				Columns: []Column{
					{Name: "Category"},
					{Name: "Actual", Kind: Money, Formula: "SUMIFS(Expenses[Gross],Expenses[Category],@Category)"},
				},
				Rows: [][]any{{"Catering"}, {"Venue & <Infra>"}},
			},
		},
	}
}

func unzip(t *testing.T, content []byte) map[string]string {
	t.Helper()

	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	require.NoError(t, err)

	files := map[string]string{}

	for _, file := range reader.File {
		handle, err := file.Open()
		require.NoError(t, err)

		data, err := io.ReadAll(handle)
		require.NoError(t, err)

		files[file.Name] = string(data)
	}

	return files
}

func TestWorkbookIsWellFormed(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, sampleWorkbook().Write(&out))

	files := unzip(t, out.Bytes())
	require.Contains(t, files, "xl/worksheets/sheet1.xml")
	require.Contains(t, files, "xl/tables/table2.xml")

	for name, content := range files {
		decoder := xml.NewDecoder(strings.NewReader(content))

		for {
			_, err := decoder.Token()
			if err == io.EOF {
				break
			}

			require.NoError(t, err, name)
		}
	}

	sheet := files["xl/worksheets/sheet1.xml"]
	assert.Contains(t, sheet, `<f>ROUND(Expenses[[#This Row],[Net]]*Expenses[[#This Row],[VAT rate]],2)</f>`)
	assert.Contains(t, sheet, `<v>2000.00</v>`, "money in currency units, exact")
	assert.Contains(t, sheet, `<v>0.1900</v>`, "rate as fraction")
	assert.Contains(t, sheet, `<v>46249</v>`, "2026-08-15 as Excel date")
	assert.Contains(t, sheet, `Venue &amp; &lt;Infra&gt;`)
	assert.Contains(t, sheet, `SUBTOTAL(109,Expenses[Gross])`)
	assert.Contains(t, sheet, `<formula>ROUND(E2-F2,2)&lt;&gt;0</formula>`)

	table := files["xl/tables/table1.xml"]
	assert.Contains(t, table, `ref="A1:G4"`, "header, two rows, totals")
	assert.Contains(t, table, `totalsRowCount="1"`)

	categories := files["xl/worksheets/sheet2.xml"]
	assert.Contains(t, categories,
		`SUMIFS(Expenses[Gross],Expenses[Category],Categories[[#This Row],[Category]])`)
}

func TestEmptyTableKeepsOneRow(t *testing.T) {
	workbook := &Workbook{Sheets: []*Sheet{{Name: "A", Table: "A", Columns: []Column{{Name: "X"}}}}}

	var out bytes.Buffer
	require.NoError(t, workbook.Write(&out))
	assert.Contains(t, unzip(t, out.Bytes())["xl/tables/table1.xml"], `ref="A1:A2"`)
}

func TestHelpers(t *testing.T) {
	assert.Equal(t, "A", ColumnName(0))
	assert.Equal(t, "Z", ColumnName(25))
	assert.Equal(t, "AA", ColumnName(26))
	assert.Equal(t, "-0.05", Decimal(-5, 2))
	assert.Equal(t, "0.0700", Decimal(700, 4))
	assert.Equal(t, "Rechnungsnr'#", quoteColumn("Rechnungsnr#"))
}
