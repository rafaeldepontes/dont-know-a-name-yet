package utils

import "errors"

const MessageJSONEncodeFailed = "failed to encode JSON response"

var (
	ErrInvalidPortValue                = errors.New("invalid port value")
	ErrAmountMustBePositive            = errors.New("amount must be positive")
	ErrAccountIDRequired               = errors.New("account id is required")
	ErrAccountOwnerIDRequired          = errors.New("account owner id is required")
	ErrWalletIDRequired                = errors.New("wallet id is required")
	ErrWalletAccountIDRequired         = errors.New("wallet account id is required")
	ErrWalletCurrencyRequired          = errors.New("wallet currency is required")
	ErrTransferIDRequired              = errors.New("transfer id is required")
	ErrTransferWalletsRequired         = errors.New("source and target wallets are required")
	ErrTransferWalletsMustDiffer       = errors.New("source and target wallets must be different")
	ErrTransferAmountMustBePositive    = errors.New("transfer amount must be positive")
	ErrTransferCurrencyRequired        = errors.New("transfer currency is required")
	ErrTransferIdempotencyKeyRequired  = errors.New("idempotency key is required")
	ErrInvalidTransferStatusTransition = errors.New("invalid transfer status transition")
	ErrLedgerTransactionIDRequired     = errors.New("ledger transaction id is required")
	ErrLedgerTransferIDRequired        = errors.New("ledger transfer id is required")
	ErrLedgerMinimumPostings           = errors.New("ledger transaction requires at least two postings")
	ErrLedgerPostingWalletIDRequired   = errors.New("posting wallet id is required")
	ErrLedgerPostingsMustBalance       = errors.New("ledger transaction postings must balance to zero")
)
