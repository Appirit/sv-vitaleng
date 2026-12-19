package domain

// Facture calculée, prête à être sérialisée en TLV
type Invoice struct {
	Lines   []InvoiceLine
	Total   Cents
	Amo     Cents
	Amc     Cents
	Patient Cents
}

// Ligne de facture
type InvoiceLine struct {
	Act     Act
	Base    Cents // base de remboursement
	RatePct int   // taux de prise en charge
	Amo     Cents
}

// Retour des API SV après formatage et sécurisation
type Receipt struct {
	InvoiceNumber string
	Payload       []byte
}
