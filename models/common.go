package models

import (
	"time"

	"gorm.io/gorm"
)

// Common fields for all models
type BaseModel struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type SoftDeleteModel struct {
    BaseModel
    DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// IsDeleted model for soft delete tracking
type IsDeleted struct {
    ID          uint      `json:"id" gorm:"primaryKey"`
    DataID      uint      `json:"data_id"`
    Key         string    `json:"key"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

func (IsDeleted) TableName() string {
    return "is_deleted"
}

// Archived model for archiving records
type Archived struct {
    ID          uint      `json:"id" gorm:"primaryKey"`
    DataID      uint      `json:"data_id"`
    Key         string    `json:"key"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

func (Archived) TableName() string {
    return "archived"
}