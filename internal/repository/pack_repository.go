package repository

import "re-partners/internal/model"

type PackRepository interface {
	GetAllActive() ([]model.PackSize, error)
	Create(size int) error
	Delete(size int) error
	UpdateAll(sizes []int) error
	ResetToDefaults() error
}
