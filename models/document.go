package models

import (
	"gorm.io/gorm"
)

type CheckDocument struct {
    BaseModel
    Title       string `json:"title"`
    Type        string `json:"type"`
    Description string `json:"description"`
    Order       int    `json:"order"`
    InTouch     bool   `json:"in_touch"`
    Time        int    `json:"time"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

func (CheckDocument) TableName() string {
    return "check_documents"
}