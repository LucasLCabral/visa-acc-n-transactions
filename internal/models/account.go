package models

type Account struct {
	AccountID      int    `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}

type CreateAccountRequest struct {
	DocumentNumber string `json:"document_number"`
}

type CreateAccountResponse struct {
	AccountID      int    `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
