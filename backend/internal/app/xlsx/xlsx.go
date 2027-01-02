// Package xlsx writes the small subset of Office Open XML spreadsheets the exports need: one Excel table per
// sheet (with structured references, filters and a totals row), live formulas, currency, percent and date
// formats, frozen headers and conditional formatting. Formulas carry no cached values; Excel recalculates on
// open.
package xlsx

import (
	"archive/zip"
	"fmt"
	"io"
	"strings"
	"time"
)

// Kind is the type and format of a column's cells.
type Kind int

// Column kinds.
const (
	Text    Kind = iota
	Money        // minor units (int64) shown with the currency format
	Percent      // basis points (int) shown as percent
	Date         // "YYYY-MM-DD" (string or *string)
	Bool
	Integer
)

// Formula is a cell value that Excel computes, for a single cell of a column without its own Formula. Unlike
// a column formula it is written as it is (no "@" expansion).
type Formula string

// Column is one column of a sheet's table.
type Column struct {
	Name  string
	Kind  Kind
	Width float64
	// Formula makes the column calculated (an Excel calculated column). Use structured references; "@x" is
	// expanded to this row's column x of the sheet's table.
	Formula string
	// Total adds this column's sum to the totals row.
	Total bool
	// CompareWith names a column holding the app's value; cells that differ are highlighted.
	CompareWith string
}

// Sheet is a worksheet holding one table that starts at A1.
type Sheet struct {
	Name    string // sheet tab name
	Table   string // table name for structured references (letters, digits, underscores)
	Columns []Column
	// Rows hold one value per column; values of formula columns are ignored.
	Rows       [][]any
	TotalLabel string // label of the totals row; no totals row when empty
}

// Workbook is a set of sheets plus the currency used for money formats.
type Workbook struct {
	Sheets   []*Sheet
	Currency string
}

const excelEpoch = "1899-12-30"

// alphabet is the number of letters in column names.
const alphabet = 26

// firstPrintable is the first character XML 1.0 allows besides tab and line breaks.
const firstPrintable = 0x20

// Write writes the workbook as .xlsx.
func (w *Workbook) Write(out io.Writer) error {
	archive := zip.NewWriter(out)

	files := []struct {
		name    string
		content string
	}{
		{"[Content_Types].xml", w.contentTypes()},
		{"_rels/.rels", rootRels},
		{"xl/workbook.xml", w.workbookXML()},
		{"xl/_rels/workbook.xml.rels", w.workbookRels()},
		{"xl/styles.xml", w.stylesXML()},
	}

	for i, sheet := range w.Sheets {
		n := i + 1
		files = append(files,
			struct{ name, content string }{fmt.Sprintf("xl/worksheets/sheet%d.xml", n), sheet.sheetXML()},
			struct{ name, content string }{fmt.Sprintf("xl/worksheets/_rels/sheet%d.xml.rels", n), sheetRels(n)},
			struct{ name, content string }{fmt.Sprintf("xl/tables/table%d.xml", n), sheet.tableXML(n)},
		)
	}

	for _, file := range files {
		writer, err := archive.Create(file.name)
		if err != nil {
			return fmt.Errorf("writing %s: %w", file.name, err)
		}

		if _, err := io.WriteString(writer, file.content); err != nil {
			return fmt.Errorf("writing %s: %w", file.name, err)
		}
	}

	if err := archive.Close(); err != nil {
		return fmt.Errorf("closing workbook: %w", err)
	}

	return nil
}

const rootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" ` +
	`Target="xl/workbook.xml"/></Relationships>`

func (w *Workbook) contentTypes() string {
	var b strings.Builder

	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ` +
		`ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/styles.xml" ` +
		`ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)

	for i := range w.Sheets {
		fmt.Fprintf(&b, `<Override PartName="/xl/worksheets/sheet%d.xml" `+
			`ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
		fmt.Fprintf(&b, `<Override PartName="/xl/tables/table%d.xml" `+
			`ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.table+xml"/>`, i+1)
	}

	b.WriteString(`</Types>`)

	return b.String()
}

