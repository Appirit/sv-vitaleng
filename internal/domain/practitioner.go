package domain

// Origine de l'identification du praticien
type PsSource int

const (
	SourceCPS  PsSource = iota // carte CPS physique
	SourceECPS                 // e-CPS / Pro Santé Connect
)

// Praticien dans une situation de facturation donnée
type Practitioner struct {
	BillingID string // numéro de facturation AM
	RppsID    string
	Specialty string
	Sector    string // secteur conventionnel
	Source    PsSource
}
