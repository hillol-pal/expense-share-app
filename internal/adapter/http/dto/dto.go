package dto

// --- Users ---

type CreateUserRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type UserResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"created_at"`
}

// --- Groups ---

type CreateGroupRequest struct {
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	CreatedBy string `json:"created_by"`
}

type GroupResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	CreatedBy string `json:"created_by"`
	CreatedAt string `json:"created_at"`
}

type AddMembersRequest struct {
	UserIDs []string `json:"user_ids"`
	Role    string   `json:"role,omitempty"`
}

type MemberResponse struct {
	GroupID  string `json:"group_id"`
	UserID   string `json:"user_id"`
	Role     string `json:"role"`
	JoinedAt string `json:"joined_at"`
}

// --- Expenses ---

type CreateExpenseRequest struct {
	PaidBy         string             `json:"paid_by"`
	Amount         int64              `json:"amount"` // minor units
	Currency       string             `json:"currency,omitempty"`
	Description    string             `json:"description"`
	SplitType      string             `json:"split_type"` // equal | exact | percentage
	ParticipantIDs []string           `json:"participant_ids,omitempty"`
	ExactShares    map[string]int64   `json:"exact_shares,omitempty"`
	PercentShares  map[string]float64 `json:"percent_shares,omitempty"`
}

type ShareResponse struct {
	UserID       string  `json:"user_id"`
	ShareAmount  int64   `json:"share_amount"`
	SharePercent float64 `json:"share_percent,omitempty"`
}

type ExpenseResponse struct {
	ID          string          `json:"id"`
	GroupID     string          `json:"group_id"`
	PaidBy      string          `json:"paid_by"`
	Amount      int64           `json:"amount"`
	Currency    string          `json:"currency"`
	Description string          `json:"description"`
	SplitType   string          `json:"split_type"`
	Shares      []ShareResponse `json:"shares"`
	CreatedAt   string          `json:"created_at"`
}

// --- Balances ---

type PairBalanceResponse struct {
	UserA    string `json:"user_a"`
	UserB    string `json:"user_b"`
	Amount   int64  `json:"amount"` // positive => A owes B
	Currency string `json:"currency"`
	GroupID  string `json:"group_id,omitempty"`
}

type UserBalanceResponse struct {
	UserID     string           `json:"user_id"`
	GroupID    string           `json:"group_id"`
	Currency   string           `json:"currency"`
	NetBalance int64            `json:"net_balance"`
	Owes       map[string]int64 `json:"owes"`
	OwedBy     map[string]int64 `json:"owed_by"`
}

type GroupBalancesResponse struct {
	GroupID  string                `json:"group_id"`
	Currency string                `json:"currency"`
	Pairs    []PairBalanceResponse `json:"pairs"`
	ByUser   []UserBalanceResponse `json:"by_user,omitempty"`
}

// --- Settlements ---

type CreateSettlementRequest struct {
	FromUser string `json:"from_user"`
	ToUser   string `json:"to_user"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency,omitempty"`
	Note     string `json:"note,omitempty"`
}

type SettlementResponse struct {
	ID        string `json:"id"`
	GroupID   string `json:"group_id"`
	FromUser  string `json:"from_user"`
	ToUser    string `json:"to_user"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Note      string `json:"note,omitempty"`
	CreatedAt string `json:"created_at"`
}

// --- Common ---

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
