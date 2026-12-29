package transfer

import (
	"time"

	"github.com/rafaeldepontes/back/internal/domain/money"
	"github.com/rafaeldepontes/back/internal/utils"
)

type Status string

const (
	StatusRequested   Status = "requested"
	StatusUnderReview Status = "under_review"
	StatusApproved    Status = "approved"
	StatusRejected    Status = "rejected"
	StatusSettled     Status = "settled"
	StatusFailed      Status = "failed"
	StatusReconciled  Status = "reconciled"
)

type Transfer struct {
	ID             string
	SourceWalletID string
	TargetWalletID string
	Amount         money.Amount
	Currency       money.Currency
	IdempotencyKey string
	Status         Status
	RequestedAt    time.Time
}

func New(id, sourceWalletID, targetWalletID string, amount money.Amount, currency money.Currency, idempotencyKey string, requestedAt time.Time) (Transfer, error) {
	transfer := Transfer{
		ID:             id,
		SourceWalletID: sourceWalletID,
		TargetWalletID: targetWalletID,
		Amount:         amount,
		Currency:       currency,
		IdempotencyKey: idempotencyKey,
		Status:         StatusRequested,
		RequestedAt:    requestedAt,
	}
	if err := transfer.validate(); err != nil {
		return Transfer{}, err
	}
	return transfer, nil
}

func (transfer Transfer) validate() error {
	if transfer.ID == "" {
		return utils.ErrTransferIDRequired
	}
	if transfer.SourceWalletID == "" || transfer.TargetWalletID == "" {
		return utils.ErrTransferWalletsRequired
	}
	if transfer.SourceWalletID == transfer.TargetWalletID {
		return utils.ErrTransferWalletsMustDiffer
	}
	if !transfer.Amount.IsPositive() {
		return utils.ErrTransferAmountMustBePositive
	}
	if transfer.Currency == "" {
		return utils.ErrTransferCurrencyRequired
	}
	if transfer.IdempotencyKey == "" {
		return utils.ErrTransferIdempotencyKeyRequired
	}
	return nil
}

func (transfer Transfer) CanTransitionTo(next Status) bool {
	return transfer.validateTransition(next) == nil
}

func (transfer Transfer) validateTransition(next Status) error {
	switch transfer.Status {
	case StatusRequested:
		if next == StatusUnderReview || next == StatusRejected {
			return nil
		}
	case StatusUnderReview:
		if next == StatusApproved || next == StatusRejected {
			return nil
		}
	case StatusApproved:
		if next == StatusSettled || next == StatusFailed {
			return nil
		}
	case StatusSettled:
		if next == StatusReconciled {
			return nil
		}
	}
	return utils.ErrInvalidTransferStatusTransition
}
