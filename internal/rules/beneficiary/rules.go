package beneficiary

import "vitaleng/internal/rules"

// Règles bénéficiaire : identification, droits AMO/AMC à la date des soins
func All() []rules.Rule {
	return []rules.Rule{rightsOpen{}}
}

// Droits AMO ouverts à la date des soins
type rightsOpen struct{}

func (rightsOpen) ID() string             { return "BEN-001" }
func (rightsOpen) Ref() string            { return "" }
func (rightsOpen) Check(c *rules.Context) {}
