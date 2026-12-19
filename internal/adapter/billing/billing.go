package billing

import (
	"context"

	"vitaleng/internal/domain"
)

// Formatage et sécurisation de la facture via les API SV
type Service struct{}

func New() *Service {
	return &Service{}
}

// Sérialise en TLV, appelle les API SV (formatage, signature CPS)
func (s *Service) Submit(ctx context.Context, in domain.EvaluationInput, inv domain.Invoice) (domain.Receipt, error) {
	return domain.Receipt{}, nil
}
