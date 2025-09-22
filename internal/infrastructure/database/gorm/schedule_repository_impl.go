package gorm

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
	"time"

	"gorm.io/gorm"
)

type scheduleRepositoryImpl struct {
	db *gorm.DB
}

func NewScheduleRepository(db *gorm.DB) repositories.ScheduleRepository {
	return &scheduleRepositoryImpl{db: db}
}

func (r *scheduleRepositoryImpl) GetAll(ctx context.Context, filter repositories.ScheduleFilter) ([]*entities.Schedule, error) {
    query := r.db.WithContext(ctx).
        Preload("Member").
        Preload("Instructor")

    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }

    if filter.FlightType != nil {
        query = query.Where("flight_type = ?", *filter.FlightType)
    }

    if filter.MemberID != nil {
        query = query.Where("member_id = ?", uint(*filter.MemberID))
    }

    if filter.DateFrom != nil {
        query = query.Where("flight_date >= ?", filter.DateFrom.Unix())
    }

    if filter.DateTo != nil {
        query = query.Where("flight_date <= ?", filter.DateTo.Unix())
    }

    if filter.Limit > 0 {
        query = query.Limit(filter.Limit)
    }

    if filter.Offset > 0 {
        query = query.Offset(filter.Offset)
    }

    var dbSchedules []DBSchedule
    err := query.Find(&dbSchedules).Error
    if err != nil {
        return nil, err
    }

    schedules := make([]*entities.Schedule, len(dbSchedules))
    for i, dbSchedule := range dbSchedules {
        schedules[i] = r.toDomainEntity(&dbSchedule)
    }

    return schedules, nil
}

func (r *scheduleRepositoryImpl) GetByID(ctx context.Context, id uint) (*entities.Schedule, error) {
    var dbSchedule DBSchedule
    err := r.db.WithContext(ctx).
        Preload("Member").
        Preload("Instructor").
        First(&dbSchedule, id).Error

    if err != nil {
        return nil, err
    }

    return r.toDomainEntity(&dbSchedule), nil
}

func (r *scheduleRepositoryImpl) Create(ctx context.Context, schedule *entities.Schedule) error {
    dbSchedule := r.toDBModel(schedule)
    return r.db.WithContext(ctx).Create(dbSchedule).Error
}

func (r *scheduleRepositoryImpl) Update(ctx context.Context, schedule *entities.Schedule) error {
    dbSchedule := r.toDBModel(schedule)
    return r.db.WithContext(ctx).Save(dbSchedule).Error
}

func (r *scheduleRepositoryImpl) Delete(ctx context.Context, id uint) error {
    return r.db.WithContext(ctx).Delete(&DBSchedule{}, id).Error
}

func (r *scheduleRepositoryImpl) Count(ctx context.Context, filter repositories.ScheduleFilter) (int64, error) {
    query := r.db.WithContext(ctx).Model(&DBSchedule{})

    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }

    if filter.FlightType != nil {
        query = query.Where("flight_type = ?", *filter.FlightType)
    }

    if filter.MemberID != nil {
        query = query.Where("member_id = ?", uint(*filter.MemberID))
    }

    if filter.DateFrom != nil {
        query = query.Where("flight_date >= ?", filter.DateFrom.Unix())
    }

    if filter.DateTo != nil {
        query = query.Where("flight_date <= ?", filter.DateTo.Unix())
    }

    var count int64
    err := query.Count(&count).Error
    return count, err
}

// Database model for Schedule
type DBSchedule struct {
    ID           uint      `gorm:"primaryKey"`
    Title        string    `gorm:"column:title"`
    FlightDate   *int64    `gorm:"column:flight_date"`
    Status       string    `gorm:"column:status"`
    FlightType   string    `gorm:"column:flight_type"`
    MemberID     uint      `gorm:"column:member_id"`
    InstructorID *uint     `gorm:"column:instructor_id"`
    Member       DBMember  `gorm:"foreignKey:MemberID"`
    Instructor   *DBMember `gorm:"foreignKey:InstructorID"`
    CreatedAt    time.Time `gorm:"column:created_at"`
    UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (DBSchedule) TableName() string {
    return "schedules"
}

// Mapping functions for Schedule
func (r *scheduleRepositoryImpl) toDomainEntity(dbSchedule *DBSchedule) *entities.Schedule {
    schedule := &entities.Schedule{
        ID:         dbSchedule.ID,
        Title:      dbSchedule.Title,
        FlightDate: dbSchedule.FlightDate,
        Status:     entities.ScheduleStatus(dbSchedule.Status),
        FlightType: entities.FlightType(dbSchedule.FlightType),
        MemberID:   entities.MemberID(dbSchedule.MemberID),
        CreatedAt:  dbSchedule.CreatedAt,
        UpdatedAt:  dbSchedule.UpdatedAt,
    }

    if dbSchedule.InstructorID != nil {
        instructorID := entities.MemberID(*dbSchedule.InstructorID)
        schedule.InstructorID = &instructorID
    }

    // Convert DBMember to entities.Member
    if dbSchedule.Member.ID > 0 {
        schedule.Member = &entities.Member{
            ID:        entities.MemberID(dbSchedule.Member.ID),
            FirstName: dbSchedule.Member.FirstName,
            LastName:  dbSchedule.Member.LastName,
            Nickname:  dbSchedule.Member.Nickname,
            Email:     entities.Email(dbSchedule.Member.Email),
        }
    }

    if dbSchedule.Instructor != nil && dbSchedule.Instructor.ID > 0 {
        schedule.Instructor = &entities.Member{
            ID:        entities.MemberID(dbSchedule.Instructor.ID),
            FirstName: dbSchedule.Instructor.FirstName,
            LastName:  dbSchedule.Instructor.LastName,
            Nickname:  dbSchedule.Instructor.Nickname,
            Email:     entities.Email(dbSchedule.Instructor.Email),
        }
    }

    return schedule
}

func (r *scheduleRepositoryImpl) toDBModel(schedule *entities.Schedule) *DBSchedule {
    dbSchedule := &DBSchedule{
        ID:         schedule.ID,
        Title:      schedule.Title,
        FlightDate: schedule.FlightDate,
        Status:     string(schedule.Status),
        FlightType: string(schedule.FlightType),
        MemberID:   uint(schedule.MemberID),
        CreatedAt:  schedule.CreatedAt,
        UpdatedAt:  schedule.UpdatedAt,
    }

    if schedule.InstructorID != nil {
        instructorID := uint(*schedule.InstructorID)
        dbSchedule.InstructorID = &instructorID
    }

    return dbSchedule
}