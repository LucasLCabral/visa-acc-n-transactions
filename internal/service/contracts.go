package service

import "github.com/LucasLCabral/visa-acc-n-transactions/internal/models"

type AccountService interface {
	CreateAccount(req *models.CreateAccountRequest) (*models.Account, error)
	GetByAccountID(accountID int) (*models.Account, error)
}

type TransactionService interface {
	CreateTransaction(req *models.CreateTransactionRequest) (*models.Transaction, error)
}
