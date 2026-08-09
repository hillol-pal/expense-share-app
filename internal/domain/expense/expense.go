package expense

import (
	"fmt"
	"time"
)

// SplitType defines how an expense is allocated.
type SplitType string

const (
	SplitEqual      SplitType = "equal"
	SplitExact      SplitType = "exact"      // custom absolute amounts
	SplitPercentage SplitType = "percentage"
)

// Expense is money paid by one user and shared among participants.
// Amount is always in minor currency units (e.g. cents).
type Expense struct {
	ID          string
	GroupID     string
	PaidBy      string
	Amount      int64 // minor units
	Currency    string
	Description string
	SplitType   SplitType
	Shares      []Share
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Share is one participant's resolved portion of an expense.
type Share struct {
	UserID       string
	ShareAmount  int64   // resolved minor units (always set after validation)
	SharePercent float64 // only for percentage splits; 0 otherwise
}

// CreateInput is the application-level command for adding an expense.
type CreateInput struct {
	GroupID     string
	PaidBy      string
	Amount      int64
	Currency    string
	Description string
	SplitType   SplitType
	// Participants for equal split (if empty, service may default to all group members later).
	ParticipantIDs []string
	// ExactShares: user_id -> minor units (for SplitExact).
	ExactShares map[string]int64
	// PercentShares: user_id -> percent 0-100 (for SplitPercentage); must sum to 100.
	PercentShares map[string]float64
}

// ValidateAndBuildShares resolves CreateInput into concrete Share rows.
// Pure domain logic — no I/O.
func ValidateAndBuildShares(in CreateInput) ([]Share, error) {
	if in.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	if in.PaidBy == "" {
		return nil, fmt.Errorf("paid_by is required")
	}

	switch in.SplitType {
	case SplitEqual:
		return splitEqual(in.Amount, in.ParticipantIDs)
	case SplitExact:
		return splitExact(in.Amount, in.ExactShares)
	case SplitPercentage:
		return splitPercentage(in.Amount, in.PercentShares)
	default:
		return nil, fmt.Errorf("unsupported split_type: %s", in.SplitType)
	}
}

func splitEqual(total int64, participants []string) ([]Share, error) {
	n := len(participants)
	if n == 0 {
		return nil, fmt.Errorf("equal split requires at least one participant")
	}
	base := total / int64(n)
	rem := total % int64(n)
	shares := make([]Share, 0, n)
	for i, uid := range participants {
		amt := base
		if int64(i) < rem {
			amt++ // distribute remainder cents to first rem participants
		}
		shares = append(shares, Share{UserID: uid, ShareAmount: amt})
	}
	return shares, nil
}

func splitExact(total int64, exact map[string]int64) ([]Share, error) {
	if len(exact) == 0 {
		return nil, fmt.Errorf("exact split requires share amounts")
	}
	var sum int64
	shares := make([]Share, 0, len(exact))
	for uid, amt := range exact {
		if amt < 0 {
			return nil, fmt.Errorf("share for %s cannot be negative", uid)
		}
		sum += amt
		shares = append(shares, Share{UserID: uid, ShareAmount: amt})
	}
	if sum != total {
		return nil, fmt.Errorf("exact shares sum %d != expense amount %d", sum, total)
	}
	return shares, nil
}

func splitPercentage(total int64, pct map[string]float64) ([]Share, error) {
	if len(pct) == 0 {
		return nil, fmt.Errorf("percentage split requires share percents")
	}
	var sumPct float64
	type pair struct {
		uid string
		p   float64
	}
	ordered := make([]pair, 0, len(pct))
	for uid, p := range pct {
		if p < 0 {
			return nil, fmt.Errorf("percent for %s cannot be negative", uid)
		}
		sumPct += p
		ordered = append(ordered, pair{uid, p})
	}
	// Allow tiny floating error
	if sumPct < 99.999 || sumPct > 100.001 {
		return nil, fmt.Errorf("percentages must sum to 100, got %v", sumPct)
	}

	shares := make([]Share, 0, len(ordered))
	var allocated int64
	for i, item := range ordered {
		var amt int64
		if i == len(ordered)-1 {
			amt = total - allocated // last person gets remainder
		} else {
			amt = int64(float64(total) * item.p / 100.0)
			allocated += amt
		}
		shares = append(shares, Share{
			UserID:       item.uid,
			ShareAmount:  amt,
			SharePercent: item.p,
		})
	}
	return shares, nil
}
