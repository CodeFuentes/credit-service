package service

import (
	"context"
	"testing"

	"github.com/codefuentes/credit-service/internal/domain"
	"github.com/codefuentes/credit-service/internal/observability"
)

func BenchmarkCreateCredit(b *testing.B) {
	svc := NewCreditService(
		fakeClientRepo{},
		fakeBankRepo{},
		&fakeCreditRepo{},
		fakePublisher{},
		observability.NewMetrics(),
	)

	input := CreateCreditInput{
		ClientID:   "client-1",
		BankID:     "bank-1",
		MinPayment: 100,
		MaxPayment: 220,
		TermMonths: 24,
		CreditType: domain.CreditTypeAuto,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.CreateCredit(context.Background(), input)
	}
}
