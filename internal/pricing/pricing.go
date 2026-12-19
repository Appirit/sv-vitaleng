package pricing

import (
	"time"

	"vitaleng/internal/annex2"
	"vitaleng/internal/domain"
)

// Accès aux tarifs, vu du calcul
type Referential interface {
	Lookup(t annex2.TableID, code string, at time.Time) (annex2.Entry, bool)
}

// Calcul : base de remboursement, taux, parts AMO / AMC / patient
type Pricer struct {
	ref Referential
}

func New(ref Referential) *Pricer {
	return &Pricer{ref: ref}
}

// Calcule la facture (montants en centimes)
func (p *Pricer) Price(in domain.EvaluationInput) domain.Invoice {
	return domain.Invoice{}
}
