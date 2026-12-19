package practitioner

import "vitaleng/internal/rules"

// Règles praticien : situation de facturation, secteur, mode d'exercice
func All() []rules.Rule {
	return []rules.Rule{validSituation{}}
}

// Situation de facturation cohérente avec les paramètres du poste
type validSituation struct{}

func (validSituation) ID() string             { return "PS-001" }
func (validSituation) Ref() string            { return "" }
func (validSituation) Check(c *rules.Context) {}
