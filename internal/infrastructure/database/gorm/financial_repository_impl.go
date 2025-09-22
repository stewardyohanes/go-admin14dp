package gorm

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
	"time"

	"gorm.io/gorm"
)

type financialRepositoryImpl struct {
	db *gorm.DB
}

func NewFinancialRepository(db *gorm.DB) repositories.FinancialRepository {
	return &financialRepositoryImpl{db: db}
}

func (r *financialRepositoryImpl) GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.Financial, error) {
    var dbFinancials []DBFinancial
    err := r.db.WithContext(ctx).Where("member_id = ?", uint(memberID)).Find(&dbFinancials).Error
    if err != nil {
        return nil, err
    }

    financials := make([]*entities.Financial, len(dbFinancials))
    for i, dbFinancial := range dbFinancials {
        financials[i] = r.toDomainEntity(&dbFinancial)
    }

    return financials, nil
}

func (r *financialRepositoryImpl) GetReceivables(ctx context.Context, filter repositories.FinancialFilter) ([]*entities.Financial, error) {
    query := r.db.WithContext(ctx).Model(&DBFinancial{}).Where("type = ?", "RECEIVABLE")

    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }

    if filter.MemberID != nil {
        query = query.Where("member_id = ?", uint(*filter.MemberID))
    }

    if filter.IsOverdue != nil && *filter.IsOverdue {
        query = query.Where("due_date < ? AND status = ?", time.Now(), "PENDING")
    }

    if filter.Limit > 0 {
        query = query.Limit(filter.Limit)
    }

    if filter.Offset > 0 {
        query = query.Offset(filter.Offset)
    }

    var dbFinancials []DBFinancial
    err := query.Find(&dbFinancials).Error
    if err != nil {
        return nil, err
    }

    financials := make([]*entities.Financial, len(dbFinancials))
    for i, dbFinancial := range dbFinancials {
        financials[i] = r.toDomainEntity(&dbFinancial)
    }

    return financials, nil
}

func (r *financialRepositoryImpl) GetPayables(ctx context.Context, filter repositories.FinancialFilter) ([]*entities.Financial, error) {
    query := r.db.WithContext(ctx).Model(&DBFinancial{}).Where("type = ?", "PAYABLE")

    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }

    if filter.MemberID != nil {
        query = query.Where("member_id = ?", uint(*filter.MemberID))
    }

    if filter.Limit > 0 {
        query = query.Limit(filter.Limit)
    }

    if filter.Offset > 0 {
        query = query.Offset(filter.Offset)
    }

    var dbFinancials []DBFinancial
    err := query.Find(&dbFinancials).Error
    if err != nil {
        return nil, err
    }

    financials := make([]*entities.Financial, len(dbFinancials))
    for i, dbFinancial := range dbFinancials {
        financials[i] = r.toDomainEntity(&dbFinancial)
    }

    return financials, nil
}

func (r *financialRepositoryImpl) Create(ctx context.Context, financial *entities.Financial) error {
    dbFinancial := r.toDBModel(financial)
    return r.db.WithContext(ctx).Create(dbFinancial).Error
}

func (r *financialRepositoryImpl) Update(ctx context.Context, financial *entities.Financial) error {
    dbFinancial := r.toDBModel(financial)
    return r.db.WithContext(ctx).Save(dbFinancial).Error
}

func (r *financialRepositoryImpl) GetDailyReceipt(ctx context.Context, startDate, endDate time.Time) (entities.Money, error) {
    var total float64
    err := r.db.WithContext(ctx).
        Model(&DBFinancial{}).
        Select("SUM(amount)").
        Where("type = ? AND status = ? AND paid_date BETWEEN ? AND ?", "RECEIVABLE", "PAID", startDate, endDate).
        Scan(&total).Error

    return entities.Money(total), err
}

// Database model for Financial
type DBFinancial struct {
    ID       uint       `gorm:"primaryKey"`
    MemberID uint       `gorm:"column:member_id"`
    Type     string     `gorm:"column:type"`
    Amount   float64    `gorm:"column:amount"`
    Balance  float64    `gorm:"column:balance"`
    Status   string     `gorm:"column:status"`
    DueDate  *time.Time `gorm:"column:due_date"`
    PaidDate *time.Time `gorm:"column:paid_date"`
}

func (DBFinancial) TableName() string {
    return "financials"
}

// Mapping functions for Financial
func (r *financialRepositoryImpl) toDomainEntity(dbFinancial *DBFinancial) *entities.Financial {
    return &entities.Financial{
        ID:       dbFinancial.ID,
        MemberID: entities.MemberID(dbFinancial.MemberID),
        Type:     entities.FinancialType(dbFinancial.Type),
        Amount:   entities.Money(dbFinancial.Amount),
        Balance:  entities.Money(dbFinancial.Balance),
        Status:   entities.FinancialStatus(dbFinancial.Status),
        DueDate:  dbFinancial.DueDate,
        PaidDate: dbFinancial.PaidDate,
    }
}

func (r *financialRepositoryImpl) toDBModel(financial *entities.Financial) *DBFinancial {
    return &DBFinancial{
        ID:       financial.ID,
        MemberID: uint(financial.MemberID),
        Type:     string(financial.Type),
        Amount:   float64(financial.Amount),
        Balance:  float64(financial.Balance),
        Status:   string(financial.Status),
        DueDate:  financial.DueDate,
        PaidDate: financial.PaidDate,
    }
}