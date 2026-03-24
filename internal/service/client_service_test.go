package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/codefuentes/credit-service/internal/domain"
)

type clientRepoSpy struct {
	created *domain.Client
}

func (r *clientRepoSpy) Create(_ context.Context, c *domain.Client) error {
	r.created = c
	return nil
}

func (r *clientRepoSpy) GetByID(context.Context, string) (*domain.Client, error) {
	return r.created, nil
}

func TestCreateClientSetsIDAndCreatedAt(t *testing.T) {
	repo := &clientRepoSpy{}
	svc := NewClientService(repo)
	input := &domain.Client{
		FullName:  "Alice Doe",
		Email:     "alice@example.com",
		BirthDate: time.Date(1992, time.May, 1, 0, 0, 0, 0, time.UTC),
		Country:   "UY",
	}

	err := svc.CreateClient(context.Background(), input)

	require.NoError(t, err)
	require.NotEmpty(t, input.ID)
	require.False(t, input.CreatedAt.IsZero())
}
