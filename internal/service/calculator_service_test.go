package service

import (
	"errors"
	"testing"
)

type mockPacks struct {
	sizes []int
	err   error
}

func (m *mockPacks) GetActiveSizes() ([]int, error) {
	return m.sizes, m.err
}

func TestCalculatorService_NoPackSizes(t *testing.T) {
	svc := NewCalculatorService(&mockPacks{})

	_, err := svc.Calculate(251, nil)

	if !errors.Is(err, ErrNoPackSizes) {
		t.Errorf("expected ErrNoPackSizes, got: %v", err)
	}
}

func TestCalculatorService_DBError(t *testing.T) {
	dbErr := errors.New("connection refused")
	svc := NewCalculatorService(&mockPacks{err: dbErr})

	_, err := svc.Calculate(251, nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, ErrNoPackSizes) {
		t.Errorf("DB error should propagate, not become ErrNoPackSizes")
	}
}

func TestCalculatorService_CustomSizesSkipDB(t *testing.T) {
	svc := NewCalculatorService(&mockPacks{})

	result, err := svc.Calculate(251, []int{250, 500})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result == nil {
		t.Error("expected result, got nil")
	}
}

func TestCalculatorService_NegativeOrder(t *testing.T) {
	svc := NewCalculatorService(&mockPacks{sizes: []int{250, 500}})

	_, err := svc.Calculate(-1, nil)

	if err == nil {
		t.Fatal("expected error for negative amount")
	}
}
