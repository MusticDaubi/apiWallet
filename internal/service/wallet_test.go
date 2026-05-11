package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"apiWallet/internal/model"
	"apiWallet/internal/repository"
)

// Ручной мок репозитория
type mockRepo struct {
	updateBalanceFn func(ctx context.Context, id uuid.UUID, op model.OperationType, amt int64) (int64, error)
}

func (m *mockRepo) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) { return 0, nil }
func (m *mockRepo) UpdateBalance(ctx context.Context, id uuid.UUID, op model.OperationType, amt int64) (int64, error) {
	return m.updateBalanceFn(ctx, id, op, amt)
}

func TestProcessOperation(t *testing.T) {
	ctx := context.Background()
	walletID := uuid.New()

	t.Run("valid deposit", func(t *testing.T) {
		repo := &mockRepo{
			updateBalanceFn: func(ctx context.Context, id uuid.UUID, op model.OperationType, amt int64) (int64, error) {
				assert.Equal(t, walletID, id)
				assert.Equal(t, model.Deposit, op)
				assert.Equal(t, int64(1000), amt)
				return 1500, nil
			},
		}
		svc := NewWalletService(repo, nil)
		req := model.WalletRequest{WalletID: walletID, OperationType: model.Deposit, Amount: 1000}
		balance, err := svc.ProcessOperation(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, int64(1500), balance)
	})

	t.Run("invalid amount <= 0", func(t *testing.T) {
		svc := NewWalletService(&mockRepo{}, nil)
		req := model.WalletRequest{WalletID: walletID, OperationType: model.Deposit, Amount: 0}
		_, err := svc.ProcessOperation(ctx, req)
		assert.ErrorIs(t, err, ErrInvalidAmount)
	})

	t.Run("insufficient funds", func(t *testing.T) {
		repo := &mockRepo{
			updateBalanceFn: func(ctx context.Context, id uuid.UUID, op model.OperationType, amt int64) (int64, error) {
				return 0, repository.ErrInsufficientFunds
			},
		}
		svc := NewWalletService(repo, nil)
		req := model.WalletRequest{WalletID: walletID, OperationType: model.Withdraw, Amount: 500}
		_, err := svc.ProcessOperation(ctx, req)
		assert.ErrorIs(t, err, repository.ErrInsufficientFunds)
	})
}
