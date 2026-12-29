package transfer

import (
	"testing"
	"time"

	"github.com/rafaeldepontes/back/internal/domain/money"
)

func TestNewCreatesRequestedTransfer(t *testing.T) {
	amount, err := money.NewAmount(100)
	if err != nil {
		t.Fatal(err)
	}

	transfer, err := New("transfer-1", "wallet-1", "wallet-2", amount, money.CurrencyBRLSim, "request-1", time.Now())
	if err != nil {
		t.Fatalf("expected transfer to be created: %v", err)
	}
	if transfer.Status != StatusRequested {
		t.Fatalf("expected requested status, got %q", transfer.Status)
	}
}

func TestTransferStateMachine(t *testing.T) {
	transfer := Transfer{Status: StatusRequested}
	if !transfer.CanTransitionTo(StatusUnderReview) {
		t.Fatal("expected requested transfer to enter review")
	}
	if transfer.CanTransitionTo(StatusSettled) {
		t.Fatal("expected requested transfer not to settle directly")
	}
}
