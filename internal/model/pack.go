package model

import (
	"time"
)

type PackSize struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Size      int       `gorm:"uniqueIndex;not null" json:"size"`
	IsActive  bool      `gorm:"default:true" json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (PackSize) TableName() string {
	return "pack_sizes"
}
