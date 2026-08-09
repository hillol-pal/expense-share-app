package expense

import (
	"testing"
)

func TestSplitEqual(t *testing.T) {
	shares, err := ValidateAndBuildShares(CreateInput{
		PaidBy:         "u1",
		Amount:         100,
		SplitType:      SplitEqual,
		ParticipantIDs: []string{"u1", "u2", "u3"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var sum int64
	for _, s := range shares {
		sum += s.ShareAmount
	}
	if sum != 100 {
		t.Fatalf("sum=%d want 100", sum)
	}
	// 100/3 => 34, 33, 33
	if shares[0].ShareAmount != 34 || shares[1].ShareAmount != 33 || shares[2].ShareAmount != 33 {
		t.Fatalf("unexpected shares: %+v", shares)
	}
}

func TestSplitExact(t *testing.T) {
	shares, err := ValidateAndBuildShares(CreateInput{
		PaidBy:    "u1",
		Amount:    1000,
		SplitType: SplitExact,
		ExactShares: map[string]int64{
			"u1": 200,
			"u2": 300,
			"u3": 500,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(shares) != 3 {
		t.Fatalf("len=%d", len(shares))
	}
}

func TestSplitExactMismatch(t *testing.T) {
	_, err := ValidateAndBuildShares(CreateInput{
		PaidBy:    "u1",
		Amount:    100,
		SplitType: SplitExact,
		ExactShares: map[string]int64{
			"u1": 40,
			"u2": 40,
		},
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSplitPercentage(t *testing.T) {
	shares, err := ValidateAndBuildShares(CreateInput{
		PaidBy:    "u1",
		Amount:    1000,
		SplitType: SplitPercentage,
		PercentShares: map[string]float64{
			"u1": 50,
			"u2": 30,
			"u3": 20,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var sum int64
	for _, s := range shares {
		sum += s.ShareAmount
	}
	if sum != 1000 {
		t.Fatalf("sum=%d want 1000", sum)
	}
}
