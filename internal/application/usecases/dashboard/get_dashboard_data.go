package dashboard

import (
	"context"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/repositories"
)

type GetDashboardDataUseCase interface {
	Execute(ctx context.Context) (*dto.DashboardResponse, error)
}

type getDashboardDataUseCase struct {
	trainingRepo repositories.TrainingRepository
}

func NewGetDashboardDataUseCase(trainingRepo repositories.TrainingRepository) GetDashboardDataUseCase {
	return &getDashboardDataUseCase{
		trainingRepo: trainingRepo,
	}
}

func (uc *getDashboardDataUseCase) Execute(ctx context.Context) (*dto.DashboardResponse, error) {
	trainings, err := uc.trainingRepo.GetAll(ctx, repositories.TrainingFilter{
		IsActive: &[]bool{true}[0],
	})
	if err != nil {
		return nil, err
	}

	trainingDTOs := make([]dto.TrainingDTO, len(trainings))
	for i, training := range trainings {
		trainingDTOs[i] = dto.TrainingDTO{
			ID: 			uint(training.ID),
			Name: 			training.Name,
			Title: 			training.Title,
			Description: 	training.Description,
			IsActive: 		training.IsActive,
		}
	}

	return &dto.DashboardResponse{
		Trainings: trainingDTOs,
	}, nil
}