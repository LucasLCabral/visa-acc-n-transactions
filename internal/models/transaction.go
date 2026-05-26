package models

import (
	"math"
	"time"
)

// OperationTypeID represents the ID of an operation type
type OperationTypeID int

const (
	OperationTypePurchase            OperationTypeID = 1
	OperationTypeInstallmentPurchase OperationTypeID = 2
	OperationTypeWithdrawal          OperationTypeID = 3
	OperationTypePayment             OperationTypeID = 4
)

var OperationTypeNames = map[OperationTypeID]string{
	1: "PURCHASE",
	2: "INSTALLMENT_PURCHASE",
	3: "WITHDRAWAL",
	4: "PAYMENT",
}

var OperationTypeIDs = map[string]OperationTypeID{
	"PURCHASE":             1,
	"INSTALLMENT_PURCHASE": 2,
	"WITHDRAWAL":           3,
	"PAYMENT":              4,
}

type Transaction struct {
	TransactionID   int             `json:"transaction_id"`
	AccountID       int             `json:"account_id"`
	OperationTypeID OperationTypeID `json:"operation_type_id"`
	Amount          float64         `json:"amount"`
	EventDate       time.Time       `json:"event_date"`
}

type CreateTransactionRequest struct {
	AccountID       int             `json:"account_id"`
	OperationTypeID OperationTypeID `json:"operation_type_id"`
	Amount          float64         `json:"amount"`
	EventDate       time.Time       `json:"event_date"`
}

func (r CreateTransactionRequest) AmountCents() int {
	return int(math.Round(r.Amount * 100))
}

func (Transaction) AmountFromCents(cents int) float64 {
	return float64(cents) / 100
}
