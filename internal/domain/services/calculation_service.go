package services

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
)

type CalculationService interface {
    CalculateTrainingProgress(ctx context.Context, memberID entities.MemberID, trainingID entities.TrainingID) (*entities.TrainingProgress, error)
    CalculateFinancialBalance(ctx context.Context, memberID entities.MemberID) (entities.Money, error)
    CalculateInstructorPayable(ctx context.Context, instructorID entities.MemberID) (entities.Money, error)
    CalculateAircraftPayable(ctx context.Context, aircraftID uint) (entities.Money, error)
}

type calculationService struct {
    memberTrainingRepo repositories.MemberTrainingRepository
    financialRepo      repositories.FinancialRepository
}

func NewCalculationService(memberTrainingRepo repositories.MemberTrainingRepository, financialRepo repositories.FinancialRepository) CalculationService {
    return &calculationService{
        memberTrainingRepo: memberTrainingRepo,
        financialRepo:      financialRepo,
    }
}

func (cs *calculationService) CalculateTrainingProgress(ctx context.Context, memberID entities.MemberID, trainingID entities.TrainingID) (*entities.TrainingProgress, error) {
    return cs.memberTrainingRepo.CalculateProgress(ctx, memberID, trainingID)
}

func (cs *calculationService) CalculateFinancialBalance(ctx context.Context, memberID entities.MemberID) (entities.Money, error) {
    financials, err := cs.financialRepo.GetByMemberID(ctx, memberID)
    if err != nil {
        return 0, err
    }

    var balance entities.Money
    for _, financial := range financials {
        if financial.Type == entities.FinancialTypeReceivable {
            balance += financial.Balance
        } else {
            balance -= financial.Balance
        }
    }

    return balance, nil
}

func (cs *calculationService) CalculateInstructorPayable(
    ctx context.Context,
    instructorID entities.MemberID,
) (entities.Money, error) {
    // Calculate instructor payable based on completed flights and rates
    // This would typically involve querying schedules and calculating hours * rate

    // For now, return a placeholder calculation
    // In real implementation, this would query flight schedules and calculate:
    // - Completed flight hours for this instructor
    // - Multiply by instructor hourly rate
    // - Subtract any payments already made

    return entities.Money(-1500.00), nil // Negative means we owe the instructor
}

func (cs *calculationService) CalculateAircraftPayable(
    ctx context.Context,
    aircraftID uint,
) (entities.Money, error) {
    // Calculate aircraft-related payables (maintenance, fuel, etc.)
    // This would typically involve querying aircraft usage and costs

    // For now, return a placeholder calculation
    // In real implementation, this would query:
    // - Aircraft usage hours
    // - Maintenance costs
    // - Fuel costs
    // - Insurance costs

    return entities.Money(-800.00), nil // Negative means we owe for aircraft costs
}
