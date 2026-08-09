package handler

import (
	"net/http"
	"time"

	"github.com/hp/expense-share/internal/adapter/http/dto"
	"github.com/hp/expense-share/internal/domain/expense"
	"github.com/hp/expense-share/internal/service"
)

type ExpenseHandler struct {
	svc *service.ExpenseService
}

func NewExpenseHandler(svc *service.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{svc: svc}
}

func (h *ExpenseHandler) Create(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	var req dto.CreateExpenseRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, dto.ErrorResponse{Error: "invalid json: " + err.Error()})
		return
	}
	e, err := h.svc.Create(r.Context(), expense.CreateInput{
		GroupID:        groupID,
		PaidBy:         req.PaidBy,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Description:    req.Description,
		SplitType:      expense.SplitType(req.SplitType),
		ParticipantIDs: req.ParticipantIDs,
		ExactShares:    req.ExactShares,
		PercentShares:  req.PercentShares,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toExpenseResponse(e))
}

func (h *ExpenseHandler) ListByGroup(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	list, err := h.svc.ListByGroup(r.Context(), groupID)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]dto.ExpenseResponse, 0, len(list))
	for i := range list {
		out = append(out, toExpenseResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, out)
}

func toExpenseResponse(e *expense.Expense) dto.ExpenseResponse {
	shares := make([]dto.ShareResponse, 0, len(e.Shares))
	for _, s := range e.Shares {
		shares = append(shares, dto.ShareResponse{
			UserID:       s.UserID,
			ShareAmount:  s.ShareAmount,
			SharePercent: s.SharePercent,
		})
	}
	return dto.ExpenseResponse{
		ID:          e.ID,
		GroupID:     e.GroupID,
		PaidBy:      e.PaidBy,
		Amount:      e.Amount,
		Currency:    e.Currency,
		Description: e.Description,
		SplitType:   string(e.SplitType),
		Shares:      shares,
		CreatedAt:   e.CreatedAt.Format(time.RFC3339),
	}
}
