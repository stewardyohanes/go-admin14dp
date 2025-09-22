package gorm

import (
	"context"
	"time"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
	"gorm.io/gorm"
)

type memberTrainingRepositoryImpl struct {
	db *gorm.DB
}

func NewMemberTrainingRepository(db *gorm.DB) repositories.MemberTrainingRepository {
	return &memberTrainingRepositoryImpl{
		db: db,
	}
}

func (r *memberTrainingRepositoryImpl) GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.MemberTraining, error) {
	var dbMemberTrainings []DBMemberTraining
	err := r.db.WithContext(ctx).Where("member_id = ?", memberID).Find(&dbMemberTrainings).Error
	if err != nil {
		return nil, err
	}

	result := make([]*entities.MemberTraining, len(dbMemberTrainings))
	for i, dbMemberTraining := range dbMemberTrainings {
		result[i] = dbMemberTraining.ToEntity()
	}

	return result, nil
}

func (r *memberTrainingRepositoryImpl) GetByTrainingID(ctx context.Context, trainingID entities.TrainingID) ([]*entities.MemberTraining, error) {
	var dbMemberTrainings []DBMemberTraining
	err := r.db.WithContext(ctx).Where("training_id = ?", trainingID).Find(&dbMemberTrainings).Error
	if err != nil {
		return nil, err
	}

	result := make([]*entities.MemberTraining, len(dbMemberTrainings))
	for i, dbMemberTraining := range dbMemberTrainings {
		result[i] = dbMemberTraining.ToEntity()
	}

	return result, nil
}

func (r *memberTrainingRepositoryImpl) Create(ctx context.Context, memberTraining *entities.MemberTraining) error {
	dbMemberTraining := NewDBMemberTrainingFromEntity(memberTraining)
	return r.db.WithContext(ctx).Create(dbMemberTraining).Error
}

func (r *memberTrainingRepositoryImpl) Update(ctx context.Context, memberTraining *entities.MemberTraining) error {
	dbMemberTraining := NewDBMemberTrainingFromEntity(memberTraining)
	return r.db.WithContext(ctx).Save(dbMemberTraining).Error
}

func (r *memberTrainingRepositoryImpl) CalculateProgress(ctx context.Context, memberID entities.MemberID, trainingID entities.TrainingID) (*entities.TrainingProgress, error) {
	var dbMemberTraining DBMemberTraining
	err := r.db.WithContext(ctx).Where("member_id = ? AND training_id = ?", memberID, trainingID).First(&dbMemberTraining).Error
	if err != nil {
		return nil, err
	}

	// Return the progress from the entity
	memberTraining := dbMemberTraining.ToEntity()
	return &memberTraining.Progress, nil
}

type DBMemberTraining struct {
	ID         uint                    `gorm:"primaryKey"`
	MemberID   entities.MemberID       `gorm:"not null"`
	TrainingID entities.TrainingID     `gorm:"not null"`
	Status     entities.TrainingStatus `gorm:"not null"`
	StartDate  int64                   `gorm:"not null"`
	EndDate    *int64                  `gorm:"default:null"`
	HoursUsed  float64                 `gorm:"default:0"`
	HoursTotal float64                 `gorm:"not null"`
	DaysUsed   float64                 `gorm:"default:0"`
	DaysTotal  float64                 `gorm:"not null"`
	PartsUsed  float64                 `gorm:"default:0"`
	PartsTotal float64                 `gorm:"not null"`
	CreatedAt  int64                   `gorm:"autoCreateTime"`
	UpdatedAt  int64                   `gorm:"autoUpdateTime"`
}

func (DBMemberTraining) TableName() string {
	return "member_trainings"
}

func (db *DBMemberTraining) ToEntity() *entities.MemberTraining {
	var endDate *time.Time
	if db.EndDate != nil {
		t := time.Unix(*db.EndDate, 0)
		endDate = &t
	}

	return &entities.MemberTraining{
		ID:         db.ID,
		MemberID:   db.MemberID,
		TrainingID: db.TrainingID,
		Status:     db.Status,
		StartDate:  time.Unix(db.StartDate, 0),
		EndDate:    endDate,
		Progress: entities.TrainingProgress{
			HoursUsed:  db.HoursUsed,
			HoursTotal: db.HoursTotal,
			DaysUsed:   db.DaysUsed,
			DaysTotal:  db.DaysTotal,
			PartsUsed:  db.PartsUsed,
			PartsTotal: db.PartsTotal,
		},
	}
}

func NewDBMemberTrainingFromEntity(mt *entities.MemberTraining) *DBMemberTraining {
	var endDate *int64
	if mt.EndDate != nil {
		timestamp := mt.EndDate.Unix()
		endDate = &timestamp
	}

	return &DBMemberTraining{
		ID:         mt.ID,
		MemberID:   mt.MemberID,
		TrainingID: mt.TrainingID,
		Status:     mt.Status,
		StartDate:  mt.StartDate.Unix(),
		EndDate:    endDate,
		HoursUsed:  mt.Progress.HoursUsed,
		HoursTotal: mt.Progress.HoursTotal,
		DaysUsed:   mt.Progress.DaysUsed,
		DaysTotal:  mt.Progress.DaysTotal,
		PartsUsed:  mt.Progress.PartsUsed,
		PartsTotal: mt.Progress.PartsTotal,
	}
}