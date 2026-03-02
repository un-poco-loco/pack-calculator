package domain

import (
	"maps"
	"testing"
)

func TestCalculateOptimalPacks(t *testing.T) {
	tests := []struct {
		name        string
		orderAmount int
		packSizes   []int
		wantItems   int
		wantPacks   int
		wantMap     map[int]int
		wantErr     bool
	}{
		{
			name:        "Order 1 item",
			orderAmount: 1,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			wantItems:   250,
			wantPacks:   1,
			wantMap:     map[int]int{250: 1},
		},
		{
			name:        "Order 250 items",
			orderAmount: 250,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			wantItems:   250,
			wantPacks:   1,
			wantMap:     map[int]int{250: 1},
		},
		{
			name:        "Order 251 items",
			orderAmount: 251,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			wantItems:   500,
			wantPacks:   1,
			wantMap:     map[int]int{500: 1},
		},
		{
			name:        "Order 501 items",
			orderAmount: 501,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			wantItems:   750,
			wantPacks:   2,
			wantMap:     map[int]int{250: 1, 500: 1},
		},
		{
			name:        "Order 12001 items",
			orderAmount: 12001,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			wantItems:   12250,
			wantPacks:   4,
			wantMap:     map[int]int{250: 1, 2000: 1, 5000: 2},
		},
		{
			name:        "500000 with [23, 31, 53]",
			orderAmount: 500000,
			packSizes:   []int{23, 31, 53},
			wantItems:   500000,
			wantPacks:   9438,
			wantMap:     map[int]int{23: 2, 31: 7, 53: 9429},
		},
		{
			name:        "Zero order",
			orderAmount: 0,
			packSizes:   []int{250, 500, 1000},
			wantItems:   0,
			wantPacks:   0,
			wantMap:     map[int]int{},
		},
		{
			name:        "Single pack size",
			orderAmount: 100,
			packSizes:   []int{50},
			wantItems:   100,
			wantPacks:   2,
			wantMap:     map[int]int{50: 2},
		},
		{
			name:        "Exact match with largest pack",
			orderAmount: 5000,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
			wantItems:   5000,
			wantPacks:   1,
			wantMap:     map[int]int{5000: 1},
		},
		{
			name:        "Unsorted pack sizes",
			orderAmount: 251,
			packSizes:   []int{500, 250},
			wantItems:   500,
			wantPacks:   1,
			wantMap:     map[int]int{500: 1},
		},
		{
			name:        "Negative order amount",
			orderAmount: -1,
			packSizes:   []int{250, 500},
			wantErr:     true,
		},
		{
			name:        "Empty pack sizes",
			orderAmount: 100,
			packSizes:   []int{},
			wantErr:     true,
		},
		{
			name:        "All sizes zero or negative",
			orderAmount: 100,
			packSizes:   []int{0, -5, -10},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CalculateOptimalPacks(tt.orderAmount, tt.packSizes)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result.TotalItems != tt.wantItems {
				t.Errorf("TotalItems = %v, want %v", result.TotalItems, tt.wantItems)
			}

			if result.TotalPacks != tt.wantPacks {
				t.Errorf("TotalPacks = %v, want %v", result.TotalPacks, tt.wantPacks)
			}

			if !maps.Equal(result.Packs, tt.wantMap) {
				t.Errorf("Packs = %v, want %v", result.Packs, tt.wantMap)
			}
		})
	}
}

func TestCalculateOptimalPacksLargeOrders(t *testing.T) {
	tests := []struct {
		name        string
		orderAmount int
		packSizes   []int
	}{
		{
			name:        "100000 items",
			orderAmount: 100000,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
		},
		{
			name:        "250000 items",
			orderAmount: 250000,
			packSizes:   []int{250, 500, 1000, 2000, 5000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CalculateOptimalPacks(tt.orderAmount, tt.packSizes)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result.TotalItems < tt.orderAmount {
				t.Errorf("TotalItems %v is less than orderAmount %v", result.TotalItems, tt.orderAmount)
			}

			totalFromPacks := 0
			packCount := 0
			for size, count := range result.Packs {
				totalFromPacks += size * count
				packCount += count
			}

			if totalFromPacks != result.TotalItems {
				t.Errorf("Pack breakdown doesn't match total: %v != %v", totalFromPacks, result.TotalItems)
			}

			if packCount != result.TotalPacks {
				t.Errorf("Pack count doesn't match: %v != %v", packCount, result.TotalPacks)
			}
		})
	}
}

func BenchmarkCalculateOptimalPacks(b *testing.B) {
	packSizes := []int{250, 500, 1000, 2000, 5000}

	b.Run("251", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = CalculateOptimalPacks(251, packSizes)
		}
	})

	b.Run("12001", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = CalculateOptimalPacks(12001, packSizes)
		}
	})

	b.Run("100000", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = CalculateOptimalPacks(100000, packSizes)
		}
	})
}

