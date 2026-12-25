package importer

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strings"
	"time"

	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// GenericCSV is the name of the generic CSV importer.
const GenericCSV = "generic_csv"

// ErrNoAmountColumn means the CSV has neither a gross column nor count and unit price.
var ErrNoAmountColumn = errors.New("the CSV needs a gross column, or count and unit price")

// presaleColumns maps the internal fields to the header names the generic importer accepts (English and German,
// compared case-insensitively).
var presaleColumns = map[string][]string{
	"date":       {"date", "datum", "order date", "bestelldatum"},
	"article":    {"article", "artikel", "item", "product", "produkt", "ticket", "ticket type", "ticketart"},
	"count":      {"count", "anzahl", "quantity", "menge", "qty"},
	"unit_price": {"unit_price", "unit price", "einzelpreis", "price", "preis"},
	"gross":      {"gross", "brutto", "amount", "betrag", "total", "summe", "umsatz"},
	"fees":       {"fees", "fee", "gebühren", "gebuehren", "gebühr"},
	"vat_rate":   {"vat_rate", "vat rate", "vat", "mwst", "ust", "steuersatz", "tax rate"},
}

// PresaleResult is what the generic presale import read.
type PresaleResult struct {
	Rows    int
	Sources []store.IncomeSource // one per article
}

type presaleRow struct {
	date     string
	article  string
	count    int
	gross    int64
	fees     int64
	rateBP   int
	hasCount bool
}

// ParsePresaleCSV reads a ticket shop export with the generic column names (docs/importers.md) and sums it up
// per article. The delimiter (comma, semicolon or tab) is detected; amounts may use decimal commas.
func ParsePresaleCSV(input io.Reader, defaultRateBP int) (*PresaleResult, error) {
	content, err := io.ReadAll(input)
	if err != nil {
		return nil, fmt.Errorf("reading CSV: %w", err)
	}

	content = bytes.TrimPrefix(content, []byte("\xEF\xBB\xBF"))

	reader := csv.NewReader(bytes.NewReader(content))
	reader.Comma = detectDelimiter(content)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("reading CSV: %w", err)
	}

	if len(records) < 2 { //nolint:mnd // header and at least one row
		return nil, errors.New("the CSV has no rows")
	}

	columns := mapColumns(records[0])
	if _, ok := columns["gross"]; !ok {
		_, hasCount := columns["count"]
		if _, hasPrice := columns["unit_price"]; !hasCount || !hasPrice {
			return nil, ErrNoAmountColumn
		}
	}

	rows, err := presaleRows(records[1:], columns, defaultRateBP)
	if err != nil {
		return nil, err
	}

	return &PresaleResult{Rows: len(rows), Sources: sumByArticle(rows)}, nil
}

func detectDelimiter(content []byte) rune {
	firstLine, _, _ := bytes.Cut(content, []byte("\n"))

	best, bestCount := ',', 0

	for _, candidate := range []rune{';', '\t', ','} {
		if count := bytes.Count(firstLine, []byte(string(candidate))); count > bestCount {
			best, bestCount = candidate, count
		}
	}

	return best
}

func mapColumns(header []string) map[string]int {
	columns := map[string]int{}

	for index, name := range header {
		name = strings.ToLower(strings.TrimSpace(name))

		for field, aliases := range presaleColumns {
			for _, alias := range aliases {
				if _, taken := columns[field]; name == alias && !taken {
					columns[field] = index
				}
			}
		}
	}

	return columns
}

func presaleRows(records [][]string, columns map[string]int, defaultRateBP int) ([]presaleRow, error) {
	rows := make([]presaleRow, 0, len(records))

	var problems []string

	for i, record := range records {
		if isBlank(record) {
			continue
		}

		row, err := presaleRowFrom(record, columns, defaultRateBP)
		if err != nil {
			problems = append(problems, fmt.Sprintf("line %d: %v", i+2, err)) //nolint:mnd // 1-based, header

			continue
		}

		rows = append(rows, row)
	}

	if len(problems) > 0 {
		return nil, fmt.Errorf("invalid rows: %s", strings.Join(problems, "; "))
	}

	return rows, nil
}

