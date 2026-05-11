package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"apiWallet/internal/model"
	"apiWallet/internal/repository"
)

var (
	ErrInvalidAmount   = errors.New("amount must be positive")
	ErrInvalidOpType   = errors.New("invalid operation type: must be DEPOSIT or WITHDRAW")
	ErrInvalidWalletID = errors.New("invalid wallet id")
)

type WalletService struct {
	repo   repository.WalletRepository
	logger *slog.Logger
}

func NewWalletService(repo repository.WalletRepository, logger *slog.Logger) *WalletService {
	return &WalletService{repo: repo, logger: logger}
}

func (w *WalletService) GetBalance(ctx context.Context, walletId uuid.UUID) (int64, error) {
	if walletId == uuid.Nil {
		return 0, ErrInvalidWalletID
	}

	balance, err := w.repo.GetBalance(ctx, walletId)
	if err != nil {
		return 0, fmt.Errorf("get balance: %w", err)
	}

	return balance, nil
}

func (w *WalletService) ProcessOperation(ctx context.Context, req model.WalletRequest) (int64, error) {
	if req.Amount <= 0 {
		return 0, ErrInvalidAmount
	}

	if req.OperationType != model.Deposit && req.OperationType != model.Withdraw {
		return 0, ErrInvalidOpType
	}

	if req.WalletID == uuid.Nil {
		return 0, ErrInvalidWalletID
	}

	newBalance, err := w.repo.UpdateBalance(ctx, req.WalletID, req.OperationType, req.Amount)
	if err != nil {
		return 0, fmt.Errorf("process operation: %w", err)
	}

	return newBalance, nil
}
