package service

import (
	"errors"
	"re-partners/internal/domain"
	"re-partners/internal/model"
)

type packSizer interface {
	GetActiveSizes() ([]int, error)
}

type CalculatorService struct {
	packs packSizer
}

func NewCalculatorService(packs packSizer) *CalculatorService {
	return &CalculatorService{packs: packs}
}

func (s *CalculatorService) Calculate(orderAmount int, customSizes []int) (*model.CalculationResult, error) {
	var packSizes []int

	if len(customSizes) > 0 {
		for _, size := range customSizes {
			if size <= 0 {
				return nil, errors.New("all pack sizes must be positive")
			}
		}
		packSizes = customSizes
	} else {
		var err error
		packSizes, err = s.packs.GetActiveSizes()
		if err != nil {
			return nil, err
		}

		if len(packSizes) == 0 {
			return nil, ErrNoPackSizes
		}
	}

	solution, err := domain.CalculateOptimalPacks(orderAmount, packSizes)
	if err != nil {
		return nil, err
	}

	return &model.CalculationResult{
		OrderAmount: orderAmount,
		TotalItems:  solution.TotalItems,
		TotalPacks:  solution.TotalPacks,
		Packs:       solution.Packs,
	}, nil
}
