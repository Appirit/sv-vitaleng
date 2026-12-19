package rules

import (
	"time"

	"vitaleng/internal/annex2"
	"vitaleng/internal/domain"
)

// Accès aux référentiels, vu du moteur (implémenté par annex2.Store)
type Referential interface {
	Lookup(t annex2.TableID, code string, at time.Time) (annex2.Entry, bool)
	List(t annex2.TableID, at time.Time) []annex2.Entry
	Version() string
}

// Calcul des montants (implémenté par pricing.Pricer)
type Pricer interface {
	Price(in domain.EvaluationInput) domain.Invoice
}
