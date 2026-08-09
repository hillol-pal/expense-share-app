package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hp/expense-share/internal/domain"
	"github.com/hp/expense-share/internal/domain/expense"
	"github.com/hp/expense-share/internal/platform/id"
	"github.com/hp/expense-share/internal/ports"
)

type ExpenseService struct {
	expenses ports.ExpenseRepository
	groups   ports.GroupRepository
}

func NewExpenseService(expenses ports.ExpenseRepository, groups ports.GroupRepository) *ExpenseService {
	return &ExpenseService{expenses: expenses, groups: groups}
}

func (s *ExpenseService) Create(ctx context.Context, in expense.CreateInput) (*expense.Expense, error) {
	if in.GroupID == "" {
		return nil, fmt.Errorf("%w: group_id is required", domain.ErrValidation)
	}
	g, err := s.groups.GetByID(ctx, in.GroupID)
	if err != nil {
		return nil, err
	}

	// Default currency from group
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = g.Currency
	}
	if currency != g.Currency {
		return nil, fmt.Errorf("%w: expense currency must match group currency %s", domain.ErrValidation, g.Currency)
	}

	// Validate payer is a member
	ok, err := s.groups.IsMember(ctx, in.GroupID, in.PaidBy)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotGroupMember
	}

	// Collect participant IDs for membership checks
	participantIDs := collectParticipantIDs(in)
	for _, uid := range participantIDs {
		ok, err := s.groups.IsMember(ctx, in.GroupID, uid)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%w: %s", domain.ErrNotGroupMember, uid)
		}
	}

	shares, err := expense.ValidateAndBuildShares(in)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrValidation, err)
	}

	now := time.Now().UTC()
	e := &expense.Expense{
		ID:          id.New(),
		GroupID:     in.GroupID,
		PaidBy:      in.PaidBy,
		Amount:      in.Amount,
		Currency:    currency,
		Description: strings.TrimSpace(in.Description),
		SplitType:   in.SplitType,
		Shares:      shares,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.expenses.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *ExpenseService) ListByGroup(ctx context.Context, groupID string) ([]expense.Expense, error) {
	return s.expenses.ListByGroup(ctx, groupID)
}

func collectParticipantIDs(in expense.CreateInput) []string {
	seen := map[string]struct{}{}
	var ids []string
	add := func(uid string) {
		if uid == "" {
			return
		}
		if _, ok := seen[uid]; ok {
			return
		}
		seen[uid] = struct{}{}
		ids = append(ids, uid)
	}
	for _, uid := range in.ParticipantIDs {
		add(uid)
	}
	for uid := range in.ExactShares {
		add(uid)
	}
	for uid := range in.PercentShares {
		add(uid)
	}
	add(in.PaidBy)
	return ids
}
