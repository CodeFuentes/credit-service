package repository

import (
	"context"
	"database/sql"

	"github.com/codefuentes/credit-service/internal/domain"
)

type PostgresBankRepository struct {
	db *sql.DB
}

func NewPostgresBankRepository(db *sql.DB) *PostgresBankRepository {
	return &PostgresBankRepository{db: db}
}

func (r *PostgresBankRepository) Create(ctx context.Context, b *domain.Bank) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO banks (id, name, type) VALUES ($1, $2, $3)`,
		b.ID, b.Name, b.Type,
	)
	return err
}

func (r *PostgresBankRepository) GetByID(ctx context.Context, id string) (*domain.Bank, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, name, type FROM banks WHERE id = $1`, id)

	var b domain.Bank
	if err := row.Scan(&b.ID, &b.Name, &b.Type); err != nil {
		return nil, err
	}

	return &b, nil
}
