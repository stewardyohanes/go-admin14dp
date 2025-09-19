package repositories

import (
	"context"
	"go-admin14dp/internal/domain/entities"
)

type TrainingRepository interface {
	GetByID(ctx context.Context, id entities.TrainingID) (*entities.Training, error)
	GetAll(ctx context.Context, filter TrainingFilter) ([]*entities.Training, error)
	Create(ctx context.Context, training *entities.Training) error
	Update(ctx context.Context, training *entities.Training) error
	Delete(ctx context.Context, id entities.TrainingID) error
}

type MemberTrainingRepository interface {
	GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.MemberTraining, error)
	GetByTrainingID(ctx context.Context, trainingID entities.TrainingID) ([]*entities.MemberTraining, error)
	Create(ctx context.Context, memberTraining *entities.MemberTraining) error
	Update(ctx context.Context, memberTraining *entities.MemberTraining) error
	CalculateProgress(ctx context.Context, memberID entities.MemberID, trainingID entities.TrainingID) (*entities.TrainingProgress, error)
}

type TrainingFilter struct {
	IsActive *bool
	Search 	 *string
	Limit 	 int
	Offset 	 int
}