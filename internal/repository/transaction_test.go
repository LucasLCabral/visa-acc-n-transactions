package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
	"github.com/lib/pq"
)

func TestPostgresTransactionRepository_Create_Validation(t *testing.T) {
	repo := &PostgresTransactionRepository{}
	eventDate := time.Now()

	tests := []struct {
		name    string
		req     *models.CreateTransactionRequest
		wantErr string
	}{
		{
			name:    "missing account_id",
			req:     &models.CreateTransactionRequest{OperationTypeID: 1, Amount: 10},
			wantErr: "account_id is required",
		},
		{
			name:    "missing operation_type_id",
			req:     &models.CreateTransactionRequest{AccountID: 1, Amount: 10},
			wantErr: "operation_type_id is required",
		},
		{
			name:    "zero amount",
			req:     &models.CreateTransactionRequest{AccountID: 1, OperationTypeID: 1, Amount: 0},
			wantErr: "amount cannot be zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := repo.Create(tt.req, eventDate)
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("expected error %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestIsUniqueViolation(t *testing.T) {
	if isUniqueViolation(errors.New("generic error")) {
		t.Fatal("expected false for generic error")
	}

	pqErr := &pq.Error{Code: "23505"}
	if !isUniqueViolation(pqErr) {
		t.Fatal("expected true for unique violation")
	}

	otherPqErr := &pq.Error{Code: "23503"}
	if isUniqueViolation(otherPqErr) {
		t.Fatal("expected false for foreign key violation")
	}
}