func (w *Workbook) workbookXML() string {
	var b strings.Builder

	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)

	for i, sheet := range w.Sheets {
		fmt.Fprintf(&b, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, escape(sheet.Name), i+1, i+1)
	}

	b.WriteString(`</sheets><calcPr calcId="191029" fullCalcOnLoad="1"/></workbook>`)

	return b.String()
}

func (w *Workbook) workbookRels() string {
	var b strings.Builder

	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)

	for i := range w.Sheets {
		fmt.Fprintf(&b, `<Relationship Id="rId%d" `+
			`Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" `+
			`Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
	}

	fmt.Fprintf(&b, `<Relationship Id="rId%d" `+
		`Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" `+
		`Target="styles.xml"/></Relationships>`, len(w.Sheets)+1)

	return b.String()
}

func sheetRels(n int) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/table" `+
		`Target="../tables/table%d.xml"/></Relationships>`, n)
}

// Cell styles (index into cellXfs).
const (
	styleDefault = iota
	styleHeader
	styleMoney
	stylePercent
	styleDate
	styleInteger
	styleTotalLabel
	styleTotalMoney
)

func (w *Workbook) stylesXML() string {
	currency := escape(strings.ReplaceAll(w.Currency, `"`, ""))

	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<numFmts count="2">` +
		`<numFmt numFmtId="164" formatCode="#,##0.00\ &quot;` + currency + `&quot;"/>` +
		`<numFmt numFmtId="165" formatCode="yyyy\-mm\-dd"/>` +
		`</numFmts>` +
		`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font>` +
		`<font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
		`<fills count="2"><fill><patternFill patternType="none"/></fill>` +
		`<fill><patternFill patternType="gray125"/></fill></fills>` +
		`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
		`<cellXfs count="8">` +
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
		`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/>` +
		`<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
		`<xf numFmtId="10" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
		`<xf numFmtId="165" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
		`<xf numFmtId="1" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
		`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/>` +
		`<xf numFmtId="164" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1" applyNumberFormat="1"/>` +
		`</cellXfs>` +
		`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>` +
		`<dxfs count="1"><dxf><font><color rgb="FF9C0006"/></font>` +
		`<fill><patternFill><bgColor rgb="FFFFC7CE"/></patternFill></fill></dxf></dxfs>` +
		`</styleSheet>`
}

func kindStyle(kind Kind) int {
	switch kind {
	case Money:
		return styleMoney
	case Percent:
		return stylePercent
	case Date:
		return styleDate
	case Integer:
		return styleInteger
	default:
		return styleDefault
	}
}

// dataRows is the number of table data rows (a table needs at least one).
func (s *Sheet) dataRows() int {
	return max(1, len(s.Rows))
}

func (s *Sheet) lastRow() int {
	last := 1 + s.dataRows()
	if s.TotalLabel != "" {
		last++
	}

	return last
}

func (s *Sheet) columnIndex(name string) int {
	for i, column := range s.Columns {
		if column.Name == name {
			return i
		}
	}

	return -1
}

func (s *Sheet) sheetXML() string {
	var b strings.Builder

	last := ColumnName(len(s.Columns) - 1)

	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	fmt.Fprintf(&b, `<dimension ref="A1:%s%d"/>`, last, s.lastRow())
	b.WriteString(`<sheetViews><sheetView workbookViewId="0">` +
		`<pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/>` +
		`</sheetView></sheetViews><sheetFormatPr defaultRowHeight="15"/><cols>`)

	for i, column := range s.Columns {
		width := column.Width
		if width == 0 {
			width = 14
		}

		fmt.Fprintf(&b, `<col min="%d" max="%d" width="%g" customWidth="1"/>`, i+1, i+1, width)
	}

	b.WriteString(`</cols><sheetData>`)
	s.writeHeader(&b)

	for r := range s.dataRows() {
		s.writeRow(&b, r)
	}

	if s.TotalLabel != "" {
		s.writeTotals(&b)
	}

	b.WriteString(`</sheetData>`)
	s.writeConditionalFormats(&b)
	b.WriteString(`<tableParts count="1"><tablePart r:id="rId1"/></tableParts></worksheet>`)

	return b.String()
}

