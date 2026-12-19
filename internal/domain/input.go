package domain

import "time"

// Entrée d'une évaluation : tout ce dont le moteur a besoin, rien de plus
type EvaluationInput struct {
	RefDate      time.Time // date des soins : fixe la réglementation applicable
	Settings     BillingSettings
	Practitioner Practitioner
	Beneficiary  Beneficiary
	Acts         []Act
	ThirdParty   bool
}
