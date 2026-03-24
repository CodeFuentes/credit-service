package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/codefuentes/credit-service/internal/domain"
	"github.com/codefuentes/credit-service/internal/repository"
)

type ClientService struct {
	repo repository.ClientRepository
}

func NewClientService(repo repository.ClientRepository) *ClientService {
	return &ClientService{repo: repo}
}

func (s *ClientService) CreateClient(ctx context.Context, c *domain.Client) error {
	c.ID = uuid.NewString()
	c.CreatedAt = time.Now()

	return s.repo.Create(ctx, c)
}

func (s *ClientService) GetClient(ctx context.Context, id string) (*domain.Client, error) {
	return s.repo.GetByID(ctx, id)
}
