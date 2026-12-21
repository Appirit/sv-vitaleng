package orchestrator

import "vitaleng/internal/domain"

// État d'une session de facturation
type State int

const (
	StateNew State = iota
	StateCardsRead
	StateRightsChecked
	StateEntering
	StateSubmitted
)

// Session : une facture en cours
type Session struct {
	ID            string
	State         State
	Beneficiaries []domain.Beneficiary  // lus sur la carte, au choix
	Situations    []domain.Practitioner // lues sur la CPS, au choix

	// choix parmi les listes ci-dessus, nil = pas encore choisi
	Beneficiary *domain.Beneficiary
	Situation   *domain.Practitioner

	Input domain.EvaluationInput
	Last  domain.Result // dernier résultat (consignes UI)
}
