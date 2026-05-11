package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"apiWallet/internal/model"
	"apiWallet/internal/service"
)

type mockRepoForHandler struct{}

func (m *mockRepoForHandler) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	return 1000, nil
}
func (m *mockRepoForHandler) UpdateBalance(ctx context.Context, id uuid.UUID, op model.OperationType, amt int64) (int64, error) {
	return 1000, nil
}

func TestProcessOperation_Success(t *testing.T) {
	repo := &mockRepoForHandler{}
	svc := service.NewWalletService(repo, nil)
	h := NewWalletHandler(svc, nil)

	payload := model.WalletRequest{
		WalletID:      uuid.New(),
		OperationType: model.Deposit,
		Amount:        500,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.ProcessOperation(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp model.WalletResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Equal(t, int64(1000), resp.Balance)
}

func TestProcessOperation_InvalidJSON(t *testing.T) {
	svc := service.NewWalletService(&mockRepoForHandler{}, nil)
	h := NewWalletHandler(svc, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader([]byte(`{invalid`)))
	rr := httptest.NewRecorder()

	h.ProcessOperation(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}
