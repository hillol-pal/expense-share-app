package ports

import (
	"context"

	"github.com/hp/expense-share/internal/domain/balance"
	"github.com/hp/expense-share/internal/domain/expense"
	"github.com/hp/expense-share/internal/domain/group"
	"github.com/hp/expense-share/internal/domain/settlement"
	"github.com/hp/expense-share/internal/domain/user"
)

// UserRepository persists user profiles.
type UserRepository interface {
	Create(ctx context.Context, u *user.User) error
	GetByID(ctx context.Context, id string) (*user.User, error)
	GetByEmail(ctx context.Context, email string) (*user.User, error)
}

// GroupRepository persists groups and membership.
type GroupRepository interface {
	Create(ctx context.Context, g *group.Group, owner *group.Member) error
	GetByID(ctx context.Context, id string) (*group.Group, error)
	AddMembers(ctx context.Context, members []group.Member) error
	ListMembers(ctx context.Context, groupID string) ([]group.Member, error)
	IsMember(ctx context.Context, groupID, userID string) (bool, error)
}

// ExpenseRepository persists expenses and shares.
type ExpenseRepository interface {
	Create(ctx context.Context, e *expense.Expense) error
	GetByID(ctx context.Context, id string) (*expense.Expense, error)
	ListByGroup(ctx context.Context, groupID string) ([]expense.Expense, error)
}

// SettlementRepository persists settlements.
type SettlementRepository interface {
	Create(ctx context.Context, s *settlement.Settlement) error
	ListByGroup(ctx context.Context, groupID string) ([]settlement.Settlement, error)
}

// BalanceRepository computes or reads balances.
// Scaffold: compute-on-read from expenses + settlements.
type BalanceRepository interface {
	GroupBalances(ctx context.Context, groupID string) (*balance.GroupBalances, error)
	UserBalance(ctx context.Context, groupID, userID string) (*balance.UserBalance, error)
	PairBalance(ctx context.Context, userA, userB string, groupID string) (*balance.PairBalance, error)
}

// TxManager runs work in a DB transaction (optional for multi-repo writes).
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
