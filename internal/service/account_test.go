package service

import (
	"errors"
	"testing"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/repository"
)

type mockAccountRepo struct {
	createFn func(*models.CreateAccountRequest) (*models.Account, error)
	getFn    func(int) (*models.Account, error)
}

func (m *mockAccountRepo) Create(req *models.CreateAccountRequest) (*models.Account, error) {
	return m.createFn(req)
}

func (m *mockAccountRepo) GetByAccountID(accountID int) (*models.Account, error) {
	return m.getFn(accountID)
}

func TestCreateAccount_EmptyDocumentNumber(t *testing.T) {
	svc := NewAccountService(&mockAccountRepo{
		createFn: func(*models.CreateAccountRequest) (*models.Account, error) {
			t.Fatal("repository should not be called")
			return nil, nil
		},
	})

	_, err := svc.CreateAccount(&models.CreateAccountRequest{})
	if err == nil || err.Error() != "document_number is required" {
		t.Fatalf("expected document_number is required, got %v", err)
	}
}

func TestCreateAccount_Success(t *testing.T) {
	want := &models.Account{AccountID: 1, DocumentNumber: "12345678901"}
	svc := NewAccountService(&mockAccountRepo{
		createFn: func(req *models.CreateAccountRequest) (*models.Account, error) {
			if req.DocumentNumber != "12345678901" {
				t.Fatalf("unexpected document_number: %s", req.DocumentNumber)
			}
			return want, nil
		},
	})

	got, err := svc.CreateAccount(&models.CreateAccountRequest{DocumentNumber: "12345678901"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCreateAccount_RepositoryError(t *testing.T) {
	repoErr := repository.ErrDuplicateDocument
	svc := NewAccountService(&mockAccountRepo{
		createFn: func(*models.CreateAccountRequest) (*models.Account, error) {
			return nil, repoErr
		},
	})

	_, err := svc.CreateAccount(&models.CreateAccountRequest{DocumentNumber: "12345678901"})
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected duplicate document error, got %v", err)
	}
}

func TestGetByAccountID_ZeroID(t *testing.T) {
	svc := NewAccountService(&mockAccountRepo{
		getFn: func(int) (*models.Account, error) {
			t.Fatal("repository should not be called")
			return nil, nil
		},
	})

	_, err := svc.GetByAccountID(0)
	if err == nil || err.Error() != "account_id is required" {
		t.Fatalf("expected account_id is required, got %v", err)
	}
}

func TestGetByAccountID_Success(t *testing.T) {
	want := &models.Account{AccountID: 1, DocumentNumber: "12345678901"}
	svc := NewAccountService(&mockAccountRepo{
		getFn: func(accountID int) (*models.Account, error) {
			if accountID != 1 {
				t.Fatalf("unexpected account_id: %d", accountID)
			}
			return want, nil
		},
	})

	got, err := svc.GetByAccountID(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestGetByAccountID_NotFound(t *testing.T) {
	svc := NewAccountService(&mockAccountRepo{
		getFn: func(int) (*models.Account, error) {
			return nil, repository.ErrAccountNotFound
		},
	})

	_, err := svc.GetByAccountID(99)
	if !errors.Is(err, repository.ErrAccountNotFound) {
		t.Fatalf("expected account not found, got %v", err)
	}
}
