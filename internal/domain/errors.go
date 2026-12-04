package domain

import "errors"

var (
	ErrNotFound          = errors.New("user not found")
	ErrSenderNotFound    = errors.New("sender not found")
	ErrRecipientNotFound = errors.New("recipient not found")
	ErrBalanceOverflow   = errors.New("balance overflow")
	ErrInsufficientFunds = errors.New("insufficient funds")

	ErrInvalidUserID        = errors.New("user id must be positive")
	ErrInvalidSenderID      = errors.New("sender id must be positive")
	ErrInvalidRecipientID   = errors.New("recipient id must be positive")
	ErrInvalidAmount        = errors.New("amount must be positive")
	ErrInvalidOperationSort = errors.New("operation sort must be date or amount")
	ErrInvalidPagination    = errors.New("limit and offset must be non-negative")
	ErrSelfTransfer         = errors.New("user ids must be different")

	ErrUnsupportedCurrency = errors.New("unsupported currency")
)
