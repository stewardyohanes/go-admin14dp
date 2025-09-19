package dashboard

import (
	"context"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/services"
)

type GetStudentBalanceUseCase interface {
	Execute(ctx context.Context, req dto.GetStudentBalanceRequest) (interface{}, error)
}

type getStudentBalanceUseCase struct {
    calculationSvc services.CalculationService
}

func NewGetStudentBalanceUseCase(calculationSvc services.CalculationService) GetStudentBalanceUseCase {
    return &getStudentBalanceUseCase{
		calculationSvc: calculationSvc,
	}
}

func (uc *getStudentBalanceUseCase) Execute(ctx context.Context, req dto.GetStudentBalanceRequest) (interface{}, error) {
	balance, err := uc.calculationSvc.CalculateFinancialBalance(ctx, entities.MemberID(req.MemberID))
    if err != nil {
        return nil, err
    }

    return map[string]interface{}{
        "member_id": req.MemberID,
        "balance":   float64(balance),
    }, nil
}
