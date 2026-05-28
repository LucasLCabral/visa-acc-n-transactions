package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
	"github.com/lib/pq"
)

var (
	ErrAccountNotFound     = errors.New("account not found")
	ErrDuplicateDocument   = errors.New("document_number already exists")
)

type AccountRepository interface {
	Create(req *models.CreateAccountRequest) (*models.Account, error)
	GetByAccountID(accountID int) (*models.Account, error)
}

type PostgresAccountRepository struct {
	db *sql.DB
}

func NewPostgresAccountRepository(db *sql.DB) AccountRepository {
	return &PostgresAccountRepository{db: db}
}

func (r *PostgresAccountRepository) Create(req *models.CreateAccountRequest) (*models.Account, error) {
	var accountID int

	err := r.db.QueryRow(
		"INSERT INTO accounts (document_number) VALUES ($1) RETURNING account_id",
		req.DocumentNumber,
	).Scan(&accountID)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateDocument
		}
		return nil, fmt.Errorf("create account: %w", err)
	}

	return &models.Account{
		AccountID:      accountID,
		DocumentNumber: req.DocumentNumber,
	}, nil
}

func (r *PostgresAccountRepository) GetByAccountID(accountID int) (*models.Account, error) {
	var docNumber string

	err := r.db.QueryRow(
		"SELECT account_id, document_number FROM accounts WHERE account_id = $1",
		accountID,
	).Scan(&accountID, &docNumber)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, fmt.Errorf("get account: %w", err)
	}

	return &models.Account{
		AccountID:      accountID,
		DocumentNumber: docNumber,
	}, nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
