package gorm

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
	"time"

	"gorm.io/gorm"
)

type trainingRepositoryImpl struct {
	db *gorm.DB
}

func NewTrainingRepository(db *gorm.DB) repositories.TrainingRepository {
	return &trainingRepositoryImpl{db: db}
}

func (r *trainingRepositoryImpl) GetByID(ctx context.Context, id entities.TrainingID) (*entities.Training, error) {
    var dbTraining DBTraining
    err := r.db.WithContext(ctx).First(&dbTraining, uint(id)).Error
    if err != nil {
        return nil, err
    }
    return r.toDomainEntity(&dbTraining), nil
}

func (r *trainingRepositoryImpl) GetAll(ctx context.Context, filter repositories.TrainingFilter) ([]*entities.Training, error) {
    query := r.db.WithContext(ctx).Model(&DBTraining{})

    if filter.IsActive != nil {
        query = query.Where("is_active = ?", *filter.IsActive)
    }

    if filter.Search != nil {
        searchTerm := "%" + *filter.Search + "%"
        query = query.Where("name LIKE ? OR title LIKE ?", searchTerm, searchTerm)
    }

    if filter.Limit > 0 {
        query = query.Limit(filter.Limit)
    }

    if filter.Offset > 0 {
        query = query.Offset(filter.Offset)
    }

    var dbTrainings []DBTraining
    err := query.Find(&dbTrainings).Error
    if err != nil {
        return nil, err
    }

    trainings := make([]*entities.Training, len(dbTrainings))
    for i, dbTraining := range dbTrainings {
        trainings[i] = r.toDomainEntity(&dbTraining)
    }

    return trainings, nil
}

func (r *trainingRepositoryImpl) Create(ctx context.Context, training *entities.Training) error {
    dbTraining := r.toDBModel(training)
    return r.db.WithContext(ctx).Create(dbTraining).Error
}

func (r *trainingRepositoryImpl) Update(ctx context.Context, training *entities.Training) error {
    dbTraining := r.toDBModel(training)
    return r.db.WithContext(ctx).Save(dbTraining).Error
}

func (r *trainingRepositoryImpl) Delete(ctx context.Context, id entities.TrainingID) error {
    return r.db.WithContext(ctx).Delete(&DBTraining{}, uint(id)).Error
}


// Database models for Training
type DBTraining struct {
    ID          uint      `gorm:"primaryKey"`
    Name        string    `gorm:"column:name"`
    Title       *string   `gorm:"column:title"`
    Description *string   `gorm:"column:description"`
    IsActive    bool      `gorm:"column:is_active"`
    CreatedAt   time.Time `gorm:"column:created_at"`
    UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (DBTraining) TableName() string {
    return "trainings"
}

// Mapping functions for Training
func (r *trainingRepositoryImpl) toDomainEntity(dbTraining *DBTraining) *entities.Training {
    return &entities.Training{
        ID:          entities.TrainingID(dbTraining.ID),
        Name:        dbTraining.Name,
        Title:       dbTraining.Title,
        Description: dbTraining.Description,
        IsActive:    dbTraining.IsActive,
        CreatedAt:   dbTraining.CreatedAt,
        UpdatedAt:   dbTraining.UpdatedAt,
    }
}

func (r *trainingRepositoryImpl) toDBModel(training *entities.Training) *DBTraining {
    return &DBTraining{
        ID:          uint(training.ID),
        Name:        training.Name,
        Title:       training.Title,
        Description: training.Description,
        IsActive:    training.IsActive,
        CreatedAt:   training.CreatedAt,
        UpdatedAt:   training.UpdatedAt,
    }
}