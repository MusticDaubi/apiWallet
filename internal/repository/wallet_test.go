package repository

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"apiWallet/internal/model"
)

func setupTestPool(t *testing.T) (*pgxpool.Pool, func()) {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		dbURL = "postgres://wallet_user:super_secret_password@localhost:5432/wallet_db?sslmode=disable"
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	require.NoError(t, err, "failed to connect to test DB")
	require.NoError(t, pool.Ping(context.Background()))

	_, _ = pool.Exec(context.Background(), "DELETE FROM wallets")
	return pool, func() { pool.Close() }
}

func TestUpdateBalance_Concurrency(t *testing.T) {
	pool, teardown := setupTestPool(t)
	defer teardown()

	repo := NewWalletRepo(pool, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	ctx := context.Background()
	walletID := uuid.New()

	const (
		concurrentOps = 100
		depositAmount = 100
	)

	var wg sync.WaitGroup
	wg.Add(concurrentOps)

	for i := 0; i < concurrentOps; i++ {
		go func() {
			defer wg.Done()
			_, err := repo.UpdateBalance(ctx, walletID, model.Deposit, depositAmount)
			if err != nil {
				t.Errorf("concurrent deposit failed: %v", err)
			}
		}()
	}
	wg.Wait()

	balance, err := repo.GetBalance(ctx, walletID)
	require.NoError(t, err)
	expected := int64(concurrentOps * depositAmount)
	assert.Equal(t, expected, balance, "balance mismatch! Expected %d, got %d. Race condition likely present.", expected, balance)
}
