package models

import (
	"go-admin14dp/config"
	"time"
)

type Receivable struct {
    BaseModel
    Name    string  `json:"name"`
    Type    string  `json:"type"`
    URL     string  `json:"url"`
    Balance float64 `json:"balance"`
    DataID  uint    `json:"data_id"`
}

func (Receivable) TableName() string {
    return "receivables"
}

func CreateReceivable(name, receivableType, url string, balance float64, dataID uint) error {
    var existingReceivable Receivable

    // Check if receivable already exists
    result := config.DB.Where("type = ? AND url = ? AND data_id = ?", receivableType, url, dataID).First(&existingReceivable)

    if result.Error == nil {
        // Update existing receivable
        existingReceivable.Balance = balance
        existingReceivable.UpdatedAt = time.Now()
        return config.DB.Save(&existingReceivable).Error
    } else {
        // Create new receivable
        newReceivable := Receivable{
            BaseModel: BaseModel{
                CreatedAt: time.Now(),
                UpdatedAt: time.Now(),
            },
            Name:    name,
            Type:    receivableType,
            URL:     url,
            Balance: balance,
            DataID:  dataID,
        }
        return config.DB.Create(&newReceivable).Error
    }
}