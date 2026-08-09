package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hp/expense-share/internal/domain/balance"
)

// BalanceRepo computes balances on read from expenses + settlements (scaffold approach A).
type BalanceRepo struct {
	pool *pgxpool.Pool
}

func NewBalanceRepo(pool *pgxpool.Pool) *BalanceRepo {
	return &BalanceRepo{pool: pool}
}

// netMap key is "from->to" meaning from owes to the amount.
type netKey struct {
	from, to string
}

func (r *BalanceRepo) loadNets(ctx context.Context, groupID string) (map[netKey]int64, string, error) {
	// Currency from group
	var currency string
	if err := r.pool.QueryRow(ctx, `SELECT currency FROM groups WHERE id = $1`, groupID).Scan(&currency); err != nil {
		return nil, "", fmt.Errorf("group currency: %w", err)
	}

	nets := map[netKey]int64{}

	// Each share: participant owes payer (except when participant == payer)
	const qShares = `
		SELECT e.paid_by, s.user_id, s.share_amount
		FROM expenses e
		JOIN expense_shares s ON s.expense_id = e.id
		WHERE e.group_id = $1`
	rows, err := r.pool.Query(ctx, qShares, groupID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	for rows.Next() {
		var paidBy, userID string
		var shareAmt int64
		if err := rows.Scan(&paidBy, &userID, &shareAmt); err != nil {
			return nil, "", err
		}
		if userID == paidBy || shareAmt == 0 {
			continue
		}
		// userID owes paidBy
		nets[netKey{from: userID, to: paidBy}] += shareAmt
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}

	// Settlements: from_user paid to_user => reduces from_user's debt to to_user
	// Model: from_user pays to_user amount => from_user is owed by to_user less,
	// i.e. add debt to_user -> from_user of amount, or reduce from_user -> to_user.
	const qSet = `
		SELECT from_user, to_user, amount FROM settlements WHERE group_id = $1`
	srows, err := r.pool.Query(ctx, qSet, groupID)
	if err != nil {
		return nil, "", err
	}
	defer srows.Close()
	for srows.Next() {
		var from, to string
		var amt int64
		if err := srows.Scan(&from, &to, &amt); err != nil {
			return nil, "", err
		}
		// Payment: from pays to => from owes to less (to owes from the payment credit)
		nets[netKey{from: to, to: from}] += amt
	}
	if err := srows.Err(); err != nil {
		return nil, "", err
	}

	return nets, currency, nil
}

// netPair returns how much a owes b after netting both directions.
func netPair(nets map[netKey]int64, a, b string) int64 {
	return nets[netKey{from: a, to: b}] - nets[netKey{from: b, to: a}]
}

func (r *BalanceRepo) GroupBalances(ctx context.Context, groupID string) (*balance.GroupBalances, error) {
	nets, currency, err := r.loadNets(ctx, groupID)
	if err != nil {
		return nil, err
	}

	// Collect unique users involved
	users := map[string]struct{}{}
	for k := range nets {
		users[k.from] = struct{}{}
		users[k.to] = struct{}{}
	}
	// Also include all members even if zero balance
	mrows, err := r.pool.Query(ctx, `SELECT user_id FROM group_members WHERE group_id = $1`, groupID)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	var memberIDs []string
	for mrows.Next() {
		var uid string
		if err := mrows.Scan(&uid); err != nil {
			return nil, err
		}
		users[uid] = struct{}{}
		memberIDs = append(memberIDs, uid)
	}
	if err := mrows.Err(); err != nil {
		return nil, err
	}

	// Pairwise unique (lexicographic a < b), amount = how much a owes b
	var pairs []balance.PairBalance
	ids := make([]string, 0, len(users))
	for uid := range users {
		ids = append(ids, uid)
	}
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			a, b := ids[i], ids[j]
			if a > b {
				a, b = b, a
			}
			amt := netPair(nets, a, b)
			if amt == 0 {
				continue
			}
			pairs = append(pairs, balance.PairBalance{
				UserA: a, UserB: b, Amount: amt, Currency: currency, GroupID: groupID,
			})
		}
	}

	byUser := make([]balance.UserBalance, 0, len(memberIDs))
	for _, uid := range memberIDs {
		ub := buildUserBalance(nets, groupID, uid, currency)
		byUser = append(byUser, *ub)
	}

	return &balance.GroupBalances{
		GroupID:  groupID,
		Currency: currency,
		Pairs:    pairs,
		ByUser:   byUser,
	}, nil
}

func (r *BalanceRepo) UserBalance(ctx context.Context, groupID, userID string) (*balance.UserBalance, error) {
	nets, currency, err := r.loadNets(ctx, groupID)
	if err != nil {
		return nil, err
	}
	return buildUserBalance(nets, groupID, userID, currency), nil
}

func (r *BalanceRepo) PairBalance(ctx context.Context, userA, userB, groupID string) (*balance.PairBalance, error) {
	if groupID == "" {
		// Scaffold: require group scope for now
		return nil, fmt.Errorf("group_id is required in scaffold (cross-group later)")
	}
	nets, currency, err := r.loadNets(ctx, groupID)
	if err != nil {
		return nil, err
	}
	return &balance.PairBalance{
		UserA:    userA,
		UserB:    userB,
		Amount:   netPair(nets, userA, userB),
		Currency: currency,
		GroupID:  groupID,
	}, nil
}

func buildUserBalance(nets map[netKey]int64, groupID, userID, currency string) *balance.UserBalance {
	owes := map[string]int64{}
	owedBy := map[string]int64{}
	var net int64

	// Collect counterparts
	counterparts := map[string]struct{}{}
	for k := range nets {
		if k.from == userID {
			counterparts[k.to] = struct{}{}
		}
		if k.to == userID {
			counterparts[k.from] = struct{}{}
		}
	}
	for c := range counterparts {
		amt := netPair(nets, userID, c) // positive => userID owes c
		if amt > 0 {
			owes[c] = amt
			net -= amt
		} else if amt < 0 {
			owedBy[c] = -amt
			net += -amt
		}
	}
	return &balance.UserBalance{
		UserID:     userID,
		GroupID:    groupID,
		Currency:   currency,
		NetBalance: net,
		Owes:       owes,
		OwedBy:     owedBy,
	}
}
