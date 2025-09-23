package models

import (
	"go-admin14dp/config"
	"time"
)

type Payable struct {
    BaseModel
    Name    string  `json:"name"`
    Type    string  `json:"type"`
    Balance float64 `json:"balance"`
    DataID  uint    `json:"data_id"`
}

func (Payable) TableName() string {
    return "payables"
}

func CreatePayable(data map[string]interface{}) error {
    payable := Payable{
        BaseModel: BaseModel{
            CreatedAt: time.Now(),
            UpdatedAt: time.Now(),
        },
        Name:    data["name"].(string),
        Type:    data["type"].(string),
        Balance: data["balance"].(float64),
        DataID:  data["data_id"].(uint),
    }
    return config.DB.Create(&payable).Error
}