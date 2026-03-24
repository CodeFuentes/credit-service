package handler

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/codefuentes/credit-service/internal/domain"
	"github.com/codefuentes/credit-service/internal/service"
)

type CreditHandler struct {
	service *service.CreditService
	logger  *slog.Logger
}

func NewCreditHandler(s *service.CreditService, logger *slog.Logger) *CreditHandler {
	return &CreditHandler{service: s, logger: logger}
}

func (h *CreditHandler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	var req service.CreateCreditInput

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req.CreditType = normalizeCreditType(req.CreditType)

	credit, err := h.service.CreateCredit(r.Context(), req)
	if err != nil {
		h.logger.Error("failed to create credit", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(credit)
}

func (h *CreditHandler) GetCredit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	credit, err := h.service.GetCredit(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "credit not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to get credit", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(credit)
}

func (h *CreditHandler) Evaluate(w http.ResponseWriter, r *http.Request) {
	var req service.CreateCreditInput

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req.CreditType = normalizeCreditType(req.CreditType)

	res, err := h.service.EvaluateCredit(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func normalizeCreditType(input domain.CreditType) domain.CreditType {
	return domain.CreditType(strings.ToUpper(string(input)))
}
