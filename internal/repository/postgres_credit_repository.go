package repository

import (
	"context"
	"database/sql"

	"github.com/codefuentes/credit-service/internal/domain"
)

type PostgresCreditRepository struct {
	db *sql.DB
}

func NewPostgresCreditRepository(db *sql.DB) *PostgresCreditRepository {
	return &PostgresCreditRepository{db: db}
}

func (r *PostgresCreditRepository) Create(ctx context.Context, c *domain.Credit) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO credits (id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, created_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, c.ID, c.ClientID, c.BankID, c.MinPayment, c.MaxPayment, c.TermMonths, c.CreditType, c.CreatedAt, c.Status)
	return err
}

func (r *PostgresCreditRepository) GetByID(ctx context.Context, id string) (*domain.Credit, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, created_at, status
		FROM credits
		WHERE id = $1
	`, id)

	var c domain.Credit
	if err := row.Scan(&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment, &c.TermMonths, &c.CreditType, &c.CreatedAt, &c.Status); err != nil {
		return nil, err
	}
	return &c, nil
}
