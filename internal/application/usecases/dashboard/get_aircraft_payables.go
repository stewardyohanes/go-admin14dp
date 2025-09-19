package dashboard

import (
	"context"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/services"
)

type GetAircraftPayablesUseCase interface {
	Execute(ctx context.Context, req dto.GetAircraftPayablesRequest) (*dto.PaginatedResponse[dto.PayableDTO], error)
}

type getAircraftPayablesUseCase struct {
	calculationSvc services.CalculationService
}

func NewGetAircraftPayablesUseCase(calculationSvc services.CalculationService) GetAircraftPayablesUseCase {
	return &getAircraftPayablesUseCase{
		calculationSvc: calculationSvc,
	}
}

func (uc *getAircraftPayablesUseCase) Execute(ctx context.Context, req dto.GetAircraftPayablesRequest) (*dto.PaginatedResponse[dto.PayableDTO], error) {
	// Implementation for aircraft payables
    return &dto.PaginatedResponse[dto.PayableDTO]{
        Data:        []dto.PayableDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}