package settlement

import "time"

// Settlement records a payment that reduces debt between two users in a group.
type Settlement struct {
	ID        string
	GroupID   string
	FromUser  string // payer
	ToUser    string // receiver
	Amount    int64  // minor units
	Currency  string
	Note      string
	CreatedAt time.Time
}

type CreateInput struct {
	GroupID  string
	FromUser string
	ToUser   string
	Amount   int64
	Currency string
	Note     string
}
