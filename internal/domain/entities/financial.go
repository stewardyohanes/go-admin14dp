package entities

import (
	"errors"
	"fmt"
	"time"
)

type Financial struct {
	ID       uint
	MemberID MemberID
	Type     FinancialType
	Amount   Money
	Balance  Money
	Status   FinancialStatus
	DueDate  *time.Time
	PaidDate *time.Time
}

type Money float64
type FinancialType string
type FinancialStatus string

const (
	FinancialTypeReceivable FinancialType = "RECEIVABLE"
	FinancialTypePayable FinancialType = "PAYABLE"
)

const (
	FinancialStatusPending FinancialStatus = "PENDING"
	FinancialStatusPaid FinancialStatus = "PAID"
	FinancialStatusOverdue FinancialStatus = "OVERDUE"
	FinancialStatusCancelled FinancialStatus = "CANCELLED"
)

// Domain methods
func (f *Financial) IsOverdue() bool {
	if f.DueDate == nil {
		return false
	}

	return time.Now().After(*f.DueDate) && f.Status == FinancialStatusPending
}

func (f *Financial) MarkAsPaid() error {
	if f.Status == FinancialStatusPaid {
		return errors.New("already Paid")
	}
	if f.Status == FinancialStatusCancelled {
        return errors.New("cannot pay cancelled financial record")
	}

	f.Status = FinancialStatusPaid
	now := time.Now()
	f.PaidDate = &now
	f.Balance = 0
	return nil
}

func (m Money) ToString() string {
	return fmt.Sprintf("%.2f", float64(m))
}

func (m Money) IsNegative() bool {
	return m < 0
}