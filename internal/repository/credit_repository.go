package repository

import (
	"context"

	"github.com/codefuentes/credit-service/internal/domain"
)

type CreditRepository interface {
	Create(ctx context.Context, c *domain.Credit) error
	GetByID(ctx context.Context, id string) (*domain.Credit, error)
}
