package service

import (
	"errors"
	"testing"
	"time"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/repository"
)

type mockTransactionRepo struct {
	createFn func(*models.CreateTransactionRequest, time.Time) (*models.Transaction, error)
}

func (m *mockTransactionRepo) Create(req *models.CreateTransactionRequest, eventDate time.Time) (*models.Transaction, error) {
	return m.createFn(req, eventDate)
}

func TestCreateTransaction_AccountNotFound(t *testing.T) {
	svc := NewTransactionService(
		&mockTransactionRepo{
			createFn: func(*models.CreateTransactionRequest, time.Time) (*models.Transaction, error) {
				t.Fatal("transaction repository should not be called")
				return nil, nil
			},
		},
		&mockAccountRepo{
			getFn: func(int) (*models.Account, error) {
				return nil, repository.ErrAccountNotFound
			},
		},
	)

	_, err := svc.CreateTransaction(&models.CreateTransactionRequest{
		AccountID:       99,
		OperationTypeID: models.OperationTypePurchase,
		Amount:          10,
	})
	if err == nil || err.Error() != "account with ID 99 does not exist" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateTransaction_AccountRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	svc := NewTransactionService(
		&mockTransactionRepo{},
		&mockAccountRepo{
			getFn: func(int) (*models.Account, error) {
				return nil, repoErr
			},
		},
	)

	_, err := svc.CreateTransaction(&models.CreateTransactionRequest{
		AccountID:       1,
		OperationTypeID: models.OperationTypePurchase,
		Amount:          10,
	})
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestCreateTransaction_Success(t *testing.T) {
	before := time.Now()
	want := &models.Transaction{
		TransactionID:   1,
		AccountID:       1,
		OperationTypeID: models.OperationTypePurchase,
		Amount:          150.75,
		EventDate:       time.Now(),
	}

	svc := NewTransactionService(
		&mockTransactionRepo{
			createFn: func(req *models.CreateTransactionRequest, eventDate time.Time) (*models.Transaction, error) {
				if req.AccountID != 1 || req.Amount != 150.75 {
					t.Fatalf("unexpected request: %+v", req)
				}
				if eventDate.Before(before) {
					t.Fatalf("eventDate should be set by service")
				}
				return want, nil
			},
		},
		&mockAccountRepo{
			getFn: func(int) (*models.Account, error) {
				return &models.Account{AccountID: 1}, nil
			},
		},
	)

	got, err := svc.CreateTransaction(&models.CreateTransactionRequest{
		AccountID:       1,
		OperationTypeID: models.OperationTypePurchase,
		Amount:          150.75,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
