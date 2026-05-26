package models

import "testing"

func TestCreateTransactionRequest_AmountCents(t *testing.T) {
	tests := []struct {
		amount float64
		want   int
	}{
		{150.75, 15075},
		{0.01, 1},
		{10, 1000},
		{99.999, 10000},
	}

	for _, tt := range tests {
		req := CreateTransactionRequest{Amount: tt.amount}
		if got := req.AmountCents(); got != tt.want {
			t.Errorf("AmountCents(%v) = %d, want %d", tt.amount, got, tt.want)
		}
	}
}

func TestTransaction_AmountFromCents(t *testing.T) {
	var tx Transaction
	if got := tx.AmountFromCents(15075); got != 150.75 {
		t.Errorf("AmountFromCents(15075) = %v, want 150.75", got)
	}
}
