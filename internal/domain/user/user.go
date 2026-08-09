package user

import "time"

// User is a local profile. When Keycloak is added, external_subject links OIDC sub.
type User struct {
	ID              string
	Email           string
	DisplayName     string
	ExternalSubject string // empty until OIDC linking
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type CreateInput struct {
	Email       string
	DisplayName string
}
