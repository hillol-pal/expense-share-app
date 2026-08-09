package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hp/expense-share/internal/domain"
	"github.com/hp/expense-share/internal/domain/settlement"
	"github.com/hp/expense-share/internal/platform/id"
	"github.com/hp/expense-share/internal/ports"
)

type SettlementService struct {
	settlements ports.SettlementRepository
	groups      ports.GroupRepository
}

func NewSettlementService(settlements ports.SettlementRepository, groups ports.GroupRepository) *SettlementService {
	return &SettlementService{settlements: settlements, groups: groups}
}

func (s *SettlementService) Create(ctx context.Context, in settlement.CreateInput) (*settlement.Settlement, error) {
	if in.GroupID == "" || in.FromUser == "" || in.ToUser == "" {
		return nil, fmt.Errorf("%w: group_id, from_user, to_user are required", domain.ErrValidation)
	}
	if in.FromUser == in.ToUser {
		return nil, fmt.Errorf("%w: from_user and to_user must differ", domain.ErrValidation)
	}
	if in.Amount <= 0 {
		return nil, fmt.Errorf("%w: amount must be positive", domain.ErrValidation)
	}

	g, err := s.groups.GetByID(ctx, in.GroupID)
	if err != nil {
		return nil, err
	}
	for _, uid := range []string{in.FromUser, in.ToUser} {
		ok, err := s.groups.IsMember(ctx, in.GroupID, uid)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%w: %s", domain.ErrNotGroupMember, uid)
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = g.Currency
	}

	st := &settlement.Settlement{
		ID:        id.New(),
		GroupID:   in.GroupID,
		FromUser:  in.FromUser,
		ToUser:    in.ToUser,
		Amount:    in.Amount,
		Currency:  currency,
		Note:      strings.TrimSpace(in.Note),
		CreatedAt: time.Now().UTC(),
	}
	if err := s.settlements.Create(ctx, st); err != nil {
		return nil, err
	}
	return st, nil
}
