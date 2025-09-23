package models

import (
	"gorm.io/gorm"
)

type Ownership struct {
    BaseModel
    Name        string    `json:"name"`
    Description string    `json:"description"`
    ContactInfo string    `json:"contact_info"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`

    // Custom field for balance calculation
    Balance float64 `json:"balance" gorm:"-"`

    // Relationships
    Aircraft []Aircraft `json:"aircraft" gorm:"foreignKey:OwnershipID"`
}

func (Ownership) TableName() string {
    return "ownerships"
}