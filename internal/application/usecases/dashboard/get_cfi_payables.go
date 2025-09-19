package dashboard

import (
	"context"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/repositories"
	"go-admin14dp/internal/domain/services"
	"sort"
)

type GetCFIPayablesUseCase interface {
	Execute(ctx context.Context, req dto.GetCFIPayablesRequest) (*dto.PaginatedResponse[dto.PayableDTO], error)
}

type getCFIPayablesUseCase struct {
	memberRepo 		repositories.MemberRepository
	calculationSvc 	services.CalculationService
}

func NewGetCFIPayablesUseCase(memberRepo repositories.MemberRepository, calculationSvc services.CalculationService) GetCFIPayablesUseCase {
	return &getCFIPayablesUseCase{
		memberRepo: 	memberRepo,
		calculationSvc: calculationSvc,
	}
}

func (uc *getCFIPayablesUseCase) Execute(ctx context.Context, req dto.GetCFIPayablesRequest) (*dto.PaginatedResponse[dto.PayableDTO], error) {
	// Get all instructors with specified role
	instructors, err := uc.memberRepo.GetByRole(ctx, req.Type)
	if err != nil {
		return nil, err
	}

	var payableDTOs []dto.PayableDTO
	for _, instructor := range instructors {
		balance, err := uc.calculationSvc.CalculateInstructorPayable(ctx, instructor.ID)
		if err != nil {
			continue
		}

		// Only include if balance is negative (payable)
		if balance < 0 {
			payableDTOs = append(payableDTOs, dto.PayableDTO{
				ID: 			uint(instructor.ID),
				Name: 			instructor.GetFullName(),
				Type: 			req.Type,
				Balance: 		float64(balance),
			})
		}
	}

	// Sort by balance (most negative first)
	sort.Slice(payableDTOs, func(i, j int) bool {
		return payableDTOs[i].Balance < payableDTOs[j].Balance
	})

	total := int64(len(payableDTOs))

	// Apply pagination
    start := req.Offset
    end := req.Offset + req.Limit
    if start > len(payableDTOs) {
        payableDTOs = []dto.PayableDTO{}
    } else {
        if end > len(payableDTOs) {
            end = len(payableDTOs)
        }
        payableDTOs = payableDTOs[start:end]
    }

    return &dto.PaginatedResponse[dto.PayableDTO]{
        Data:        payableDTOs,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}