package service

import (
	"context"
	"fmt"

	"github.com/hp/expense-share/internal/domain"
	"github.com/hp/expense-share/internal/domain/balance"
	"github.com/hp/expense-share/internal/ports"
)

type BalanceService struct {
	balances ports.BalanceRepository
	groups   ports.GroupRepository
}

func NewBalanceService(balances ports.BalanceRepository, groups ports.GroupRepository) *BalanceService {
	return &BalanceService{balances: balances, groups: groups}
}

func (s *BalanceService) GroupBalances(ctx context.Context, groupID string) (*balance.GroupBalances, error) {
	if groupID == "" {
		return nil, fmt.Errorf("%w: group_id is required", domain.ErrValidation)
	}
	if _, err := s.groups.GetByID(ctx, groupID); err != nil {
		return nil, err
	}
	return s.balances.GroupBalances(ctx, groupID)
}

func (s *BalanceService) UserBalance(ctx context.Context, groupID, userID string) (*balance.UserBalance, error) {
	if groupID == "" || userID == "" {
		return nil, fmt.Errorf("%w: group_id and user_id are required", domain.ErrValidation)
	}
	return s.balances.UserBalance(ctx, groupID, userID)
}

// PairBalance returns how much userA owes userB (positive) or is owed (negative).
// groupID may be empty to aggregate across groups (when implemented).
func (s *BalanceService) PairBalance(ctx context.Context, userA, userB, groupID string) (*balance.PairBalance, error) {
	if userA == "" || userB == "" {
		return nil, fmt.Errorf("%w: user_a and user_b are required", domain.ErrValidation)
	}
	if userA == userB {
		return nil, fmt.Errorf("%w: user_a and user_b must differ", domain.ErrValidation)
	}
	return s.balances.PairBalance(ctx, userA, userB, groupID)
}
