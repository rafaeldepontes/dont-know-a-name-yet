package money

import "testing"

func TestNewAmountRejectsNonPositiveValues(t *testing.T) {
	for _, value := range []int64{0, -1} {
		if _, err := NewAmount(value); err == nil {
			t.Fatalf("expected amount %d to be rejected", value)
		}
	}
}

func TestNewAmountAcceptsPositiveValues(t *testing.T) {
	amount, err := NewAmount(100)
	if err != nil {
		t.Fatalf("expected amount to be accepted: %v", err)
	}
	if amount != Amount(100) {
		t.Fatalf("expected amount 100, got %d", amount)
	}
}
