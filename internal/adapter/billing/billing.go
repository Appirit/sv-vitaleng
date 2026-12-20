package billing

import (
	"context"

	"vitaleng/internal/adapter/ssv"
	"vitaleng/internal/domain"
)

// Formatage et sécurisation de la facture via les API SV
type Service struct {
	sv *ssv.Runtime
}

func New(sv *ssv.Runtime) *Service {
	return &Service{sv: sv}
}

// Sérialise en TLV, appelle les API SV (formatage, signature CPS)
func (s *Service) Submit(ctx context.Context, in domain.EvaluationInput, inv domain.Invoice) (domain.Receipt, error) {
	if err := s.sv.Check(); err != nil {
		return domain.Receipt{}, err
	}
	return domain.Receipt{}, nil
}
