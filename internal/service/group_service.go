package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hp/expense-share/internal/domain"
	"github.com/hp/expense-share/internal/domain/group"
	"github.com/hp/expense-share/internal/platform/id"
	"github.com/hp/expense-share/internal/ports"
)

type GroupService struct {
	groups ports.GroupRepository
	users  ports.UserRepository
}

func NewGroupService(groups ports.GroupRepository, users ports.UserRepository) *GroupService {
	return &GroupService{groups: groups, users: users}
}

func (s *GroupService) Create(ctx context.Context, in group.CreateInput) (*group.Group, error) {
	name := strings.TrimSpace(in.Name)
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if name == "" || in.CreatedBy == "" {
		return nil, fmt.Errorf("%w: name and created_by are required", domain.ErrValidation)
	}
	if currency == "" {
		currency = "USD"
	}
	if _, err := s.users.GetByID(ctx, in.CreatedBy); err != nil {
		return nil, fmt.Errorf("created_by: %w", err)
	}

	now := time.Now().UTC()
	g := &group.Group{
		ID:        id.New(),
		Name:      name,
		Currency:  currency,
		CreatedBy: in.CreatedBy,
		CreatedAt: now,
		UpdatedAt: now,
	}
	owner := &group.Member{
		GroupID:  g.ID,
		UserID:   in.CreatedBy,
		Role:     group.RoleOwner,
		JoinedAt: now,
	}
	if err := s.groups.Create(ctx, g, owner); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *GroupService) Get(ctx context.Context, groupID string) (*group.Group, error) {
	return s.groups.GetByID(ctx, groupID)
}

func (s *GroupService) AddMembers(ctx context.Context, in group.AddMembersInput) error {
	if in.GroupID == "" || len(in.UserIDs) == 0 {
		return fmt.Errorf("%w: group_id and user_ids are required", domain.ErrValidation)
	}
	if _, err := s.groups.GetByID(ctx, in.GroupID); err != nil {
		return err
	}
	role := in.Role
	if role == "" {
		role = group.RoleMember
	}
	now := time.Now().UTC()
	members := make([]group.Member, 0, len(in.UserIDs))
	for _, uid := range in.UserIDs {
		if _, err := s.users.GetByID(ctx, uid); err != nil {
			return fmt.Errorf("user %s: %w", uid, err)
		}
		members = append(members, group.Member{
			GroupID:  in.GroupID,
			UserID:   uid,
			Role:     role,
			JoinedAt: now,
		})
	}
	return s.groups.AddMembers(ctx, members)
}

func (s *GroupService) ListMembers(ctx context.Context, groupID string) ([]group.Member, error) {
	return s.groups.ListMembers(ctx, groupID)
}
