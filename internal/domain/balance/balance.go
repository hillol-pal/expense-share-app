package balance

// PairBalance is the net debt between two users (positive => A owes B).
type PairBalance struct {
	UserA  string
	UserB  string
	// Amount is how much UserA owes UserB in minor units.
	// Negative means UserB owes UserA |Amount|.
	Amount   int64
	Currency string
	GroupID  string // empty if aggregated across groups
}

// UserBalance summarizes one user's position inside a group.
type UserBalance struct {
	UserID   string
	GroupID  string
	Currency string
	// NetBalance: positive => others owe this user; negative => this user owes others.
	NetBalance int64
	// Owes: counterpart => amount this user owes them
	Owes map[string]int64
	// OwedBy: counterpart => amount they owe this user
	OwedBy map[string]int64
}

// GroupBalances is the full balance snapshot for a group.
type GroupBalances struct {
	GroupID  string
	Currency string
	// Pairs: undirected unique pairs with net amounts (UserA < UserB lexicographically recommended by service).
	Pairs []PairBalance
	// ByUser: optional per-user summary
	ByUser []UserBalance
}
