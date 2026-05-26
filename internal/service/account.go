package service

import (
	"errors"
	"fmt"

	"github.com/LucasLCabral/visa-acc-n-transactions/internal/models"
	"github.com/LucasLCabral/visa-acc-n-transactions/internal/repository"
)

type DefaultAccountService struct {
	repo repository.AccountRepository
}

func NewAccountService(repo repository.AccountRepository) AccountService {
	return &DefaultAccountService{repo: repo}
}

func (s *DefaultAccountService) CreateAccount(req *models.CreateAccountRequest) (*models.Account, error) {
	if req.DocumentNumber == "" {
		return nil, errors.New("document_number is required")
	}
	result, err := s.repo.Create(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	return result, nil
}

func (s *DefaultAccountService) GetByAccountID(accountID int) (*models.Account, error) {
	if accountID == 0 {
		return nil, errors.New("account_id is required")
	}
	result, err := s.repo.GetByAccountID(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	return result, nil
}
