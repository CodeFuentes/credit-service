package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/codefuentes/credit-service/internal/domain"
)

func TestPostgresClientRepository_CreateAndGetByID(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN to run integration test")
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresClientRepository(db)
	client := &domain.Client{
		ID:        "it-client-1",
		FullName:  "Integration User",
		Email:     "it-client-1@example.com",
		BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Country:   "UY",
		CreatedAt: time.Now().UTC(),
	}

	err = repo.Create(context.Background(), client)
	require.NoError(t, err)

	got, err := repo.GetByID(context.Background(), client.ID)
	require.NoError(t, err)
	require.Equal(t, client.Email, got.Email)
}
