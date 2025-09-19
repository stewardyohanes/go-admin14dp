package dashboard

import (
	"context"
	"fmt"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/repositories"
	"go-admin14dp/internal/domain/services"
)

type GetProgressUseCase interface {
	Execute(ctx context.Context, req dto.GetProgressRequest) (*dto.PaginatedResponse[dto.ProgressDTO], error)
}

type getProgressUseCase struct {
	memberRepo 		repositories.MemberRepository
	calculationSvc 	services.CalculationService
}

func NewGetProgressUseCase(memberRepo repositories.MemberRepository, calculationSvc services.CalculationService) GetProgressUseCase {
	return &getProgressUseCase{
		memberRepo: 	memberRepo,
		calculationSvc: calculationSvc,
	}
}

func (uc *getProgressUseCase) Execute(ctx context.Context, req dto.GetProgressRequest) (*dto.PaginatedResponse[dto.ProgressDTO], error) {
	// Get all students
	filter := repositories.MemberFilter{
		Role: &[]string{"STUDENT"}[0],
	}

	if req.Search != "" {
		filter.SearchName = &req.Search
	}

	students, err := uc.memberRepo.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	var progressDTOs []dto.ProgressDTO
	for _, student := range students {
		// Get student training progress (simplified)
        progressDTOs = append(progressDTOs, dto.ProgressDTO{
            ID:           uint(student.ID),
            MemberName:   student.GetFullName(),
            TrainingName: "Private Pilot", // Would come from actual training
            Start:        25.5,           // Would come from calculation service
            End:          40.0,           // Would come from training requirements
            DayStart:     8.0,            // Would come from calculation service
            DayEnd:       14.0,           // Would come from training requirements
            Link:         fmt.Sprintf("/transaction?id=%d", student.ID),
        })
	}

	total := int64(len(progressDTOs))

	// Apply pagination
    start := req.Offset
    end := req.Offset + req.Limit
    if start > len(progressDTOs) {
        progressDTOs = []dto.ProgressDTO{}
    } else {
        if end > len(progressDTOs) {
            end = len(progressDTOs)
        }
        progressDTOs = progressDTOs[start:end]
    }

    return &dto.PaginatedResponse[dto.ProgressDTO]{
        Data:        progressDTOs,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}