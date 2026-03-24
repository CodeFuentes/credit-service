package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/codefuentes/credit-service/internal/domain"
	"github.com/codefuentes/credit-service/internal/events"
	"github.com/codefuentes/credit-service/internal/observability"
	"github.com/codefuentes/credit-service/internal/repository"
)

type CreditService struct {
	clientRepo repository.ClientRepository
	bankRepo   repository.BankRepository
	creditRepo repository.CreditRepository
	publisher  events.Publisher
	metrics    *observability.Metrics
}

func NewCreditService(
	clientRepo repository.ClientRepository,
	bankRepo repository.BankRepository,
	creditRepo repository.CreditRepository,
	publisher events.Publisher,
	metrics *observability.Metrics,
) *CreditService {
	return &CreditService{
		clientRepo: clientRepo,
		bankRepo:   bankRepo,
		creditRepo: creditRepo,
		publisher:  publisher,
		metrics:    metrics,
	}
}

type validationResult struct {
	ok  bool
	err error
}

type CreateCreditInput struct {
	ClientID   string            `json:"client_id"`
	BankID     string            `json:"bank_id"`
	MinPayment float64           `json:"min_payment"`
	MaxPayment float64           `json:"max_payment"`
	TermMonths int               `json:"term_months"`
	CreditType domain.CreditType `json:"credit_type"`
}

func (s *CreditService) CreateCredit(ctx context.Context, input CreateCreditInput) (*domain.Credit, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	type validationJob func(context.Context) error
	jobs := make(chan validationJob, 3)
	resultCh := make(chan error, 3)
	var wg sync.WaitGroup

	worker := func() {
		defer wg.Done()
		for job := range jobs {
			resultCh <- job(ctx)
		}
	}

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker()
	}

	jobs <- func(ctx context.Context) error {
		_, err := s.clientRepo.GetByID(ctx, input.ClientID)
		return err
	}
	jobs <- func(ctx context.Context) error {
		_, err := s.bankRepo.GetByID(ctx, input.BankID)
		return err
	}
	jobs <- func(context.Context) error {
		if input.TermMonths <= 0 {
			return errors.New("term_months must be greater than zero")
		}
		if input.MinPayment <= 0 || input.MaxPayment <= 0 {
			return errors.New("payments must be greater than zero")
		}
		if input.MaxPayment < input.MinPayment {
			return errors.New("max_payment must be >= min_payment")
		}
		return nil
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	for err := range resultCh {
		if err != nil {
			return nil, err
		}
	}

	score := s.calculateScore(input)
	status := domain.CreditStatusRejected
	if score >= 50 {
		status = domain.CreditStatusApproved
	}

	c := &domain.Credit{
		ID:         uuid.NewString(),
		ClientID:   input.ClientID,
		BankID:     input.BankID,
		MinPayment: input.MinPayment,
		MaxPayment: input.MaxPayment,
		TermMonths: input.TermMonths,
		CreditType: input.CreditType,
		Status:     status,
		CreatedAt:  time.Now().UTC(),
	}
	if err := s.creditRepo.Create(ctx, c); err != nil {
		return nil, err
	}

	s.metrics.IncCreditCreated()
	_ = s.publisher.Publish(ctx, domain.EventCreditCreated, c)
	if c.Status == domain.CreditStatusApproved {
		s.metrics.IncCreditApproved()
		_ = s.publisher.Publish(ctx, domain.EventCreditApproved, c)
	}
	return c, nil
}

func (s *CreditService) GetCredit(ctx context.Context, id string) (*domain.Credit, error) {
	return s.creditRepo.GetByID(ctx, id)
}

func (s *CreditService) EvaluateCredit(ctx context.Context, input CreateCreditInput) (*domain.CreditEvaluationResult, error) {
	created, err := s.CreateCredit(ctx, input)
	if err != nil {
		return nil, err
	}
	return &domain.CreditEvaluationResult{
		Approved: created.Status == domain.CreditStatusApproved,
		Reason:   string(created.Status),
		Score:    s.calculateScore(input),
	}, nil
}

func (s *CreditService) calculateScore(input CreateCreditInput) int {
	score := 80
	if input.TermMonths > 48 {
		score -= 20
	}
	if input.MaxPayment > input.MinPayment*5 {
		score -= 20
	}
	if input.CreditType == domain.CreditTypeMortgage {
		score -= 10
	}
	if score < 0 {
		return 0
	}
	return score
}
