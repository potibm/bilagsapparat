package einvoice

import (
	"fmt"

	"github.com/potibm/bilagsapparat/internal/app/domain"
)

// ciiCreditNoteType is the UNTDID 1001 document type of a credit note.
const ciiCreditNoteType = "381"

// formatZUGFeRD1 is the older ZUGFeRD 1.x syntax (CrossIndustryDocument), still common in sample files.
const formatZUGFeRD1 = "zugferd1"

type ciiDocument struct {
	ID        string `xml:"ID"`
	TypeCode  string `xml:"TypeCode"`
	IssueDate string `xml:"IssueDateTime>DateTimeString"`
}

type ciiParty struct {
	Name          string `xml:"Name"`
	Registrations []struct {
		ID struct {
			Value  string `xml:",chardata"`
			Scheme string `xml:"schemeID,attr"`
		} `xml:"ID"`
	} `xml:"SpecifiedTaxRegistration"`
}

type ciiSummation struct {
	TaxBasis   string   `xml:"TaxBasisTotalAmount"`
	TaxTotal   []string `xml:"TaxTotalAmount"`
	Grand      string   `xml:"GrandTotalAmount"`
	DuePayable string   `xml:"DuePayableAmount"`
}

// ciiSettlement covers both CII versions: ZUGFeRD 1.x names the rate and the summation differently.
type ciiSettlement struct {
	PaymentReference string `xml:"PaymentReference"`
	Currency         string `xml:"InvoiceCurrencyCode"`
	PaymentMeans     []struct {
		IBAN string `xml:"PayeePartyCreditorFinancialAccount>IBANID"`
	} `xml:"SpecifiedTradeSettlementPaymentMeans"`
	Taxes []struct {
		Calculated string `xml:"CalculatedAmount"`
		Basis      string `xml:"BasisAmount"`
		Category   string `xml:"CategoryCode"`
		Rate       string `xml:"RateApplicablePercent"`
		RateV1     string `xml:"ApplicablePercent"`
	} `xml:"ApplicableTradeTax"`
	Terms []struct {
		DueDate string `xml:"DueDateDateTime>DateTimeString"`
	} `xml:"SpecifiedTradePaymentTerms"`
	Summation   ciiSummation `xml:"SpecifiedTradeSettlementHeaderMonetarySummation"`
	SummationV1 ciiSummation `xml:"SpecifiedTradeSettlementMonetarySummation"`
}

type ciiTransaction struct {
	Seller     ciiParty      `xml:"ApplicableHeaderTradeAgreement>SellerTradeParty"`
	Settlement ciiSettlement `xml:"ApplicableHeaderTradeSettlement"`
}

type ciiTransactionV1 struct {
	Seller     ciiParty      `xml:"ApplicableSupplyChainTradeAgreement>SellerTradeParty"`
	Settlement ciiSettlement `xml:"ApplicableSupplyChainTradeSettlement"`
}

// ciiInvoice is the part of a CII invoice the review needs, in the current syntax (CrossIndustryInvoice:
// ZUGFeRD 2, Factur-X, XRechnung) and in ZUGFeRD 1.x (CrossIndustryDocument). Tags without namespace match
// any namespace.
type ciiInvoice struct {
	Document      ciiDocument      `xml:"ExchangedDocument"`
	DocumentV1    ciiDocument      `xml:"HeaderExchangedDocument"`
	Transaction   ciiTransaction   `xml:"SupplyChainTradeTransaction"`
	TransactionV1 ciiTransactionV1 `xml:"SpecifiedSupplyChainTradeTransaction"`
}

func parseCII(content []byte, version1 bool) (*domain.EInvoice, error) {
	var doc ciiInvoice
	if err := unmarshal(content, &doc); err != nil {
		return nil, fmt.Errorf("reading CII invoice: %w", err)
	}

	format, document, seller, settlement, summation := formatCII, doc.Document, doc.Transaction.Seller,
		doc.Transaction.Settlement, doc.Transaction.Settlement.Summation
	if version1 {
		format, document, seller, settlement = formatZUGFeRD1, doc.DocumentV1, doc.TransactionV1.Seller,
			doc.TransactionV1.Settlement
		summation = settlement.SummationV1
	}

	invoice := &domain.EInvoice{
		Format:           format,
		Number:           document.ID,
		IssueDate:        cleanDate(document.IssueDate),
		Currency:         settlement.Currency,
		CreditNote:       document.TypeCode == ciiCreditNoteType,
		SellerName:       seller.Name,
		PaymentReference: settlement.PaymentReference,
	}

	for _, registration := range seller.Registrations {
		if registration.ID.Scheme == "VA" {
			invoice.SellerVATID = registration.ID.Value
		}
	}

	for _, means := range settlement.PaymentMeans {
		if means.IBAN != "" {
			invoice.IBAN = means.IBAN

			break
		}
	}

	for _, terms := range settlement.Terms {
		if due := cleanDate(terms.DueDate); due != "" {
			invoice.DueDate = due

			break
		}
	}

	for _, tax := range settlement.Taxes {
		percent := tax.Rate
		if percent == "" {
			percent = tax.RateV1
		}

		line, err := taxLine(tax.Basis, tax.Calculated, percent, tax.Category)
		if err != nil {
			return nil, err
		}

		invoice.TaxLines = append(invoice.TaxLines, line)
	}

	if err := ciiTotals(invoice, summation); err != nil {
		return nil, err
	}

	finish(invoice)

	return invoice, nil
}

func ciiTotals(invoice *domain.EInvoice, summation ciiSummation) error {
	var err error

	if invoice.NetTotal, err = amount(summation.TaxBasis); err != nil {
		return err
	}

	// TaxTotalAmount may appear twice (invoice currency and accounting currency): the first is the invoice's.
	if len(summation.TaxTotal) > 0 {
		if invoice.TaxTotal, err = amount(summation.TaxTotal[0]); err != nil {
			return err
		}
	}

	if invoice.GrossTotal, err = amount(summation.Grand); err != nil {
		return err
	}

	invoice.DuePayable, err = amount(summation.DuePayable)

	return err
}

func taxLine(basis, calculated, percent, category string) (domain.EInvoiceLine, error) {
	net, err := amount(basis)
	if err != nil {
		return domain.EInvoiceLine{}, err
	}

	tax, err := amount(calculated)
	if err != nil {
		return domain.EInvoiceLine{}, err
	}

	bp, err := rate(percent)
	if err != nil {
		return domain.EInvoiceLine{}, err
	}

	return domain.EInvoiceLine{TaxRateBP: bp, NetAmount: net, TaxAmount: tax, Category: category}, nil
}
