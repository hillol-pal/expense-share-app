package handler

import (
	"net/http"
	"time"

	"github.com/hp/expense-share/internal/adapter/http/dto"
	"github.com/hp/expense-share/internal/domain/group"
	"github.com/hp/expense-share/internal/service"
)

type GroupHandler struct {
	svc *service.GroupService
}

func NewGroupHandler(svc *service.GroupService) *GroupHandler {
	return &GroupHandler{svc: svc}
}

func (h *GroupHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateGroupRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, dto.ErrorResponse{Error: "invalid json: " + err.Error()})
		return
	}
	g, err := h.svc.Create(r.Context(), group.CreateInput{
		Name:      req.Name,
		Currency:  req.Currency,
		CreatedBy: req.CreatedBy,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.GroupResponse{
		ID:        g.ID,
		Name:      g.Name,
		Currency:  g.Currency,
		CreatedBy: g.CreatedBy,
		CreatedAt: g.CreatedAt.Format(time.RFC3339),
	})
}

func (h *GroupHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.GroupResponse{
		ID:        g.ID,
		Name:      g.Name,
		Currency:  g.Currency,
		CreatedBy: g.CreatedBy,
		CreatedAt: g.CreatedAt.Format(time.RFC3339),
	})
}

func (h *GroupHandler) AddMembers(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	var req dto.AddMembersRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, dto.ErrorResponse{Error: "invalid json: " + err.Error()})
		return
	}
	role := group.RoleMember
	if req.Role != "" {
		role = group.Role(req.Role)
	}
	if err := h.svc.AddMembers(r.Context(), group.AddMembersInput{
		GroupID: groupID,
		UserIDs: req.UserIDs,
		Role:    role,
	}); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (h *GroupHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	members, err := h.svc.ListMembers(r.Context(), groupID)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]dto.MemberResponse, 0, len(members))
	for _, m := range members {
		out = append(out, dto.MemberResponse{
			GroupID:  m.GroupID,
			UserID:   m.UserID,
			Role:     string(m.Role),
			JoinedAt: m.JoinedAt.Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, out)
}
