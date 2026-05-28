package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
)

type mockTransactionService struct {
	createFn func(*models.CreateTransactionRequest) (*models.Transaction, error)
}

func (m *mockTransactionService) CreateTransaction(req *models.CreateTransactionRequest) (*models.Transaction, error) {
	return m.createFn(req)
}

func TestCreateTransaction_Success(t *testing.T) {
	eventDate := time.Date(2026, 5, 25, 10, 30, 0, 0, time.UTC)
	handler := NewTransactionHandler(&mockTransactionService{
		createFn: func(req *models.CreateTransactionRequest) (*models.Transaction, error) {
			return &models.Transaction{
				TransactionID:   1,
				AccountID:       req.AccountID,
				OperationTypeID: req.OperationTypeID,
				Amount:          req.Amount,
				EventDate:       eventDate,
			}, nil
		},
	})

	body := bytes.NewBufferString(`{"account_id":1,"operation_type_id":1,"amount":150.75}`)
	req := httptest.NewRequest(http.MethodPost, "/transactions", body)
	rec := httptest.NewRecorder()

	handler.CreateTransaction(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}

	var resp models.Transaction
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.TransactionID != 1 || resp.Amount != 150.75 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestCreateTransaction_InvalidBody(t *testing.T) {
	handler := NewTransactionHandler(&mockTransactionService{
		createFn: func(*models.CreateTransactionRequest) (*models.Transaction, error) {
			t.Fatal("service should not be called")
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	handler.CreateTransaction(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var resp models.ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error != "invalid request body" {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
}

func TestCreateTransaction_ServiceError(t *testing.T) {
	handler := NewTransactionHandler(&mockTransactionService{
		createFn: func(*models.CreateTransactionRequest) (*models.Transaction, error) {
			return nil, errors.New("amount cannot be zero")
		},
	})

	body := bytes.NewBufferString(`{"account_id":1,"operation_type_id":1,"amount":0}`)
	req := httptest.NewRequest(http.MethodPost, "/transactions", body)
	rec := httptest.NewRecorder()

	handler.CreateTransaction(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestCreateTransaction_MethodNotAllowed(t *testing.T) {
	handler := NewTransactionHandler(&mockTransactionService{})
	req := httptest.NewRequest(http.MethodGet, "/transactions", nil)
	rec := httptest.NewRecorder()

	handler.CreateTransaction(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
