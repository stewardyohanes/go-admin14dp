package dashboard

import (
	"context"
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/domain/repositories"
)

type GetUpcomingUseCase interface {
	Execute(ctx context.Context, req dto.GetUpcomingRequest) (*dto.PaginatedResponse[dto.UpcomingDTO], error)
}

type getUpcomingUseCase struct {
	memberRepo repositories.MemberRepository
}

func NewGetUpcomingUseCase(memberRepo repositories.MemberRepository) GetUpcomingUseCase {
	return &getUpcomingUseCase{
		memberRepo: memberRepo,
	}
}

func (uc *getUpcomingUseCase) Execute(ctx context.Context, req dto.GetUpcomingRequest) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
	switch req.Type {
	case "Unpaid":
		return uc.getUnpaidPayments(ctx, req)
	case "Document":
		return uc.getDocumentDeadlines(ctx, req)
	default:
		return uc.getUpcomingPayments(ctx, req)
	}
}

func (uc *getUpcomingUseCase) getUnpaidPayments(ctx context.Context, req dto.GetUpcomingRequest) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
	// Implementation for unpaid payments
    return &dto.PaginatedResponse[dto.UpcomingDTO]{
        Data:        []dto.UpcomingDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}

func (uc *getUpcomingUseCase) getDocumentDeadlines(ctx context.Context, req dto.GetUpcomingRequest) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
	// Implementation for upcoming payments
    return &dto.PaginatedResponse[dto.UpcomingDTO]{
        Data:        []dto.UpcomingDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}

func (uc *getUpcomingUseCase) getUpcomingPayments(ctx context.Context, req dto.GetUpcomingRequest) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
	// Implementation for upcoming payments
    return &dto.PaginatedResponse[dto.UpcomingDTO]{
        Data:        []dto.UpcomingDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}