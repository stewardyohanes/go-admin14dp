package repositories

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"time"
)

type FinancialRepository interface {
	GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.Financial, error)
	GetReceivables(ctx context.Context, filter FinancialFilter) ([]*entities.Financial, error)
	GetPayables(ctx context.Context, filter FinancialFilter) ([]*entities.Financial, error)
	Create(ctx context.Context, financial *entities.Financial) error
	Update(ctx context.Context, financial *entities.Financial) error    
	GetDailyReceipt(ctx context.Context, startDate, endDate time.Time) (entities.Money, error)
}

type FinancialFilter struct {
	Type 		*entities.FinancialType
	Status 		*entities.FinancialStatus
	MemberID 	*entities.MemberID
	IsOverdue 	*bool
	Limit 		int
	Offset 		int
}