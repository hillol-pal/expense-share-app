package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hp/expense-share/internal/domain"
	"github.com/hp/expense-share/internal/domain/group"
)

type GroupRepo struct {
	pool *pgxpool.Pool
}

func NewGroupRepo(pool *pgxpool.Pool) *GroupRepo {
	return &GroupRepo{pool: pool}
}

func (r *GroupRepo) Create(ctx context.Context, g *group.Group, owner *group.Member) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const qGroup = `
		INSERT INTO groups (id, name, currency, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	if _, err := tx.Exec(ctx, qGroup,
		g.ID, g.Name, g.Currency, g.CreatedBy, g.CreatedAt, g.UpdatedAt,
	); err != nil {
		return fmt.Errorf("insert group: %w", err)
	}

	const qMember = `
		INSERT INTO group_members (group_id, user_id, role, joined_at)
		VALUES ($1, $2, $3, $4)`
	if _, err := tx.Exec(ctx, qMember,
		owner.GroupID, owner.UserID, string(owner.Role), owner.JoinedAt,
	); err != nil {
		return fmt.Errorf("insert owner: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *GroupRepo) GetByID(ctx context.Context, id string) (*group.Group, error) {
	const q = `
		SELECT id, name, currency, created_by, created_at, updated_at
		FROM groups WHERE id = $1`
	var g group.Group
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&g.ID, &g.Name, &g.Currency, &g.CreatedBy, &g.CreatedAt, &g.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get group: %w", err)
	}
	return &g, nil
}

func (r *GroupRepo) AddMembers(ctx context.Context, members []group.Member) error {
	if len(members) == 0 {
		return nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const q = `
		INSERT INTO group_members (group_id, user_id, role, joined_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (group_id, user_id) DO NOTHING`
	for _, m := range members {
		if _, err := tx.Exec(ctx, q, m.GroupID, m.UserID, string(m.Role), m.JoinedAt); err != nil {
			return fmt.Errorf("insert member: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (r *GroupRepo) ListMembers(ctx context.Context, groupID string) ([]group.Member, error) {
	const q = `
		SELECT group_id, user_id, role, joined_at
		FROM group_members WHERE group_id = $1 ORDER BY joined_at`
	rows, err := r.pool.Query(ctx, q, groupID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()

	var out []group.Member
	for rows.Next() {
		var m group.Member
		var role string
		if err := rows.Scan(&m.GroupID, &m.UserID, &role, &m.JoinedAt); err != nil {
			return nil, err
		}
		m.Role = group.Role(role)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *GroupRepo) IsMember(ctx context.Context, groupID, userID string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = $1 AND user_id = $2)`
	var ok bool
	if err := r.pool.QueryRow(ctx, q, groupID, userID).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}
