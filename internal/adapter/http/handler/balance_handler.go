package handler

import (
	"net/http"

	"github.com/hp/expense-share/internal/adapter/http/dto"
	"github.com/hp/expense-share/internal/domain/balance"
	"github.com/hp/expense-share/internal/service"
)

type BalanceHandler struct {
	svc *service.BalanceService
}

func NewBalanceHandler(svc *service.BalanceService) *BalanceHandler {
	return &BalanceHandler{svc: svc}
}

func (h *BalanceHandler) GroupBalances(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	gb, err := h.svc.GroupBalances(r.Context(), groupID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toGroupBalancesResponse(gb))
}

func (h *BalanceHandler) UserBalance(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	userID := r.PathValue("userId")
	ub, err := h.svc.UserBalance(r.Context(), groupID, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserBalanceResponse(ub))
}

func (h *BalanceHandler) PairBalance(w http.ResponseWriter, r *http.Request) {
	userA := r.URL.Query().Get("user_a")
	userB := r.URL.Query().Get("user_b")
	groupID := r.URL.Query().Get("group_id")
	pb, err := h.svc.PairBalance(r.Context(), userA, userB, groupID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.PairBalanceResponse{
		UserA:    pb.UserA,
		UserB:    pb.UserB,
		Amount:   pb.Amount,
		Currency: pb.Currency,
		GroupID:  pb.GroupID,
	})
}

func toGroupBalancesResponse(gb *balance.GroupBalances) dto.GroupBalancesResponse {
	pairs := make([]dto.PairBalanceResponse, 0, len(gb.Pairs))
	for _, p := range gb.Pairs {
		pairs = append(pairs, dto.PairBalanceResponse{
			UserA:    p.UserA,
			UserB:    p.UserB,
			Amount:   p.Amount,
			Currency: p.Currency,
			GroupID:  p.GroupID,
		})
	}
	byUser := make([]dto.UserBalanceResponse, 0, len(gb.ByUser))
	for i := range gb.ByUser {
		byUser = append(byUser, toUserBalanceResponse(&gb.ByUser[i]))
	}
	return dto.GroupBalancesResponse{
		GroupID:  gb.GroupID,
		Currency: gb.Currency,
		Pairs:    pairs,
		ByUser:   byUser,
	}
}

func toUserBalanceResponse(ub *balance.UserBalance) dto.UserBalanceResponse {
	owes := ub.Owes
	if owes == nil {
		owes = map[string]int64{}
	}
	owedBy := ub.OwedBy
	if owedBy == nil {
		owedBy = map[string]int64{}
	}
	return dto.UserBalanceResponse{
		UserID:     ub.UserID,
		GroupID:    ub.GroupID,
		Currency:   ub.Currency,
		NetBalance: ub.NetBalance,
		Owes:       owes,
		OwedBy:     owedBy,
	}
}
