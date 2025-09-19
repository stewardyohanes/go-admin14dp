package dashboard

import (
	"context"
	"fmt"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/application/ports"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
	"go-admin14dp/internal/domain/services"
	"time"
)

type GetDailyReportUseCase interface {
	Execute(ctx context.Context, req dto.GetDailyReportRequest) (*dto.DailyReportResponse, error)
}

type getDailyReportUseCase struct {
	financialRepo 	repositories.FinancialRepository
	memberRepo 		repositories.MemberRepository
	scheduleRepo 	repositories.ScheduleRepository
	calculationSvc 	services.CalculationService
	cache 			ports.CachePort
}

func NewGetDailyReportUseCase(financialRepo repositories.FinancialRepository, memberRepo repositories.MemberRepository, scheduleRepo repositories.ScheduleRepository, calculationSvc services.CalculationService, cache ports.CachePort) GetDailyReportUseCase {
	return &getDailyReportUseCase{
		financialRepo: financialRepo,
		memberRepo: memberRepo,
		scheduleRepo: scheduleRepo,
		calculationSvc: calculationSvc,
		cache: cache,
	}
}

func (uc *getDailyReportUseCase) Execute(ctx context.Context, req dto.GetDailyReportRequest) (*dto.DailyReportResponse, error) {
	// Try cache first
    cacheKey := fmt.Sprintf("daily-report:%s:%s", req.StartDate, req.EndDate)

	var cachedReport dto.DailyReportResponse
	if err := uc.cache.Get(ctx, cacheKey, &cachedReport); err == nil {
		return &cachedReport, nil
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, err
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, err
	}

	// Get receipt
	receipt, err := uc.financialRepo.GetDailyReceipt(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Get new students count
	newStudents, err := uc.memberRepo.Count(ctx, repositories.MemberFilter{
		Role: 			&[]string{"STUDENT"}[0],
		CreatedFrom: 	&startDate,
		CreatedTo: 		&endDate,
	})
	if err != nil {
		return nil, err
	}
	
	// Get flight and ground schedules
	flightCount, err := uc.scheduleRepo.Count(ctx, repositories.ScheduleFilter{
		FlightType: &[]string{"FLIGHT"}[0],
		DateFrom: 	&startDate,
		DateTo: 	&endDate,
		Status: 	&[]string{"COMPLETED"}[0],
	})
	if err != nil {
		return nil, err
	}

	groundCount, err := uc.scheduleRepo.Count(ctx, repositories.ScheduleFilter{
		FlightType: &[]string{"GROUND"}[0],
		DateFrom: 	&startDate,
		DateTo: 	&endDate,
		Status: 	&[]string{"COMPLETED"}[0],
	})
	if err != nil {
		return nil, err
	}

	// Get instructor balances
	instructors, err := uc.getInstructorBalances(ctx, endDate)
	if err != nil {
		return nil, err
	}

	// Get student balances
	students, err := uc.getStudentBalances(ctx, endDate)
	if err != nil {
		return nil, err
	}

    report := &dto.DailyReportResponse{
        Receipt:    float64(receipt),
        Students:   int(newStudents),
        Flight:     int(flightCount),
        Ground:     int(groundCount),
        Instructor: instructors,
        Student:    students,
    }

	// Cache for 15 minutes
	if err := uc.cache.Set(ctx, cacheKey, report, 15*time.Minute); err != nil {
		return nil, err
	}

	return report, nil
}

func (uc *getDailyReportUseCase) getInstructorBalances(ctx context.Context, dateFilter time.Time) ([]dto.MemberBalanceDTO, error) {
	instructors, err := uc.memberRepo.GetByRole(ctx, "INSTRUCTOR")
	if err != nil {
		return nil, err
	}

	balances := make([]dto.MemberBalanceDTO, len(instructors))
	for i, instructor := range instructors {
		balance, err := uc.calculationSvc.CalculateInstructorPayable(ctx, instructor.ID)
		if err != nil {
			balance = 0
		}

		balances[i] = dto.MemberBalanceDTO{
			ID: 			uint(instructor.ID),
			Name: 			instructor.GetFullName(),
			Balance: 		float64(balance),
			Avatar: 		instructor.Avatar,
			Roles: 			getRoleNames(instructor.Roles),
		}
	}

	return balances, nil
}

func (uc *getDailyReportUseCase) getStudentBalances(ctx context.Context, dateFilter time.Time) ([]dto.MemberBalanceDTO, error) {
	students, err := uc.memberRepo.GetByRole(ctx, "STUDENT")
	if err != nil {
		return nil, err
	}

	balances := make([]dto.MemberBalanceDTO, len(students))
	for i, student := range students {
		balance, err := uc.calculationSvc.CalculateFinancialBalance(ctx, student.ID)
		if err != nil {
			balance = 0
		}

		balances[i] = dto.MemberBalanceDTO{
			ID: 			uint(student.ID),
			Name: 			student.GetFullName(),
			Balance: 		float64(balance),
			Avatar: 		student.Avatar,
			Roles: 			getRoleNames(student.Roles),
		}
	}

	return balances, nil
}

func getRoleNames(roles []entities.Role) []string {
	names := make([]string, len(roles))
	for i, role := range roles {
		names[i] = role.Name
	}
	return names
}