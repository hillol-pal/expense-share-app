package handler

import (
	"net/http"
	"time"

	"github.com/hp/expense-share/internal/adapter/http/dto"
	"github.com/hp/expense-share/internal/domain/settlement"
	"github.com/hp/expense-share/internal/service"
)

type SettlementHandler struct {
	svc *service.SettlementService
}

func NewSettlementHandler(svc *service.SettlementService) *SettlementHandler {
	return &SettlementHandler{svc: svc}
}

func (h *SettlementHandler) Create(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	var req dto.CreateSettlementRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, dto.ErrorResponse{Error: "invalid json: " + err.Error()})
		return
	}
	st, err := h.svc.Create(r.Context(), settlement.CreateInput{
		GroupID:  groupID,
		FromUser: req.FromUser,
		ToUser:   req.ToUser,
		Amount:   req.Amount,
		Currency: req.Currency,
		Note:     req.Note,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.SettlementResponse{
		ID:        st.ID,
		GroupID:   st.GroupID,
		FromUser:  st.FromUser,
		ToUser:    st.ToUser,
		Amount:    st.Amount,
		Currency:  st.Currency,
		Note:      st.Note,
		CreatedAt: st.CreatedAt.Format(time.RFC3339),
	})
}
