package models

import (
	"time"
)

type MemberTrainingPayment struct {
    BaseModel
    MemberTransactionID uint      `json:"member_transaction_id"`
    InvoiceDate         time.Time `json:"invoice_date"`
    PaymentDate         time.Time `json:"payment_date"`
    DueDate             time.Time `json:"due_date"`
    Amount              float64   `json:"amount"`
    Remarks             string    `json:"remarks"`
    BankID              *uint     `json:"bank_id"`
    Status              string    `json:"status"` // SUCCESS, PENDING, FAILED

    // Relationships
    Bank        *Bank             `json:"bank" gorm:"foreignKey:BankID"`
    Transaction MemberTransaction `json:"transaction" gorm:"foreignKey:MemberTransactionID"`
}

func (MemberTrainingPayment) TableName() string {
    return "member_training_payments"
}