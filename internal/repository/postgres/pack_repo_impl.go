package postgres

import (
	"errors"
	"re-partners/internal/model"
	"re-partners/internal/repository"

	"gorm.io/gorm"
)

var _ repository.PackRepository = (*PackRepositoryImpl)(nil)

type PackRepositoryImpl struct {
	db *gorm.DB
}

func NewPackRepository(db *gorm.DB) repository.PackRepository {
	return &PackRepositoryImpl{db: db}
}

func (r *PackRepositoryImpl) GetAllActive() ([]model.PackSize, error) {
	var packs []model.PackSize
	err := r.db.Where("is_active = ?", true).Order("size ASC").Find(&packs).Error
	return packs, err
}

func (r *PackRepositoryImpl) Create(size int) error {
	var existing model.PackSize
	err := r.db.Where("size = ?", size).First(&existing).Error

	if err == nil {
		if !existing.IsActive {
			existing.IsActive = true
			return r.db.Save(&existing).Error
		}
		return errors.New("pack size already exists")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	pack := model.PackSize{Size: size, IsActive: true}
	return r.db.Create(&pack).Error
}

func (r *PackRepositoryImpl) Delete(size int) error {
	result := r.db.Model(&model.PackSize{}).
		Where("size = ? AND is_active = ?", size, true).
		Update("is_active", false)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("pack size not found or already inactive")
	}

	return nil
}

func (r *PackRepositoryImpl) UpdateAll(sizes []int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.PackSize{}).Where("1 = 1").Update("is_active", false).Error; err != nil {
			return err
		}

		for _, size := range sizes {
			var existing model.PackSize
			err := tx.Where("size = ?", size).First(&existing).Error

			if err == nil {
				existing.IsActive = true
				if err := tx.Save(&existing).Error; err != nil {
					return err
				}
			} else if errors.Is(err, gorm.ErrRecordNotFound) {
				pack := model.PackSize{Size: size, IsActive: true}
				if err := tx.Create(&pack).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		return nil
	})
}

func (r *PackRepositoryImpl) ResetToDefaults() error {
	return r.UpdateAll([]int{250, 500, 1000, 2000, 5000})
}
