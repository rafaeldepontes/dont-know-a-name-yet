package ledger

import (
	"testing"

	"github.com/rafaeldepontes/back/internal/domain/money"
)

func TestNewTransactionRequiresBalancedPostings(t *testing.T) {
	transaction, err := NewTransaction("ledger-1", "transfer-1", []Posting{
		{WalletID: "wallet-1", Amount: money.Amount(-100)},
		{WalletID: "wallet-2", Amount: money.Amount(100)},
	})
	if err != nil {
		t.Fatalf("expected balanced transaction: %v", err)
	}
	if len(transaction.Postings) != minimumPostings {
		t.Fatalf("expected %d postings, got %d", minimumPostings, len(transaction.Postings))
	}
}

func TestNewTransactionRejectsUnbalancedPostings(t *testing.T) {
	_, err := NewTransaction("ledger-1", "transfer-1", []Posting{
		{WalletID: "wallet-1", Amount: money.Amount(-100)},
		{WalletID: "wallet-2", Amount: money.Amount(50)},
	})
	if err == nil {
		t.Fatal("expected unbalanced transaction to be rejected")
	}
}