func (s *Sheet) writeHeader(b *strings.Builder) {
	b.WriteString(`<row r="1">`)

	for i, column := range s.Columns {
		writeString(b, cellRef(i, 1), column.Name, styleHeader)
	}

	b.WriteString(`</row>`)
}

func (s *Sheet) writeRow(b *strings.Builder, r int) {
	row := r + 2 //nolint:mnd // data starts below the header row
	fmt.Fprintf(b, `<row r="%d">`, row)

	for i, column := range s.Columns {
		ref := cellRef(i, row)
		style := kindStyle(column.Kind)

		if column.Formula != "" {
			fmt.Fprintf(b, `<c r="%s" s="%d"><f>%s</f></c>`, ref, style, escape(s.expand(column.Formula)))

			continue
		}

		if r >= len(s.Rows) || i >= len(s.Rows[r]) {
			continue
		}

		writeValue(b, ref, column.Kind, style, s.Rows[r][i])
	}

	b.WriteString(`</row>`)
}

func (s *Sheet) writeTotals(b *strings.Builder) {
	row := s.lastRow()
	fmt.Fprintf(b, `<row r="%d">`, row)

	for i, column := range s.Columns {
		switch {
		case i == 0:
			writeString(b, cellRef(i, row), s.TotalLabel, styleTotalLabel)
		case column.Total:
			fmt.Fprintf(b, `<c r="%s" s="%d"><f>SUBTOTAL(109,%s[%s])</f></c>`,
				cellRef(i, row), styleTotalMoney, s.Table, escape(quoteColumn(column.Name)))
		}
	}

	b.WriteString(`</row>`)
}

func (s *Sheet) writeConditionalFormats(b *strings.Builder) {
	priority := 1

	for i, column := range s.Columns {
		other := s.columnIndex(column.CompareWith)
		if column.CompareWith == "" || other < 0 {
			continue
		}

		first, lastRow := cellRef(i, 2), 1+s.dataRows() //nolint:mnd // first data row
		fmt.Fprintf(b, `<conditionalFormatting sqref="%s:%s">`, first, cellRef(i, lastRow))
		fmt.Fprintf(b, `<cfRule type="expression" dxfId="0" priority="%d"><formula>ROUND(%s-%s,2)&lt;&gt;0</formula>`+
			`</cfRule></conditionalFormatting>`, priority, first, cellRef(other, 2)) //nolint:mnd // first data row
		priority++
	}
}

// expand turns "@Column" into this row's structured reference: Table[[#This Row],[Column]]. Column names
// end at the next character that is not part of a name (letters, digits, spaces between words, ".").
func (s *Sheet) expand(formula string) string {
	var b strings.Builder

	for i := 0; i < len(formula); i++ {
		if formula[i] != '@' {
			b.WriteByte(formula[i])

			continue
		}

		name, length := s.columnAt(formula[i+1:])
		if length == 0 {
			b.WriteByte('@')

			continue
		}

		fmt.Fprintf(&b, "%s[[#This Row],[%s]]", s.Table, quoteColumn(name))

		i += length
	}

	return b.String()
}

// columnAt returns the longest column name of the sheet at the start of text.
func (s *Sheet) columnAt(text string) (name string, length int) {
	best := ""

	for _, column := range s.Columns {
		if strings.HasPrefix(text, column.Name) && len(column.Name) > len(best) {
			best = column.Name
		}
	}

	return best, len(best)
}

