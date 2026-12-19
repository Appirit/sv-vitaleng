package billing

import "vitaleng/internal/domain"

// Domaine -> flux TLV attendu par les API SV (seul endroit qui connaît le format)
func encode(in domain.EvaluationInput, inv domain.Invoice) ([]byte, error) {
	return nil, nil
}
