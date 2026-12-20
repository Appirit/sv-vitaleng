package rules

import (
	"time"

	"github.com/Appirit/sv-annexe2.git"
	"vitaleng/internal/domain"
)

// Accès aux référentiels, vu du moteur (implémenté par annexe2.Store)
type Referential interface {
	Lookup(t annexe2.TableID, code string, at time.Time) (annexe2.Entry, bool)
	List(t annexe2.TableID, at time.Time) []annexe2.Entry
	Version() string
}

// Calcul des montants (implémenté par pricing.Pricer)
type Pricer interface {
	Price(in domain.EvaluationInput) domain.Invoice
}
