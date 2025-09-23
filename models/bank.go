package models

import (
	"gorm.io/gorm"
)

type Bank struct {
    BaseModel
    AccountNumber string `json:"account_number"`
    AccountName   string `json:"account_name"`
    BankName      string `json:"bank_name"`
    CompanyCode   string `json:"company_code"`
    Status        string `json:"status"`
    Type          string `json:"type"`
    DeletedAt     gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

func (Bank) TableName() string {
    return "banks"
}