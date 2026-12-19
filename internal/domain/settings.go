package domain

// Mode d'exercice
type ExerciseMode int

const (
	ModeLiberal ExerciseMode = iota
	ModeSalaried
)

// Paramètres de facturation (configuration du poste)
type BillingSettings struct {
	Place             string // lieu d'exécution
	TariffContract    string // contrat tarifaire du praticien
	TariffZone        string
	Mode              ExerciseMode
	ThirdPartyDefault bool // tiers payant par défaut
}
