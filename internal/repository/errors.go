package repository

import "errors"

var (
	ErrNotFound          = errors.New("wallet not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrDB                = errors.New("database error")
)
