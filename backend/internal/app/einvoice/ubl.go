package einvoice

import (
	"fmt"

	"github.com/potibm/bilagsapparat/internal/app/domain"
)

// ublInvoice is the part of a UBL invoice or credit note the review needs.
type ublInvoice struct {
	ID        string `xml:"ID"`
	IssueDate string `xml:"IssueDate"`
	DueDate   string `xml:"DueDate"`
	Currency  string `xml:"DocumentCurrencyCode"`
	Supplier  struct {
		Name      string `xml:"PartyName>Name"`
		LegalName string `xml:"PartyLegalEntity>RegistrationName"`
		TaxScheme []struct {
			CompanyID string `xml:"CompanyID"`
			Scheme    string `xml:"TaxScheme>ID"`
		} `xml:"PartyTaxScheme"`
	} `xml:"AccountingSupplierParty>Party"`
	PaymentMeans []struct {
		PaymentID string `xml:"PaymentID"`
		IBAN      string `xml:"PayeeFinancialAccount>ID"`
		DueDate   string `xml:"PaymentDueDate"`
	} `xml:"PaymentMeans"`
	TaxTotals []struct {
		TaxAmount string `xml:"TaxAmount"`
		Subtotals []struct {
			Taxable  string `xml:"TaxableAmount"`
			Tax      string `xml:"TaxAmount"`
			Percent  string `xml:"TaxCategory>Percent"`
			Category string `xml:"TaxCategory>ID"`
		} `xml:"TaxSubtotal"`
	} `xml:"TaxTotal"`
	Totals struct {
		TaxExclusive string `xml:"TaxExclusiveAmount"`
		TaxInclusive string `xml:"TaxInclusiveAmount"`
		Payable      string `xml:"PayableAmount"`
	} `xml:"LegalMonetaryTotal"`
}

func parseUBL(content []byte, creditNote bool) (*domain.EInvoice, error) {
	var doc ublInvoice
	if err := unmarshal(content, &doc); err != nil {
		return nil, fmt.Errorf("reading UBL invoice: %w", err)
	}

	invoice := &domain.EInvoice{
		Format:     formatUBL,
		Number:     doc.ID,
		IssueDate:  cleanDate(doc.IssueDate),
		DueDate:    cleanDate(doc.DueDate),
		Currency:   doc.Currency,
		CreditNote: creditNote,
		SellerName: doc.Supplier.Name,
	}

	if invoice.SellerName == "" {
		invoice.SellerName = doc.Supplier.LegalName
	}

	for _, scheme := range doc.Supplier.TaxScheme {
		if scheme.Scheme == "VAT" {
			invoice.SellerVATID = scheme.CompanyID
		}
	}

	for _, means := range doc.PaymentMeans {
		if invoice.IBAN == "" {
			invoice.IBAN = means.IBAN
		}

		if invoice.PaymentReference == "" {
			invoice.PaymentReference = means.PaymentID
		}

		if invoice.DueDate == "" {
			invoice.DueDate = cleanDate(means.DueDate)
		}
	}

	// The first TaxTotal is in the document currency and carries the breakdown.
	if len(doc.TaxTotals) > 0 {
		var err error
		if invoice.TaxTotal, err = amount(doc.TaxTotals[0].TaxAmount); err != nil {
			return nil, err
		}

		for _, sub := range doc.TaxTotals[0].Subtotals {
			line, err := taxLine(sub.Taxable, sub.Tax, sub.Percent, sub.Category)
			if err != nil {
				return nil, err
			}

			invoice.TaxLines = append(invoice.TaxLines, line)
		}
	}

	if err := ublTotals(invoice, doc.Totals.TaxExclusive, doc.Totals.TaxInclusive, doc.Totals.Payable); err != nil {
		return nil, err
	}

	finish(invoice)

	return invoice, nil
}

func ublTotals(invoice *domain.EInvoice, net, gross, payable string) error {
	var err error

	if invoice.NetTotal, err = amount(net); err != nil {
		return err
	}

	if invoice.GrossTotal, err = amount(gross); err != nil {
		return err
	}

	invoice.DuePayable, err = amount(payable)

	return err
}
