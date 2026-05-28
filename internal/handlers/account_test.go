package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/repository"
)

type mockAccountService struct {
	createFn func(*models.CreateAccountRequest) (*models.Account, error)
	getFn    func(int) (*models.Account, error)
}

func (m *mockAccountService) CreateAccount(req *models.CreateAccountRequest) (*models.Account, error) {
	return m.createFn(req)
}

func (m *mockAccountService) GetByAccountID(accountID int) (*models.Account, error) {
	return m.getFn(accountID)
}

func TestCreateAccount_Success(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{
		createFn: func(req *models.CreateAccountRequest) (*models.Account, error) {
			return &models.Account{AccountID: 1, DocumentNumber: req.DocumentNumber}, nil
		},
	})

	body := bytes.NewBufferString(`{"document_number":"12345678901"}`)
	req := httptest.NewRequest(http.MethodPost, "/accounts", body)
	rec := httptest.NewRecorder()

	handler.CreateAccount(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}

	var resp models.Account
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.AccountID != 1 || resp.DocumentNumber != "12345678901" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestCreateAccount_InvalidBody(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{
		createFn: func(*models.CreateAccountRequest) (*models.Account, error) {
			t.Fatal("service should not be called")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	handler.CreateAccount(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestCreateAccount_ServiceError(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{
		createFn: func(*models.CreateAccountRequest) (*models.Account, error) {
			return nil, repository.ErrDuplicateDocument
		},
	})

	body := bytes.NewBufferString(`{"document_number":"12345678901"}`)
	req := httptest.NewRequest(http.MethodPost, "/accounts", body)
	rec := httptest.NewRecorder()

	handler.CreateAccount(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var resp models.ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error != repository.ErrDuplicateDocument.Error() {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
}

func TestCreateAccount_MethodNotAllowed(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{})
	req := httptest.NewRequest(http.MethodGet, "/accounts", nil)
	rec := httptest.NewRecorder()

	handler.CreateAccount(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestGetByAccountID_Success(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{
		getFn: func(accountID int) (*models.Account, error) {
			return &models.Account{AccountID: accountID, DocumentNumber: "12345678901"}, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	req.SetPathValue("account_id", "1")
	rec := httptest.NewRecorder()

	handler.GetByAccountID(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestGetByAccountID_InvalidID(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{
		getFn: func(int) (*models.Account, error) {
			t.Fatal("service should not be called")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/accounts/abc", nil)
	req.SetPathValue("account_id", "abc")
	rec := httptest.NewRecorder()

	handler.GetByAccountID(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetByAccountID_NotFound(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{
		getFn: func(int) (*models.Account, error) {
			return nil, repository.ErrAccountNotFound
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/accounts/99", nil)
	req.SetPathValue("account_id", "99")
	rec := httptest.NewRecorder()

	handler.GetByAccountID(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestGetByAccountID_MissingPathValue(t *testing.T) {
	handler := NewAccountHandler(&mockAccountService{
		getFn: func(int) (*models.Account, error) {
			t.Fatal("service should not be called")
			return nil, errors.New("unexpected call")
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/accounts/", nil)
	rec := httptest.NewRecorder()

	handler.GetByAccountID(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
