package gorm

import (
	"context"
	"go-admin14dp/internal/domain/entities"
	"go-admin14dp/internal/domain/repositories"
	"time"

	"gorm.io/gorm"
)

type memberRepositoryImpl struct {
    db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) repositories.MemberRepository {
    return &memberRepositoryImpl{db: db}
}

func (r *memberRepositoryImpl) GetByRole(ctx context.Context, roleName string) ([]*entities.Member, error) {
	query := r.db.WithContext(ctx).Preload("Roles")
	query = query.Joins("JOIN model_has_roles ON members.id = model_has_roles.model_id").
		Joins("JOIN roles ON model_has_roles.role_id = roles.id").
		Where("roles.name = ?", roleName)
		
	var dbMembers []DBMember
	err := query.Find(&dbMembers).Error
	if err != nil {
		return nil, err
	}
	
	members := make([]*entities.Member, len(dbMembers))
	for i, dbMember := range dbMembers {
		members[i] = r.toDomainEntity(&dbMember)
	}

	return members, nil
}

func (r *memberRepositoryImpl) GetByID(ctx context.Context, id entities.MemberID) (*entities.Member, error) {
	var dbMember DBMember

	err:= r.db.WithContext(ctx).Preload("Roles").First(&dbMember, uint(id)).Error

	if err != nil {
		return nil, err
	}

	return r.toDomainEntity(&dbMember), nil
}

func (r *memberRepositoryImpl) GetAll(ctx context.Context, filter repositories.MemberFilter) ([]*entities.Member, error) {
	query := r.db.WithContext(ctx).Preload("Roles")

	if filter.Role != nil {
		query = query.Joins("JOIN model_has_roles ON members.id = model_has_roles.model_id").
			Joins("JOIN roles ON model_has_roles.role_id = roles.id").
			Where("roles.name = ?", *filter.Role)
	}

	if filter.SearchName != nil {
		searchTerm := "%" + *filter.SearchName + "%"
		query = query.Where("first_name LIKE ? OR last_name LIKE ? OR nickname LIKE ?", searchTerm, searchTerm, searchTerm)
	}

	if filter.CreatedFrom != nil {
		query = query.Where("created_at >= ?", *filter.CreatedFrom)
	}

	if filter.CreatedTo != nil {
		query = query.Where("created_at <= ?", *filter.CreatedTo)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	var dbMembers []DBMember
	err := query.Find(&dbMembers).Error
	if err != nil {
		return nil, err
	}

	members := make([]*entities.Member, len(dbMembers))
	for i, dbMember := range dbMembers {
		members[i] = r.toDomainEntity(&dbMember)
	}

	return members, nil
}

func (r *memberRepositoryImpl) Create(ctx context.Context, member *entities.Member) error {
	dbMember := r.toDBModel(member)
	return r.db.WithContext(ctx).Create(dbMember).Error
}

func (r *memberRepositoryImpl) Update(ctx context.Context, member *entities.Member) error {
	dbMember := r.toDBModel(member)
	return r.db.WithContext(ctx).Save(dbMember).Error
}

func (r *memberRepositoryImpl) Delete(ctx context.Context, id entities.MemberID) error {
	return r.db.WithContext(ctx).Delete(&DBMember{}, uint(id)).Error
}

func (r *memberRepositoryImpl) Count(ctx context.Context, filter repositories.MemberFilter) (int64, error) {
	query := r.db.WithContext(ctx).Model(&DBMember{})

	if filter.Role != nil {
		query = query.Joins("JOIN model_has_roles ON members.id = model_has_roles.model_id").
			Joins("JOIN roles ON model_has_roles.role_id = roles.id").
			Where("roles.name = ?", *filter.Role)
	}

	if filter.CreatedFrom != nil {
		query = query.Where("created_at >= ?", *filter.CreatedFrom)
	}

	if filter.CreatedTo != nil {
		query = query.Where("created_at <= ?", *filter.CreatedTo)
	}

	var count int64
	err := query.Count(&count).Error
	return count, err
}

// Database Model
type DBMember struct {
    ID          uint      `gorm:"primaryKey"`
    FirstName   string    `gorm:"column:first_name"`
    MiddleName  *string   `gorm:"column:middle_name"`
    LastName    string    `gorm:"column:last_name"`
    Nickname    string    `gorm:"column:nickname"`
    Email       string    `gorm:"column:email"`
    Avatar      *string   `gorm:"column:avatar"`
    CreatedAt   time.Time `gorm:"column:created_at"`
    UpdatedAt   time.Time `gorm:"column:updated_at"`
    Roles       []DBRole  `gorm:"many2many:model_has_roles;"`
}

type DBRole struct {
	ID uint `gorm:"primaryKey"`
	Name string `gorm:"column:name"`
}

func (DBMember) TableName() string {
	return "members"
}

func (DBRole) TableName() string {
	return "roles"
}

// Mapping functioins
func (r *memberRepositoryImpl) toDomainEntity(dbMember *DBMember) *entities.Member {
	roles := make([]entities.Role, len(dbMember.Roles))
	for i, dbRole := range dbMember.Roles {
		roles[i] = entities.Role{
			ID: 	dbRole.ID,
			Name: 	dbRole.Name,
		}
	}

    return &entities.Member{
        ID:         entities.MemberID(dbMember.ID),
        FirstName:  dbMember.FirstName,
        MiddleName: dbMember.MiddleName,
        LastName:   dbMember.LastName,
        Nickname:   dbMember.Nickname,
        Email:      entities.Email(dbMember.Email),
        Avatar:     dbMember.Avatar,
        Roles:      roles,
        CreatedAt:  dbMember.CreatedAt,
        UpdatedAt:  dbMember.UpdatedAt,
    }
}

func (r *memberRepositoryImpl) toDBModel(member *entities.Member) *DBMember {
    roles := make([]DBRole, len(member.Roles))
    for i, role := range member.Roles {
        roles[i] = DBRole{
            ID:   role.ID,
            Name: role.Name,
        }
    }

    return &DBMember{
        ID:         uint(member.ID),
        FirstName:  member.FirstName,
        MiddleName: member.MiddleName,
        LastName:   member.LastName,
        Nickname:   member.Nickname,
        Email:      string(member.Email),
        Avatar:     member.Avatar,
        Roles:      roles,
        CreatedAt:  member.CreatedAt,
        UpdatedAt:  member.UpdatedAt,
    }
}