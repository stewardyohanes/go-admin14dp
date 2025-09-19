package repositories

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"time"
)

type MemberRepository interface {
	GetByID(ctx context.Context, id entities.MemberID) (*entities.Member, error)
	GetAll(ctx context.Context, filter MemberFilter) ([]*entities.Member, error)
	GetByRole(ctx context.Context, roleName string) ([]*entities.Member, error)
	Create(ctx context.Context, member *entities.Member) error
	Update(ctx context.Context, member *entities.Member) error
	Delete(ctx context.Context, id entities.MemberID) error
	Count(ctx context.Context, filter MemberFilter) (int64, error)
}

type MemberFilter struct {
	Role 		*string
	SearchName 	*string
	CreatedFrom *time.Time
	CreatedTo 	*time.Time
	Limit 		int
	Offset 		int
}