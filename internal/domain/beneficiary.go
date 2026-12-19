package domain

import "time"

// Origine de l'identification du bénéficiaire
type IdentSource int

const (
	SourceVitaleCard IdentSource = iota // carte Vitale physique
	SourceApCV                          // application carte Vitale
	SourceAdri                          // ADRi sans carte
	SourceManual                        // saisie manuelle (mode dégradé)
)

// Bénéficiaire normalisé, indépendant de la source
type Beneficiary struct {
	Nir       string // NIR de l'ouvrant droit
	BirthDate string // date AM, peut être lunaire : pas de time.Time
	BirthRank int
	Quality   string
	Regime    string
	Fund      string
	Center    string
	Coverages []Coverage
	Source    IdentSource
}

// Type de couverture
type CoverageKind int

const (
	CoverageAMO CoverageKind = iota
	CoverageAMC
)

// Période de droits
type Coverage struct {
	Kind  CoverageKind
	Code  string // situation, exonération, nature d'assurance...
	Start time.Time
	End   time.Time // zéro = sans fin
}
