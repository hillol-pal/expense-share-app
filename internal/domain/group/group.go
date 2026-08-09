package group

import "time"

type Role string

const (
	RoleOwner  Role = "owner"
	RoleMember Role = "member"
)

// Group is a shared expense container (e.g. trip, household).
type Group struct {
	ID        string
	Name      string
	Currency  string // ISO 4217; single currency per group in v1
	CreatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Member struct {
	GroupID  string
	UserID   string
	Role     Role
	JoinedAt time.Time
}

type CreateInput struct {
	Name      string
	Currency  string
	CreatedBy string
}

type AddMembersInput struct {
	GroupID string
	UserIDs []string
	Role    Role // default member
}
