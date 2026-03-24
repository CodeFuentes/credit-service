package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/codefuentes/credit-service/internal/domain"
	"github.com/codefuentes/credit-service/internal/events"
	"github.com/codefuentes/credit-service/internal/observability"
)

type fakeClientRepo struct {
	fail bool
}

func (r fakeClientRepo) Create(context.Context, *domain.Client) error { return nil }

func (r fakeClientRepo) GetByID(context.Context, string) (*domain.Client, error) {
	if r.fail {
		return nil, errors.New("client not found")
	}
	return &domain.Client{ID: "client-1", CreatedAt: time.Now()}, nil
}

type fakeBankRepo struct {
	fail bool
}

func (r fakeBankRepo) Create(context.Context, *domain.Bank) error { return nil }

func (r fakeBankRepo) GetByID(context.Context, string) (*domain.Bank, error) {
	if r.fail {
		return nil, errors.New("bank not found")
	}
	return &domain.Bank{ID: "bank-1"}, nil
}

type fakeCreditRepo struct {
	last *domain.Credit
}

func (r *fakeCreditRepo) Create(_ context.Context, c *domain.Credit) error {
	r.last = c
	return nil
}

func (r *fakeCreditRepo) GetByID(context.Context, string) (*domain.Credit, error) {
	return r.last, nil
}

type fakePublisher struct{}

func (p fakePublisher) Publish(context.Context, string, any) error { return nil }

var _ events.Publisher = fakePublisher{}

func TestCreateCreditApproved(t *testing.T) {
	creditRepo := &fakeCreditRepo{}
	svc := NewCreditService(fakeClientRepo{}, fakeBankRepo{}, creditRepo, fakePublisher{}, observability.NewMetrics())

	res, err := svc.CreateCredit(context.Background(), CreateCreditInput{
		ClientID:   "client-1",
		BankID:     "bank-1",
		MinPayment: 100,
		MaxPayment: 200,
		TermMonths: 24,
		CreditType: domain.CreditTypeAuto,
	})

	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, domain.CreditStatusApproved, res.Status)
}

func TestCreateCreditRejectedWhenScoreIsLow(t *testing.T) {
	creditRepo := &fakeCreditRepo{}
	svc := NewCreditService(fakeClientRepo{}, fakeBankRepo{}, creditRepo, fakePublisher{}, observability.NewMetrics())

	res, err := svc.CreateCredit(context.Background(), CreateCreditInput{
		ClientID:   "client-1",
		BankID:     "bank-1",
		MinPayment: 100,
		MaxPayment: 1000,
		TermMonths: 60,
		CreditType: domain.CreditTypeMortgage,
	})

	require.NoError(t, err)
	require.Equal(t, domain.CreditStatusRejected, res.Status)
}

func TestCreateCreditFailsWhenClientMissing(t *testing.T) {
	creditRepo := &fakeCreditRepo{}
	svc := NewCreditService(fakeClientRepo{fail: true}, fakeBankRepo{}, creditRepo, fakePublisher{}, observability.NewMetrics())

	_, err := svc.CreateCredit(context.Background(), CreateCreditInput{
		ClientID:   "client-x",
		BankID:     "bank-1",
		MinPayment: 100,
		MaxPayment: 200,
		TermMonths: 24,
		CreditType: domain.CreditTypeAuto,
	})

	require.Error(t, err)
}

func TestCreateCreditFailsWhenTermInvalid(t *testing.T) {
	creditRepo := &fakeCreditRepo{}
	svc := NewCreditService(fakeClientRepo{}, fakeBankRepo{}, creditRepo, fakePublisher{}, observability.NewMetrics())

	_, err := svc.CreateCredit(context.Background(), CreateCreditInput{
		ClientID:   "client-1",
		BankID:     "bank-1",
		MinPayment: 100,
		MaxPayment: 200,
		TermMonths: 0,
		CreditType: domain.CreditTypeAuto,
	})

	require.Error(t, err)
}
