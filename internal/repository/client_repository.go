package repository

import (
	"context"

	"github.com/codefuentes/credit-service/internal/domain"
)

type ClientRepository interface {
	Create(ctx context.Context, c *domain.Client) error
	GetByID(ctx context.Context, id string) (*domain.Client, error)
}