func (s *Sheet) tableXML(n int) string {
	var b strings.Builder

	ref := fmt.Sprintf("A1:%s%d", ColumnName(len(s.Columns)-1), s.lastRow())
	filterRef := fmt.Sprintf("A1:%s%d", ColumnName(len(s.Columns)-1), 1+s.dataRows())

	totals := ""
	if s.TotalLabel != "" {
		totals = ` totalsRowCount="1"`
	}

	fmt.Fprintf(&b, `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<table xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" id="%d" name="%s" displayName="%s" `+
		`ref="%s"%s><autoFilter ref="%s"/><tableColumns count="%d">`,
		n, s.Table, s.Table, ref, totals, filterRef, len(s.Columns))

	for i, column := range s.Columns {
		fmt.Fprintf(&b, `<tableColumn id="%d" name="%s"`, i+1, escape(column.Name))

		switch {
		case i == 0 && s.TotalLabel != "":
			fmt.Fprintf(&b, ` totalsRowLabel="%s"`, escape(s.TotalLabel))
		case column.Total && s.TotalLabel != "":
			b.WriteString(` totalsRowFunction="sum"`)
		}

		if column.Formula != "" {
			fmt.Fprintf(&b, `><calculatedColumnFormula>%s</calculatedColumnFormula></tableColumn>`,
				escape(s.expand(column.Formula)))
		} else {
			b.WriteString(`/>`)
		}
	}

	b.WriteString(`</tableColumns><tableStyleInfo name="TableStyleMedium2" showFirstColumn="0" ` +
		`showLastColumn="0" showRowStripes="1" showColumnStripes="0"/></table>`)

	return b.String()
}

func writeValue(b *strings.Builder, ref string, kind Kind, style int, value any) {
	switch v := value.(type) {
	case nil:
		return
	case Formula:
		fmt.Fprintf(b, `<c r="%s" s="%d"><f>%s</f></c>`, ref, style, escape(string(v)))
	case *string:
		if v != nil {
			writeValue(b, ref, kind, style, *v)
		}
	case string:
		if kind == Date {
			if serial, ok := dateSerial(v); ok {
				fmt.Fprintf(b, `<c r="%s" s="%d"><v>%d</v></c>`, ref, style, serial)
			}

			return
		}

		writeString(b, ref, v, style)
	case bool:
		flag := 0
		if v {
			flag = 1
		}

		fmt.Fprintf(b, `<c r="%s" t="b"><v>%d</v></c>`, ref, flag)
	case int64:
		writeNumber(b, ref, kind, style, v)
	case int:
		writeNumber(b, ref, kind, style, int64(v))
	default:
		writeString(b, ref, fmt.Sprint(v), style)
	}
}

func writeNumber(b *strings.Builder, ref string, kind Kind, style int, value int64) {
	switch kind {
	case Money:
		fmt.Fprintf(b, `<c r="%s" s="%d"><v>%s</v></c>`, ref, style, Decimal(value, 2)) //nolint:mnd // cents
	case Percent:
		fmt.Fprintf(b, `<c r="%s" s="%d"><v>%s</v></c>`, ref, style, Decimal(value, 4)) //nolint:mnd // bp
	default:
		fmt.Fprintf(b, `<c r="%s" s="%d"><v>%d</v></c>`, ref, style, value)
	}
}

func writeString(b *strings.Builder, ref, value string, style int) {
	fmt.Fprintf(b, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`,
		ref, style, escape(value))
}

// Decimal formats an integer with the given number of implied decimals (12345, 2 → "123.45"), exactly.
func Decimal(value int64, decimals int) string {
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}

	scale := int64(1)
	for range decimals {
		scale *= 10
	}

	return fmt.Sprintf("%s%d.%0*d", sign, value/scale, decimals, value%scale)
}

func dateSerial(value string) (int64, bool) {
	date, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil {
		return 0, false
	}

	epoch, _ := time.Parse(time.DateOnly, excelEpoch)

	return int64(date.Sub(epoch).Hours() / 24), true //nolint:mnd // hours per day
}

// ColumnName returns the letters of a zero-based column index (0 → A, 26 → AA).
func ColumnName(index int) string {
	name := ""

	for index >= 0 {
		name = string(rune('A'+index%alphabet)) + name
		index = index/alphabet - 1
	}

	return name
}

func cellRef(column, row int) string {
	return fmt.Sprintf("%s%d", ColumnName(column), row)
}

// quoteColumn escapes the characters with a special meaning inside a structured reference column name.
func quoteColumn(name string) string {
	return strings.NewReplacer("'", "''", "[", "'[", "]", "']", "#", "'#").Replace(name)
}

func escape(value string) string {
	var b strings.Builder

	for _, r := range value {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\t', '\n', '\r':
			b.WriteRune(r)
		default:
			if r < firstPrintable {
				continue // not allowed in XML 1.0
			}

			b.WriteRune(r)
		}
	}

	return b.String()
}
