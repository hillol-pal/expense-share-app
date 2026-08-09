package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hp/expense-share/internal/domain/settlement"
)

type SettlementRepo struct {
	pool *pgxpool.Pool
}

func NewSettlementRepo(pool *pgxpool.Pool) *SettlementRepo {
	return &SettlementRepo{pool: pool}
}

func (r *SettlementRepo) Create(ctx context.Context, s *settlement.Settlement) error {
	const q = `
		INSERT INTO settlements (id, group_id, from_user, to_user, amount, currency, note, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.pool.Exec(ctx, q,
		s.ID, s.GroupID, s.FromUser, s.ToUser, s.Amount, s.Currency, s.Note, s.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert settlement: %w", err)
	}
	return nil
}

func (r *SettlementRepo) ListByGroup(ctx context.Context, groupID string) ([]settlement.Settlement, error) {
	const q = `
		SELECT id, group_id, from_user, to_user, amount, currency, COALESCE(note, ''), created_at
		FROM settlements WHERE group_id = $1 ORDER BY created_at`
	rows, err := r.pool.Query(ctx, q, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []settlement.Settlement
	for rows.Next() {
		var s settlement.Settlement
		if err := rows.Scan(
			&s.ID, &s.GroupID, &s.FromUser, &s.ToUser, &s.Amount, &s.Currency, &s.Note, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
