package coverage

import "vitaleng/internal/rules"

// Règles de prise en charge : exonérations, tiers payant, parcours de soins
func All() []rules.Rule {
	return []rules.Rule{exoneration{}, thirdParty{}}
}

// Exonération cohérente avec les droits du bénéficiaire
type exoneration struct{}

func (exoneration) ID() string             { return "COV-001" }
func (exoneration) Ref() string            { return "" }
func (exoneration) Check(c *rules.Context) {}

// Tiers payant autorisé dans la situation
type thirdParty struct{}

func (thirdParty) ID() string             { return "COV-010" }
func (thirdParty) Ref() string            { return "" }
func (thirdParty) Check(c *rules.Context) {}
