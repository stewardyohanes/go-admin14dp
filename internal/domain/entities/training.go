package entities

import (
	"errors"
	"time"
)

type Training struct {
	ID          TrainingID
	Name        string
	Title       *string
	Description *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TrainingID uint

type MemberTraining struct {
	ID 			uint
	MemberID 	MemberID
	TrainingID  TrainingID
	Status 		TrainingStatus
	StartDate 	time.Time
	EndDate 	*time.Time
	Progress 	TrainingProgress
}

type TrainingStatus string

const (
	TrainingStatusActive TrainingStatus = "ACTIVE"
	TrainingStatusCompleted TrainingStatus = "COMPLETED"
	TrainingStatusSuspended TrainingStatus = "SUSPENDED"
)

type TrainingProgress struct {
	HoursUsed 	float64
	HoursTotal 	float64
	DaysUsed 	float64
	DaysTotal 	float64
	PartsUsed 	float64
	PartsTotal 	float64
}

// Domain Method

func (tp *TrainingProgress) GetHoursPercentage() float64 {
	if tp.HoursTotal == 0 {
		return 0
	}

	return (tp.HoursUsed / tp.HoursTotal) * 100
}

func (tp *TrainingProgress) IsCompleted() bool {
	return tp.HoursUsed >= tp.HoursTotal && tp.DaysUsed >= tp.DaysTotal && tp.PartsUsed >= tp.PartsTotal
}

func (mt *MemberTraining) CanComplete() error {
	if !mt.Progress.IsCompleted() {
		return errors.New("training is not completed")
	}

	if mt.Status == TrainingStatusCompleted {
		return errors.New("training is already completed")
	}

	return nil
}

func (mt *MemberTraining) Complete() error {
	if err := mt.CanComplete(); err != nil {
		return err
	}

	mt.Status = TrainingStatusCompleted
	now := time.Now()
	mt.EndDate = &now
	return nil
}