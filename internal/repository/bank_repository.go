package repository

import (
	"context"

	"github.com/codefuentes/credit-service/internal/domain"
)

type BankRepository interface {
	Create(ctx context.Context, b *domain.Bank) error
	GetByID(ctx context.Context, id string) (*domain.Bank, error)
}
