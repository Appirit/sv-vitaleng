package adri

import (
	"context"
	"time"

	"vitaleng/internal/domain"
)

// Client du téléservice ADRi
type Client struct {
	endpoint string
}

func New(endpoint string) *Client {
	return &Client{endpoint: endpoint}
}

// Retourne le bénéficiaire enrichi de ses droits à la date donnée
func (c *Client) CheckRights(ctx context.Context, b domain.Beneficiary, at time.Time) (domain.Beneficiary, error) {
	return b, nil
}
