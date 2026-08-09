package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hp/expense-share/internal/domain"
	"github.com/hp/expense-share/internal/domain/expense"
)

type ExpenseRepo struct {
	pool *pgxpool.Pool
}

func NewExpenseRepo(pool *pgxpool.Pool) *ExpenseRepo {
	return &ExpenseRepo{pool: pool}
}

func (r *ExpenseRepo) Create(ctx context.Context, e *expense.Expense) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const qExp = `
		INSERT INTO expenses (id, group_id, paid_by, amount, currency, description, split_type, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	if _, err := tx.Exec(ctx, qExp,
		e.ID, e.GroupID, e.PaidBy, e.Amount, e.Currency, e.Description, string(e.SplitType), e.CreatedAt, e.UpdatedAt,
	); err != nil {
		return fmt.Errorf("insert expense: %w", err)
	}

	const qShare = `
		INSERT INTO expense_shares (expense_id, user_id, share_amount, share_percent)
		VALUES ($1, $2, $3, $4)`
	for _, s := range e.Shares {
		var pct any
		if s.SharePercent != 0 {
			pct = s.SharePercent
		}
		if _, err := tx.Exec(ctx, qShare, e.ID, s.UserID, s.ShareAmount, pct); err != nil {
			return fmt.Errorf("insert share: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (r *ExpenseRepo) GetByID(ctx context.Context, id string) (*expense.Expense, error) {
	const q = `
		SELECT id, group_id, paid_by, amount, currency, description, split_type, created_at, updated_at
		FROM expenses WHERE id = $1`
	var e expense.Expense
	var st string
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&e.ID, &e.GroupID, &e.PaidBy, &e.Amount, &e.Currency, &e.Description, &st, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	e.SplitType = expense.SplitType(st)
	shares, err := r.loadShares(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	e.Shares = shares
	return &e, nil
}

func (r *ExpenseRepo) ListByGroup(ctx context.Context, groupID string) ([]expense.Expense, error) {
	const q = `
		SELECT id, group_id, paid_by, amount, currency, description, split_type, created_at, updated_at
		FROM expenses WHERE group_id = $1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []expense.Expense
	for rows.Next() {
		var e expense.Expense
		var st string
		if err := rows.Scan(
			&e.ID, &e.GroupID, &e.PaidBy, &e.Amount, &e.Currency, &e.Description, &st, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		e.SplitType = expense.SplitType(st)
		list = append(list, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range list {
		shares, err := r.loadShares(ctx, list[i].ID)
		if err != nil {
			return nil, err
		}
		list[i].Shares = shares
	}
	return list, nil
}

func (r *ExpenseRepo) loadShares(ctx context.Context, expenseID string) ([]expense.Share, error) {
	const q = `
		SELECT user_id, share_amount, COALESCE(share_percent, 0)
		FROM expense_shares WHERE expense_id = $1`
	rows, err := r.pool.Query(ctx, q, expenseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var shares []expense.Share
	for rows.Next() {
		var s expense.Share
		if err := rows.Scan(&s.UserID, &s.ShareAmount, &s.SharePercent); err != nil {
			return nil, err
		}
		shares = append(shares, s)
	}
	return shares, rows.Err()
}
