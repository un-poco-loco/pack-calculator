package service

import (
	"errors"
	"re-partners/internal/repository"
)

type PackService struct {
	repo repository.PackRepository
}

func NewPackService(repo repository.PackRepository) *PackService {
	return &PackService{repo: repo}
}

func (s *PackService) GetActiveSizes() ([]int, error) {
	packs, err := s.repo.GetAllActive()
	if err != nil {
		return nil, err
	}

	sizes := make([]int, len(packs))
	for i, pack := range packs {
		sizes[i] = pack.Size
	}

	return sizes, nil
}

func (s *PackService) AddSize(size int) error {
	if size <= 0 {
		return errors.New("pack size must be positive")
	}
	return s.repo.Create(size)
}

func (s *PackService) RemoveSize(size int) error {
	return s.repo.Delete(size)
}

func (s *PackService) UpdateAllSizes(sizes []int) error {
	if len(sizes) == 0 {
		return errors.New("at least one pack size is required")
	}

	for _, size := range sizes {
		if size <= 0 {
			return errors.New("all pack sizes must be positive")
		}
	}

	return s.repo.UpdateAll(sizes)
}

func (s *PackService) ResetToDefaults() error {
	return s.repo.ResetToDefaults()
}