func presaleRowFrom(record []string, columns map[string]int, defaultRateBP int) (presaleRow, error) {
	value := func(field string) string {
		index, ok := columns[field]
		if !ok || index >= len(record) {
			return ""
		}

		return strings.TrimSpace(record[index])
	}

	row := presaleRow{article: value("article"), rateBP: defaultRateBP, date: ParseDate(value("date"))}

	if count := value("count"); count != "" {
		amount, err := ParseAmount(count)
		if err != nil {
			return row, fmt.Errorf("count: %w", err)
		}

		row.count, row.hasCount = int(amount/centsPerUnit), true
	}

	var err error

	if gross := value("gross"); gross != "" {
		if row.gross, err = ParseAmount(gross); err != nil {
			return row, fmt.Errorf("gross: %w", err)
		}
	} else {
		price, err := ParseAmount(value("unit_price"))
		if err != nil {
			return row, fmt.Errorf("unit price: %w", err)
		}

		row.gross = price * int64(max(row.count, 1))
	}

	if row.fees, err = ParseAmount(value("fees")); err != nil {
		return row, fmt.Errorf("fees: %w", err)
	}

	if rate := strings.TrimSuffix(value("vat_rate"), "%"); rate != "" {
		amount, err := ParseAmount(rate)
		if err != nil {
			return row, fmt.Errorf("vat rate: %w", err)
		}

		row.rateBP = int(amount) // percent with two decimals = basis points
	}

	return row, nil
}

func isBlank(record []string) bool {
	for _, field := range record {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}

	return true
}

// sumByArticle turns the rows into one income source per article (and VAT rate).
func sumByArticle(rows []presaleRow) []store.IncomeSource {
	type key struct {
		article string
		rateBP  int
	}

	order := []key{}
	sums := map[key]*store.IncomeSource{}

	for _, row := range rows {
		k := key{row.article, row.rateBP}

		source, ok := sums[k]
		if !ok {
			name := row.article
			if name == "" {
				name = "Presale"
			}

			source = &store.IncomeSource{Name: name, TaxRateBP: row.rateBP, ImportRef: "presale:" + name}
			sums[k] = source
			order = append(order, k)
		}

		source.GrossAmount += row.gross
		source.Fees += row.fees

		if row.hasCount {
			source.Count += row.count
		} else {
			source.Count++
		}

		if row.date != "" && (source.Date == nil || row.date > *source.Date) {
			date := row.date
			source.Date = &date
		}
	}

	sources := make([]store.IncomeSource, 0, len(order))
	for _, k := range order {
		sources = append(sources, *sums[k])
	}

	return sources
}

// thousandsGroup is the number of digits a thousands separator groups.
const thousandsGroup = 3

var nonNumeric = regexp.MustCompile(`[^0-9.,\-]`)

// ParseAmount reads an amount as written in exports ("1.234,56", "1,234.56", "12,5", "€ 12.50", "-3") into
// minor units. The last separator followed by one or two digits is the decimal separator; others group
// thousands. Empty is zero.
func ParseAmount(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	cleaned := nonNumeric.ReplaceAllString(value, "")
	if !strings.ContainsAny(cleaned, "0123456789") {
		return 0, fmt.Errorf("%q is not an amount", value)
	}

	lastSeparator := strings.LastIndexAny(cleaned, ".,")
	if lastSeparator >= 0 {
		decimals := len(cleaned) - lastSeparator - 1
		integer := strings.NewReplacer(".", "", ",", "").Replace(cleaned[:lastSeparator])

		thousands := decimals == thousandsGroup && len(integer) <= thousandsGroup &&
			!strings.ContainsAny(cleaned[:lastSeparator], ".,") && strings.TrimPrefix(integer, "-") != "0"

		if thousands {
			cleaned = integer + cleaned[lastSeparator+1:] // "1.234" is a thousand, not 1.234
		} else {
			cleaned = integer + "." + cleaned[lastSeparator+1:]
		}
	}

	rat, ok := new(big.Rat).SetString(cleaned)
	if !ok {
		return 0, fmt.Errorf("%q is not an amount", value)
	}

	cents := rat.Mul(rat, big.NewRat(centsPerUnit, 1))

	rounded := new(big.Float).SetRat(cents)
	if cents.Sign() < 0 {
		rounded.Sub(rounded, big.NewFloat(0.5)) //nolint:mnd // half away from zero
	} else {
		rounded.Add(rounded, big.NewFloat(0.5)) //nolint:mnd // half away from zero
	}

	result, _ := rounded.Int64()

	return result, nil
}

// ParseDate reads YYYY-MM-DD, DD.MM.YYYY or MM/DD/YYYY (with or without a time) and returns YYYY-MM-DD, or "".
func ParseDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	datePart := strings.FieldsFunc(value, func(r rune) bool { return r == ' ' || r == 'T' })[0]

	for _, layout := range []string{time.DateOnly, "02.01.2006", "2.1.2006", "01/02/2006", "02.01.06"} {
		if parsed, err := time.Parse(layout, datePart); err == nil {
			return parsed.Format(time.DateOnly)
		}
	}

	return ""
}
