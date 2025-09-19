package dashboard

import (
	"context"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
	"time"
)

type GetTodaysTrainingsUseCase interface {
	Execute(ctx context.Context, req dto.GetTodaysTrainingsRequest) (*dto.PaginatedResponse[dto.ScheduleDTO], error)
}

type getTodaysTrainingsUseCase struct {
	scheduleRepo repositories.ScheduleRepository
}

func NewGetTodaysTrainingsUseCase(scheduleRepo repositories.ScheduleRepository) GetTodaysTrainingsUseCase {
	return &getTodaysTrainingsUseCase{
		scheduleRepo: scheduleRepo,
	}
}

func (uc *getTodaysTrainingsUseCase) Execute(ctx context.Context, req dto.GetTodaysTrainingsRequest) (*dto.PaginatedResponse[dto.ScheduleDTO], error) {
	today := time.Now()
	startOfDay := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	filter := repositories.ScheduleFilter{
		Status : 	&[]string{"SCHEDULED"}[0],
		DateFrom: 	&startOfDay,
		DateTo: 	&endOfDay,
		Limit: 		req.Limit,
		Offset: 	req.Offset,
	}

	schedules, err := uc.scheduleRepo.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	total, err := uc.scheduleRepo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	scheduleDTOs := make([]dto.ScheduleDTO, len(schedules))
	for i, schedule := range schedules {
		scheduleDTOs[i] = dto.ScheduleDTO{
			ID: 			uint(schedule.ID),
			Title: 			schedule.Title,
			FlightDate: 	schedule.FlightDate,
			Status: 		string(schedule.Status),
			MemberName: 	schedule.Member.GetFullName(),
			InstructorName: getInstructorName(schedule.Instructor),
		}
	}

	return &dto.PaginatedResponse[dto.ScheduleDTO]{
		Data: 			scheduleDTOs,
		Total: 			total,
		CurrentPage: 	(req.Offset / req.Limit) + 1,
		PerPage: 		req.Limit,
		LastPage: 		int((total + int64(req.Limit) - 1) / int64(req.Limit)),
	}, nil
}

func getInstructorName(instructor *entities.Member) string {
	if instructor == nil {
		return ""
	}
	return instructor.GetFullName()
}