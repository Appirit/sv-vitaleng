package rules

import (
	"testing"

	"vitaleng/internal/domain"
)

// Non-régression : une ligne = un cas réglementaire (dont scénarios CNDA)
func TestEvaluate(t *testing.T) {
	cases := []struct {
		name      string
		in        domain.EvaluationInput
		wantRules []string // règles attendues en violation
	}{
		// TODO
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {})
	}
}
