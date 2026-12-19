package catalog

import (
	"slices"

	"vitaleng/internal/rules"
	"vitaleng/internal/rules/acts"
	"vitaleng/internal/rules/beneficiary"
	"vitaleng/internal/rules/coverage"
	"vitaleng/internal/rules/practitioner"
)

// Catalogue complet : seul endroit qui assemble les familles de règles
func All() []rules.Rule {
	return slices.Concat(beneficiary.All(), practitioner.All(), acts.All(), coverage.All())
}
