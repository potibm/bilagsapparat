package domain

// EInvoice is the structured data of an electronic invoice (XRechnung, ZUGFeRD / Factur-X), as far as the
// review needs it. Amounts are minor units, rates basis points, dates YYYY-MM-DD.
type EInvoice struct {
	// "cii" (ZUGFeRD 2, Factur-X, XRechnung CII), "ubl" (XRechnung UBL) or "zugferd1".
	Format           string         `json:"format"`
	Number           string         `json:"number"`
	IssueDate        string         `json:"issue_date"`
	DueDate          string         `json:"due_date"`
	Currency         string         `json:"currency"`
	CreditNote       bool           `json:"credit_note"`
	SellerName       string         `json:"seller_name"`
	SellerVATID      string         `json:"seller_vat_id"`
	IBAN             string         `json:"iban"`
	PaymentReference string         `json:"payment_reference"`
	TaxLines         []EInvoiceLine `json:"tax_lines"`
	NetTotal         int64          `json:"net_total"`
	TaxTotal         int64          `json:"tax_total"`
	GrossTotal       int64          `json:"gross_total"`
	DuePayable       int64          `json:"due_payable"`
}

// EInvoiceLine is one VAT rate of the invoice's tax breakdown.
type EInvoiceLine struct {
	TaxRateBP int    `json:"tax_rate_bp"`
	NetAmount int64  `json:"net_amount"`
	TaxAmount int64  `json:"tax_amount"`
	Category  string `json:"category"` // VAT category code (S standard, Z zero, E exempt, AE reverse charge, …)
}
