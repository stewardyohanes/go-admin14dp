package dashboard

import (
	"context"
	"fmt"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/repositories"
	"go-admin14dp/internal/domain/services"
	"sort"
)

type GetReceivablesUseCase interface {
	Execute(ctx context.Context, req dto.GetReceivablesRequest) (*dto.PaginatedResponse[dto.ReceivableDTO], error)
}

type getReceivablesUseCase struct {
	memberRepo 		repositories.MemberRepository
	calculationSvc 	services.CalculationService
}

func NewGetReceivablesUseCase(memberRepo repositories.MemberRepository, calculationSvc services.CalculationService) GetReceivablesUseCase {
	return &getReceivablesUseCase{
		memberRepo: memberRepo,
		calculationSvc: calculationSvc,
	}
}

func (uc *getReceivablesUseCase) Execute(ctx context.Context, req dto.GetReceivablesRequest) (*dto.PaginatedResponse[dto.ReceivableDTO], error) {
	// Get all students
	students, err := uc.memberRepo.GetByRole(ctx, "STUDENT")
	if err != nil {
		return nil, err
	}

	var receivables []dto.ReceivableDTO
	for _, student := range students {
		balance, err := uc.calculationSvc.CalculateFinancialBalance(ctx, student.ID)
		if err != nil {
			continue
		}

		// Only include if balance is negative (receivable)
		if balance < 0 {
			receivables = append(receivables, dto.ReceivableDTO{
				ID: 			uint(student.ID),
				MemberName: 	student.GetFullName(),
				Balance: 		float64(balance),
				Type: 			"Training Balance",
                Link:       	fmt.Sprintf("/transaction?id=%d", student.ID),
			})
		}
	}

	// Sort by balance (most negative first)
	sort.Slice(receivables, func(i, j int) bool {
		return receivables[i].Balance < receivables[j].Balance
	})

	total := int64(len(receivables))

	// Apply pagination
	start := req.Offset
	end := req.Offset + req.Limit
	if start > len(receivables) {
		receivables = []dto.ReceivableDTO{}
	} else {
		if end > len(receivables) {
			end = len(receivables)
		}
		receivables = receivables[start:end]
	}

    return &dto.PaginatedResponse[dto.ReceivableDTO]{
        Data:        receivables,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}