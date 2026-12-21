package orchestrator

import (
	"context"
	"time"

	"vitaleng/internal/domain"
)

// Ports : besoins de l'orchestrateur, implémentés par les adaptateurs

type CardReader interface {
	ReadVitale(ctx context.Context) ([]domain.Beneficiary, error)
	ReadVitaleSerialNum(ctx context.Context) (string, error)
	ReadCPS(ctx context.Context) ([]domain.Practitioner, error)
}

type RightsChecker interface {
	CheckRights(ctx context.Context, b domain.Beneficiary, at time.Time) (domain.Beneficiary, error)
}

type Evaluator interface {
	Evaluate(in domain.EvaluationInput) domain.Result
}

type Biller interface {
	Submit(ctx context.Context, in domain.EvaluationInput, inv domain.Invoice) (domain.Receipt, error)
}
