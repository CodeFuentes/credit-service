package repository

import (
	"context"
	"database/sql"

	"github.com/codefuentes/credit-service/internal/domain"
)

type PostgresClientRepository struct {
	db *sql.DB
}

func NewPostgresClientRepository(db *sql.DB) *PostgresClientRepository {
	return &PostgresClientRepository{db: db}
}

func (r *PostgresClientRepository) Create(ctx context.Context, c *domain.Client) error {
	query := `
	INSERT INTO clients (id, full_name, email, birth_date, country, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		c.ID, c.FullName, c.Email, c.BirthDate, c.Country, c.CreatedAt,
	)
	return err
}

func (r *PostgresClientRepository) GetByID(ctx context.Context, id string) (*domain.Client, error) {
	query := `
	SELECT id, full_name, email, birth_date, country, created_at
	FROM clients WHERE id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)

	var c domain.Client
	err := row.Scan(
		&c.ID,
		&c.FullName,
		&c.Email,
		&c.BirthDate,
		&c.Country,
		&c.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &c, nil
}
