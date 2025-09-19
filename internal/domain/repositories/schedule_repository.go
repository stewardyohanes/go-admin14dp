package repositories

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"time"
)

type ScheduleRepository interface {
	GetAll(ctx context.Context, filter ScheduleFilter) ([]*entities.Schedule, error)
	GetByID(ctx context.Context, id uint) (*entities.Schedule, error)
	Create(ctx context.Context, schedule *entities.Schedule) error
	Update(ctx context.Context, schedule *entities.Schedule) error
	Delete(ctx context.Context, id uint) error
	Count(ctx context.Context, filter ScheduleFilter) (int64, error)
}

type ScheduleFilter struct {
	Status 			*string
	FlightType 		*string
	MemberID 		*entities.MemberID
	DateFrom 		*time.Time
	DateTo 			*time.Time
	Limit 			int
	Offset 			int
}