package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/repository"
)

type DefaultTransactionService struct {
	transactionRepo repository.TransactionRepository
	accountRepo     repository.AccountRepository
}

func NewTransactionService(transactionRepo repository.TransactionRepository, accountRepo repository.AccountRepository) TransactionService {
	return &DefaultTransactionService{
		transactionRepo: transactionRepo,
		accountRepo:     accountRepo,
	}
}

func (s *DefaultTransactionService) CreateTransaction(req *models.CreateTransactionRequest) (*models.Transaction, error) {
	_, err := s.accountRepo.GetByAccountID(req.AccountID)
	if errors.Is(err, repository.ErrAccountNotFound) {
		return nil, fmt.Errorf("account with ID %d does not exist", req.AccountID)
	}
	if err != nil {
		return nil, err
	}

	return s.transactionRepo.Create(req, time.Now())
}
