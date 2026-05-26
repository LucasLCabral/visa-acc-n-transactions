package repository

import (
	"database/sql"
	"errors"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
)

type TransactionRepository interface {
	Create(req *models.CreateTransactionRequest) (*models.Transaction, error)
}

type PostgresTransactionRepository struct {
	db *sql.DB
}

func NewPostgresTransactionRepository(db *sql.DB) TransactionRepository {
	return &PostgresTransactionRepository{db: db}
}

func (r *PostgresTransactionRepository) Create(req *models.CreateTransactionRequest) (*models.Transaction, error) {
	if req.AccountID == 0 {
		return nil, errors.New("account_id is required")
	}
	if req.OperationTypeID == 0 {
		return nil, errors.New("operation_type_id is required")
	}
	amountCents := req.AmountCents()
	if amountCents == 0 {
		return nil, errors.New("amount cannot be zero")
	}
	if req.EventDate.IsZero() {
		return nil, errors.New("event_date is required")
	}

	var transactionID int

	err := r.db.QueryRow(
		"INSERT INTO transactions (account_id, operation_type_id, amount_cents, event_date) VALUES ($1, $2, $3, $4) RETURNING transaction_id",
		req.AccountID, req.OperationTypeID, amountCents, req.EventDate,
	).Scan(&transactionID)

	if err != nil {
		return nil, err
	}

	var tx models.Transaction

	return &models.Transaction{
		TransactionID:   transactionID,
		AccountID:       req.AccountID,
		OperationTypeID: req.OperationTypeID,
		Amount:          tx.AmountFromCents(amountCents),
		EventDate:       req.EventDate,
	}, nil
}
