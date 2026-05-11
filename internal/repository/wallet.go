package repository

import (
	"context"
	"errors"
	"fmt"

	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"apiWallet/internal/model"
)

type WalletRepository interface {
	GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error)
	UpdateBalance(ctx context.Context, walletID uuid.UUID, opType model.OperationType, amount int64) (int64, error)
}

type walletRepo struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

func NewWalletRepo(db *pgxpool.Pool, logger *slog.Logger) WalletRepository {
	return &walletRepo{
		db:     db,
		logger: logger,
	}
}

func (r *walletRepo) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	const query = `SELECT balance FROM wallets WHERE id = $1`
	var balance int64

	err := r.db.QueryRow(ctx, query, walletID).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotFound
		}
		r.logger.Error("failed to get balance", "walletID", walletID, "err", err)
		return 0, fmt.Errorf("%w: get balance: %w", ErrDB, err)
	}

	return balance, nil
}

func (r *walletRepo) UpdateBalance(ctx context.Context, walletID uuid.UUID, opType model.OperationType, amount int64) (int64, error) {
	delta := amount
	if opType == model.Withdraw {
		delta = -amount
	}

	for attempt := 0; attempt < 3; attempt++ {
		tx, err := r.db.Begin(ctx)
		if err != nil {
			return 0, fmt.Errorf("%w: begin tx: %w", ErrDB, err)
		}
		defer func() { _ = tx.Rollback(ctx) }()

		var currentBalance int64
		err = tx.QueryRow(ctx, `SELECT balance FROM wallets WHERE id = $1 FOR UPDATE`, walletID).Scan(&currentBalance)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				_, errInsert := tx.Exec(ctx, `INSERT INTO wallets (id, balance) VALUES ($1, 0) ON CONFLICT (id) DO NOTHING`, walletID)
				if errInsert != nil {
					_ = tx.Rollback(ctx)

					var pgErr *pgconn.PgError
					if errors.As(errInsert, &pgErr) && pgErr.Code == "23505" {
						continue
					}
					return 0, fmt.Errorf("%w: create wallet: %w", ErrDB, errInsert)
				}
				currentBalance = 0
			} else {
				_ = tx.Rollback(ctx)
				return 0, fmt.Errorf("%w: select for update: %w", ErrDB, err)
			}
		}

		newBalance := currentBalance + delta
		if newBalance < 0 {
			_ = tx.Rollback(ctx)
			return 0, ErrInsufficientFunds
		}

		_, err = tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, walletID)
		if err != nil {
			_ = tx.Rollback(ctx)
			return 0, fmt.Errorf("%w: update wallet: %w", ErrDB, err)
		}

		if err = tx.Commit(ctx); err != nil {
			_ = tx.Rollback(ctx)

			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "40001" {
				continue
			}
			return 0, fmt.Errorf("%w: commit: %w", ErrDB, err)

		}

		return newBalance, nil
	}
	return 0, errors.New("max retries exceeded")
}
