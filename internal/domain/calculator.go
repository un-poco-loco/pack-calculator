package domain

import (
	"errors"
	"maps"
	"sort"
)

type Solution struct {
	TotalItems int         `json:"totalItems"`
	TotalPacks int         `json:"totalPacks"`
	Packs      map[int]int `json:"packs"` // packSize -> quantity
}

type state struct {
	totalItems int
	totalPacks int
	packs      map[int]int
}

// CalculateOptimalPacks Priority: minimize total items shipped, then minimize pack count.
func CalculateOptimalPacks(orderAmount int, packSizes []int) (*Solution, error) {
	if orderAmount < 0 {
		return nil, errors.New("order amount must be non-negative")
	}

	if len(packSizes) == 0 {
		return nil, errors.New("pack sizes cannot be empty")
	}

	if orderAmount == 0 {
		return &Solution{Packs: make(map[int]int)}, nil
	}

	validSizes := make([]int, 0, len(packSizes))
	for _, size := range packSizes {
		if size > 0 {
			validSizes = append(validSizes, size)
		}
	}

	if len(validSizes) == 0 {
		return nil, errors.New("no valid pack sizes provided")
	}

	sort.Ints(validSizes)

	maxPackSize := validSizes[len(validSizes)-1]
	dpSize := orderAmount + maxPackSize + 1
	dp := make([]*state, dpSize)

	dp[0] = &state{packs: make(map[int]int)}

	for i := 0; i < dpSize; i++ {
		if dp[i] == nil {
			continue
		}

		for _, packSize := range validSizes {
			nextIdx := i + packSize
			if nextIdx >= dpSize {
				continue
			}

			newState := &state{
				totalItems: dp[i].totalItems + packSize,
				totalPacks: dp[i].totalPacks + 1,
				packs:      maps.Clone(dp[i].packs),
			}
			newState.packs[packSize]++

			if dp[nextIdx] == nil || isBetter(newState, dp[nextIdx]) {
				dp[nextIdx] = newState
			}
		}
	}

	var best *state
	for i := orderAmount; i < dpSize; i++ {
		if dp[i] != nil && (best == nil || isBetter(dp[i], best)) {
			best = dp[i]
		}
	}

	return &Solution{
		TotalItems: best.totalItems,
		TotalPacks: best.totalPacks,
		Packs:      best.packs,
	}, nil
}

func isBetter(a, b *state) bool {
	if a.totalItems != b.totalItems {
		return a.totalItems < b.totalItems
	}
	return a.totalPacks < b.totalPacks
}
