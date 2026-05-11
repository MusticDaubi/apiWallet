package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"apiWallet/internal/model"
	"apiWallet/internal/repository"
	"apiWallet/internal/service"
)

type WalletHandler struct {
	svc    *service.WalletService
	logger *slog.Logger
}

func NewWalletHandler(svc *service.WalletService, logger *slog.Logger) *WalletHandler {
	return &WalletHandler{svc: svc, logger: logger}
}

func (h *WalletHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/wallet", h.ProcessOperation)
	mux.HandleFunc("GET /api/v1/wallets/{id}", h.GetBalance)
}

func (h *WalletHandler) ProcessOperation(w http.ResponseWriter, r *http.Request) {
	var req model.WalletRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			h.sendError(w, http.StatusBadRequest, "empty request body")
			return
		}
		h.sendError(w, http.StatusBadRequest, "invalid JSON format")
		return
	}
	defer func() { _ = r.Body.Close() }()

	newBalance, err := h.svc.ProcessOperation(r.Context(), req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusOK, model.WalletResponse{
		WalletID: req.WalletID,
		Balance:  newBalance,
	})

}

func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	walletID, err := uuid.Parse(idStr)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid wallet UUID format")
		return
	}

	balance, err := h.svc.GetBalance(r.Context(), walletID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusOK, model.WalletResponse{
		WalletID: walletID,
		Balance:  balance,
	})
}

func (h *WalletHandler) sendError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		h.logger.Error("failed to encode error response", "error", err)
	}
}

func (h *WalletHandler) sendJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.logger.Error("failed to encode response", "error", err)
	}
}

func (h *WalletHandler) handleError(w http.ResponseWriter, err error) {
	h.logger.Warn("operation failed", "err", err)

	switch {
	case errors.Is(err, service.ErrInvalidAmount),
		errors.Is(err, service.ErrInvalidOpType),
		errors.Is(err, service.ErrInvalidWalletID):
		h.sendError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, repository.ErrNotFound):
		h.sendError(w, http.StatusNotFound, "wallet not found")

	case errors.Is(err, repository.ErrInsufficientFunds):
		h.sendError(w, http.StatusBadRequest, "insufficient funds")

	default:
		h.sendError(w, http.StatusServiceUnavailable, "service unavailable, please try again later.")
	}
}
