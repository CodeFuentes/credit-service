package domain

import "time"

type Credit struct {
	ID         string       `json:"id"`
	ClientID   string       `json:"client_id"`
	BankID     string       `json:"bank_id"`
	MinPayment float64      `json:"min_payment"`
	MaxPayment float64      `json:"max_payment"`
	TermMonths int          `json:"term_months"`
	CreditType CreditType   `json:"credit_type"`
	Status     CreditStatus `json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
}

type CreditType string

const (
	CreditTypeAuto       CreditType = "AUTO"
	CreditTypeMortgage   CreditType = "MORTGAGE"
	CreditTypeCommercial CreditType = "COMMERCIAL"
)

type CreditStatus string

const (
	CreditStatusPending  CreditStatus = "PENDING"
	CreditStatusApproved CreditStatus = "APPROVED"
	CreditStatusRejected CreditStatus = "REJECTED"
)
