package orchestrator

import (
	"context"
	"errors"
	"time"

	"vitaleng/internal/domain"
)

var ErrBlocking = errors.New("violations bloquantes : facturation refusée")

// Dépendances injectées par cmd
type Deps struct {
	Cards     CardReader
	Rights    RightsChecker
	Evaluator Evaluator
	Biller    Biller
	Settings  domain.BillingSettings // paramètres de facturation par défaut du poste
}

// Orchestrateur sans état : chaque opération reçoit tout ce dont elle a besoin.
// L'état d'une facture en cours appartient à l'appelant (client de l'API, ou
// session de compatibilité Pyxvital).
type Orchestrator struct {
	Deps
}

func New(d Deps) *Orchestrator {
	return &Orchestrator{Deps: d}
}

// Lit la CPS : une entrée par situation de facturation
func (o *Orchestrator) ReadCPS(ctx context.Context) ([]domain.Practitioner, error) {
	return o.Cards.ReadCPS(ctx)
}

// Lit la carte Vitale : une entrée par bénéficiaire
func (o *Orchestrator) ReadVitale(ctx context.Context) ([]domain.Beneficiary, error) {
	return o.Cards.ReadVitale(ctx)
}

// Consulte ADRi pour un bénéficiaire à la date des soins ; renvoie le bénéficiaire enrichi
func (o *Orchestrator) CheckRights(ctx context.Context, b domain.Beneficiary, at time.Time) (domain.Beneficiary, error) {
	return o.Rights.CheckRights(ctx, b, at)
}

// Évalue la saisie : violations, consignes et facture calculée
func (o *Orchestrator) Evaluate(in domain.EvaluationInput) domain.Result {
	return o.Evaluator.Evaluate(in)
}

// Réévalue avec autorité puis facture ; refuse si violation bloquante.
// Ne jamais se fier à une évaluation antérieure : toujours réévaluer ici.
func (o *Orchestrator) Submit(ctx context.Context, in domain.EvaluationInput) (domain.Receipt, error) {
	res := o.Evaluator.Evaluate(in)
	if res.Blocking() || res.Invoice == nil {
		return domain.Receipt{}, ErrBlocking
	}
	return o.Biller.Submit(ctx, in, *res.Invoice)
}
