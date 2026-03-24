package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/codefuentes/credit-service/internal/domain"
	"github.com/codefuentes/credit-service/internal/repository"
)

type BankService struct {
	repo repository.BankRepository
}

func NewBankService(repo repository.BankRepository) *BankService {
	return &BankService{repo: repo}
}

func (s *BankService) CreateBank(ctx context.Context, b *domain.Bank) error {
	b.ID = uuid.NewString()
	return s.repo.Create(ctx, b)
}

func (s *BankService) GetBank(ctx context.Context, id string) (*domain.Bank, error) {
	return s.repo.GetByID(ctx, id)
}
