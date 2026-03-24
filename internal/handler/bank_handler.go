package handler

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/codefuentes/credit-service/internal/domain"
	"github.com/codefuentes/credit-service/internal/service"
)

type BankHandler struct {
	service *service.BankService
	logger  *slog.Logger
}

func NewBankHandler(s *service.BankService, logger *slog.Logger) *BankHandler {
	return &BankHandler{service: s, logger: logger}
}

func (h *BankHandler) CreateBank(w http.ResponseWriter, r *http.Request) {
	var b domain.Bank
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.service.CreateBank(r.Context(), &b); err != nil {
		h.logger.Error("failed to create bank", "error", err)
		http.Error(w, "failed to create bank", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(b)
}

func (h *BankHandler) GetBank(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	b, err := h.service.GetBank(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "bank not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to get bank", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(b)
}
