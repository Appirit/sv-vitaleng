package acts

import "vitaleng/internal/rules"

// Règles actes : codes valides à la date, cumuls, incompatibilités
func All() []rules.Rule {
	return []rules.Rule{knownCode{}, cumulation{}}
}

// Code d'acte existant à la date des soins
type knownCode struct{}

func (knownCode) ID() string             { return "ACT-001" }
func (knownCode) Ref() string            { return "" }
func (knownCode) Check(c *rules.Context) {}

// Règles de cumul entre actes
type cumulation struct{}

func (cumulation) ID() string             { return "ACT-010" }
func (cumulation) Ref() string            { return "" }
func (cumulation) Check(c *rules.Context) {}
