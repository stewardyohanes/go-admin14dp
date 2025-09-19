# 🏗️ Clean Architecture Implementation for Aviation API

## 📐 Clean Architecture Structure

```
aviation-api/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── domain/                     # Enterprise Business Rules
│   │   ├── entities/
│   │   │   ├── member.go
│   │   │   ├── training.go
│   │   │   ├── schedule.go
│   │   │   └── financial.go
│   │   ├── repositories/           # Interface definitions
│   │   │   ├── member_repository.go
│   │   │   ├── training_repository.go
│   │   │   └── financial_repository.go
│   │   └── services/               # Domain Services
│   │       ├── calculation_service.go
│   │       └── validation_service.go
│   ├── application/                # Application Business Rules
│   │   ├── usecases/
│   │   │   ├── dashboard/
│   │   │   │   ├── get_dashboard_data.go
│   │   │   │   ├── get_todays_trainings.go
│   │   │   │   ├── get_receivables.go
│   │   │   │   └── get_daily_report.go
│   │   │   ├── member/
│   │   │   │   ├── get_member_list.go
│   │   │   │   ├── create_member.go
│   │   │   │   └── update_member.go
│   │   │   └── training/
│   │   │       ├── get_training_list.go
│   │   │       └── create_training.go
│   │   ├── dto/                    # Data Transfer Objects
│   │   │   ├── dashboard_dto.go
│   │   │   ├── member_dto.go
│   │   │   └── training_dto.go
│   │   └── ports/                  # Application Interfaces
│   │       ├── cache_port.go
│   │       ├── notification_port.go
│   │       └── email_port.go
│   ├── infrastructure/             # Frameworks & Drivers
│   │   ├── database/
│   │   │   ├── gorm/
│   │   │   │   ├── connection.go
│   │   │   │   ├── member_repository_impl.go
│   │   │   │   ├── training_repository_impl.go
│   │   │   │   └── financial_repository_impl.go
│   │   │   └── migrations/
│   │   ├── cache/
│   │   │   └── redis_cache_impl.go
│   │   ├── external/
│   │   │   ├── email_service_impl.go
│   │   │   └── notification_service_impl.go
│   │   └── config/
│   │       └── config.go
│   └── interfaces/                 # Interface Adapters
│       ├── http/
│       │   ├── handlers/
│       │   │   ├── dashboard_handler.go
│       │   │   ├── member_handler.go
│       │   │   └── training_handler.go
│       │   ├── middleware/
│       │   │   ├── auth_middleware.go
│       │   │   ├── cors_middleware.go
│       │   │   └── rate_limit_middleware.go
│       │   ├── routes/
│       │   │   ├── dashboard_routes.go
│       │   │   ├── member_routes.go
│       │   │   └── training_routes.go
│       │   └── presenters/
│       │       ├── dashboard_presenter.go
│       │       └── member_presenter.go
│       └── cli/                    # CLI interface (untuk admin tasks)
│           └── commands/
├── pkg/                           # Shared utilities
│   ├── logger/
│   ├── validator/
│   ├── response/
│   └── errors/
├── configs/
│   ├── config.yaml
│   └── database.yaml
├── deployments/
│   ├── docker/
│   └── k8s/
├── scripts/
├── docs/
├── go.mod
└── go.sum
```

## 🎯 Domain Layer (Enterprise Business Rules)

### Entities (Domain Models)

```go
// internal/domain/entities/member.go
package entities

import (
    "time"
    "errors"
)

type Member struct {
    ID          MemberID
    FirstName   string
    MiddleName  *string
    LastName    string
    Nickname    string
    Email       Email
    Avatar      *string
    Roles       []Role
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type MemberID uint
type Email string

// Domain methods
func (m *Member) GetFullName() string {
    if m.MiddleName != nil {
        return m.FirstName + " " + *m.MiddleName + " " + m.LastName
    }
    return m.FirstName + " " + m.LastName
}

func (m *Member) HasRole(roleName string) bool {
    for _, role := range m.Roles {
        if role.Name == roleName {
            return true
        }
    }
    return false
}

func (m *Member) ValidateEmail() error {
    if len(string(m.Email)) == 0 {
        return errors.New("email cannot be empty")
    }
    // Add email validation logic
    return nil
}

type Role struct {
    ID   uint
    Name string
}

// Constructor with business rules
func NewMember(firstName, lastName, nickname string, email Email) (*Member, error) {
    member := &Member{
        FirstName: firstName,
        LastName:  lastName,
        Nickname:  nickname,
        Email:     email,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    if err := member.ValidateEmail(); err != nil {
        return nil, err
    }

    if len(firstName) == 0 || len(lastName) == 0 {
        return nil, errors.New("first name and last name are required")
    }

    return member, nil
}
```

```go
// internal/domain/entities/training.go
package entities

import (
    "time"
    "errors"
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
    ID         uint
    MemberID   MemberID
    TrainingID TrainingID
    Status     TrainingStatus
    StartDate  time.Time
    EndDate    *time.Time
    Progress   TrainingProgress
}

type TrainingStatus string

const (
    TrainingStatusActive    TrainingStatus = "ACTIVE"
    TrainingStatusCompleted TrainingStatus = "COMPLETED"
    TrainingStatusSuspended TrainingStatus = "SUSPENDED"
)

type TrainingProgress struct {
    HoursUsed     float64
    HoursTotal    float64
    DaysUsed      float64
    DaysTotal     float64
    PartsUsed     float64
    PartsTotal    float64
}

// Domain methods
func (tp *TrainingProgress) GetHoursPercentage() float64 {
    if tp.HoursTotal == 0 {
        return 0
    }
    return (tp.HoursUsed / tp.HoursTotal) * 100
}

func (tp *TrainingProgress) IsCompleted() bool {
    return tp.HoursUsed >= tp.HoursTotal &&
           tp.DaysUsed >= tp.DaysTotal &&
           tp.PartsUsed >= tp.PartsTotal
}

func (mt *MemberTraining) CanComplete() error {
    if !mt.Progress.IsCompleted() {
        return errors.New("training progress not completed")
    }
    if mt.Status == TrainingStatusCompleted {
        return errors.New("training already completed")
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
```

```go
// internal/domain/entities/financial.go
package entities

import (
    "fmt"
    "time"
    "errors"
)

type Financial struct {
    ID       uint
    MemberID MemberID
    Type     FinancialType
    Amount   Money
    Balance  Money
    Status   FinancialStatus
    DueDate  *time.Time
    PaidDate *time.Time
}

type Money float64
type FinancialType string
type FinancialStatus string

const (
    FinancialTypeReceivable FinancialType = "RECEIVABLE"
    FinancialTypePayable    FinancialType = "PAYABLE"
)

const (
    FinancialStatusPending   FinancialStatus = "PENDING"
    FinancialStatusPaid      FinancialStatus = "PAID"
    FinancialStatusOverdue   FinancialStatus = "OVERDUE"
    FinancialStatusCancelled FinancialStatus = "CANCELLED"
)

// Domain methods
func (f *Financial) IsOverdue() bool {
    if f.DueDate == nil {
        return false
    }
    return time.Now().After(*f.DueDate) && f.Status == FinancialStatusPending
}

func (f *Financial) MarkAsPaid() error {
    if f.Status == FinancialStatusPaid {
        return errors.New("already paid")
    }
    if f.Status == FinancialStatusCancelled {
        return errors.New("cannot pay cancelled financial record")
    }

    f.Status = FinancialStatusPaid
    now := time.Now()
    f.PaidDate = &now
    f.Balance = 0
    return nil
}

func (m Money) ToString() string {
    return fmt.Sprintf("%.2f", float64(m))
}

func (m Money) IsNegative() bool {
    return m < 0
}
```

```go
// internal/domain/entities/schedule.go
package entities

import (
    "time"
    "errors"
)

type Schedule struct {
    ID           uint
    Title        string
    FlightDate   *int64
    Status       ScheduleStatus
    FlightType   FlightType
    MemberID     MemberID
    InstructorID *MemberID
    Member       *Member
    Instructor   *Member
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

type ScheduleStatus string
type FlightType string

const (
    ScheduleStatusScheduled  ScheduleStatus = "SCHEDULED"
    ScheduleStatusCompleted  ScheduleStatus = "COMPLETED"
    ScheduleStatusCancelled  ScheduleStatus = "CANCELLED"
    ScheduleStatusInProgress ScheduleStatus = "IN_PROGRESS"
)

const (
    FlightTypeFlight FlightType = "flight"
    FlightTypeGround FlightType = "ground"
)

// Domain methods
func (s *Schedule) CanComplete() error {
    if s.Status == ScheduleStatusCompleted {
        return errors.New("schedule already completed")
    }
    if s.Status == ScheduleStatusCancelled {
        return errors.New("cannot complete cancelled schedule")
    }
    return nil
}

func (s *Schedule) Complete() error {
    if err := s.CanComplete(); err != nil {
        return err
    }
    s.Status = ScheduleStatusCompleted
    return nil
}

func (s *Schedule) Cancel() error {
    if s.Status == ScheduleStatusCompleted {
        return errors.New("cannot cancel completed schedule")
    }
    if s.Status == ScheduleStatusCancelled {
        return errors.New("schedule already cancelled")
    }
    s.Status = ScheduleStatusCancelled
    return nil
}
```

### Repository Interfaces (Domain Layer)

```go
// internal/domain/repositories/member_repository.go
package repositories

import (
    "context"
    "aviation-api/internal/domain/entities"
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
    Role        *string
    SearchName  *string
    CreatedFrom *time.Time
    CreatedTo   *time.Time
    Limit       int
    Offset      int
}
```

```go
// internal/domain/repositories/training_repository.go
package repositories

import (
    "context"
    "aviation-api/internal/domain/entities"
)

type TrainingRepository interface {
    GetByID(ctx context.Context, id entities.TrainingID) (*entities.Training, error)
    GetAll(ctx context.Context, filter TrainingFilter) ([]*entities.Training, error)
    Create(ctx context.Context, training *entities.Training) error
    Update(ctx context.Context, training *entities.Training) error
    Delete(ctx context.Context, id entities.TrainingID) error
}

type MemberTrainingRepository interface {
    GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.MemberTraining, error)
    GetByTrainingID(ctx context.Context, trainingID entities.TrainingID) ([]*entities.MemberTraining, error)
    Create(ctx context.Context, memberTraining *entities.MemberTraining) error
    Update(ctx context.Context, memberTraining *entities.MemberTraining) error
    CalculateProgress(ctx context.Context, memberID entities.MemberID, trainingID entities.TrainingID) (*entities.TrainingProgress, error)
}

type TrainingFilter struct {
    IsActive *bool
    Search   *string
    Limit    int
    Offset   int
}
```

```go
// internal/domain/repositories/financial_repository.go
package repositories

import (
    "context"
    "aviation-api/internal/domain/entities"
)

type FinancialRepository interface {
    GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.Financial, error)
    GetReceivables(ctx context.Context, filter FinancialFilter) ([]*entities.Financial, error)
    GetPayables(ctx context.Context, filter FinancialFilter) ([]*entities.Financial, error)
    Create(ctx context.Context, financial *entities.Financial) error
    Update(ctx context.Context, financial *entities.Financial) error
    GetDailyReceipt(ctx context.Context, startDate, endDate time.Time) (entities.Money, error)
}

type FinancialFilter struct {
    Type      *entities.FinancialType
    Status    *entities.FinancialStatus
    MemberID  *entities.MemberID
    IsOverdue *bool
    Limit     int
    Offset    int
}
```

```go
// internal/domain/repositories/schedule_repository.go
package repositories

import (
    "context"
    "time"
    "aviation-api/internal/domain/entities"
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
    Status      *string
    FlightType  *string
    MemberID    *entities.MemberID
    DateFrom    *time.Time
    DateTo      *time.Time
    Limit       int
    Offset      int
}
```

### Domain Services

```go
// internal/domain/services/calculation_service.go
package services

import (
    "context"
    "aviation-api/internal/domain/entities"
    "aviation-api/internal/domain/repositories"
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

func NewCalculationService(
    memberTrainingRepo repositories.MemberTrainingRepository,
    financialRepo repositories.FinancialRepository,
) CalculationService {
    return &calculationService{
        memberTrainingRepo: memberTrainingRepo,
        financialRepo:      financialRepo,
    }
}

func (cs *calculationService) CalculateTrainingProgress(
    ctx context.Context,
    memberID entities.MemberID,
    trainingID entities.TrainingID,
) (*entities.TrainingProgress, error) {
    return cs.memberTrainingRepo.CalculateProgress(ctx, memberID, trainingID)
}

func (cs *calculationService) CalculateFinancialBalance(
    ctx context.Context,
    memberID entities.MemberID,
) (entities.Money, error) {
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
```

## 🎯 Application Layer (Application Business Rules)

### Use Cases

```go
// internal/application/usecases/dashboard/get_dashboard_data.go
package dashboard

import (
    "context"
    "aviation-api/internal/domain/entities"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/application/dto"
)

type GetDashboardDataUseCase interface {
    Execute(ctx context.Context) (*dto.DashboardResponse, error)
}

type getDashboardDataUseCase struct {
    trainingRepo repositories.TrainingRepository
}

func NewGetDashboardDataUseCase(trainingRepo repositories.TrainingRepository) GetDashboardDataUseCase {
    return &getDashboardDataUseCase{
        trainingRepo: trainingRepo,
    }
}

func (uc *getDashboardDataUseCase) Execute(ctx context.Context) (*dto.DashboardResponse, error) {
    trainings, err := uc.trainingRepo.GetAll(ctx, repositories.TrainingFilter{
        IsActive: &[]bool{true}[0],
    })
    if err != nil {
        return nil, err
    }

    trainingDTOs := make([]dto.TrainingDTO, len(trainings))
    for i, training := range trainings {
        trainingDTOs[i] = dto.TrainingDTO{
            ID:          uint(training.ID),
            Name:        training.Name,
            Title:       training.Title,
            Description: training.Description,
            IsActive:    training.IsActive,
        }
    }

    return &dto.DashboardResponse{
        Trainings: trainingDTOs,
    }, nil
}
```

```go
// internal/application/usecases/dashboard/get_todays_trainings.go
package dashboard

import (
    "context"
    "time"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/application/dto"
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

func (uc *getTodaysTrainingsUseCase) Execute(
    ctx context.Context,
    req dto.GetTodaysTrainingsRequest,
) (*dto.PaginatedResponse[dto.ScheduleDTO], error) {
    today := time.Now()
    startOfDay := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
    endOfDay := startOfDay.Add(24 * time.Hour)

    filter := repositories.ScheduleFilter{
        Status:    &[]string{"SCHEDULED"}[0],
        DateFrom:  &startOfDay,
        DateTo:    &endOfDay,
        Limit:     req.Limit,
        Offset:    req.Offset,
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
            ID:           schedule.ID,
            Title:        schedule.Title,
            FlightDate:   schedule.FlightDate,
            Status:       string(schedule.Status),
            MemberName:   schedule.Member.GetFullName(),
            InstructorName: getInstructorName(schedule.Instructor),
        }
    }

    return &dto.PaginatedResponse[dto.ScheduleDTO]{
        Data:        scheduleDTOs,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}

func getInstructorName(instructor *entities.Member) string {
    if instructor == nil {
        return ""
    }
    return instructor.GetFullName()
}
```

```go
// internal/application/usecases/dashboard/get_daily_report.go
package dashboard

import (
    "context"
    "fmt"
    "time"
    "aviation-api/internal/domain/entities"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/domain/services"
    "aviation-api/internal/application/dto"
    "aviation-api/internal/application/ports"
)

type GetDailyReportUseCase interface {
    Execute(ctx context.Context, req dto.GetDailyReportRequest) (*dto.DailyReportResponse, error)
}

type getDailyReportUseCase struct {
    financialRepo     repositories.FinancialRepository
    memberRepo        repositories.MemberRepository
    scheduleRepo      repositories.ScheduleRepository
    calculationSvc    services.CalculationService
    cache             ports.CachePort
}

func NewGetDailyReportUseCase(
    financialRepo repositories.FinancialRepository,
    memberRepo repositories.MemberRepository,
    scheduleRepo repositories.ScheduleRepository,
    calculationSvc services.CalculationService,
    cache ports.CachePort,
) GetDailyReportUseCase {
    return &getDailyReportUseCase{
        financialRepo:  financialRepo,
        memberRepo:     memberRepo,
        scheduleRepo:   scheduleRepo,
        calculationSvc: calculationSvc,
        cache:          cache,
    }
}

func (uc *getDailyReportUseCase) Execute(
    ctx context.Context,
    req dto.GetDailyReportRequest,
) (*dto.DailyReportResponse, error) {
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
        Role:        &[]string{"STUDENT"}[0],
        CreatedFrom: &startDate,
        CreatedTo:   &endDate,
    })
    if err != nil {
        return nil, err
    }

    // Get flight and ground schedules
    flightCount, err := uc.scheduleRepo.Count(ctx, repositories.ScheduleFilter{
        FlightType: &[]string{"flight"}[0],
        DateFrom:   &startDate,
        DateTo:     &endDate,
        Status:     &[]string{"COMPLETED"}[0],
    })
    if err != nil {
        return nil, err
    }

    groundCount, err := uc.scheduleRepo.Count(ctx, repositories.ScheduleFilter{
        FlightType: &[]string{"ground"}[0],
        DateFrom:   &startDate,
        DateTo:     &endDate,
        Status:     &[]string{"COMPLETED"}[0],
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
    uc.cache.Set(ctx, cacheKey, report, 15*time.Minute)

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
            ID:       uint(instructor.ID),
            Name:     instructor.GetFullName(),
            Balance:  float64(balance),
            Avatar:   instructor.Avatar,
            Roles:    getRoleNames(instructor.Roles),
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
            ID:      uint(student.ID),
            Name:    student.GetFullName(),
            Balance: float64(balance),
            Avatar:  student.Avatar,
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
```

```go
// internal/application/usecases/dashboard/get_receivables.go
package dashboard

import (
    "context"
    "sort"
    "fmt"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/domain/services"
    "aviation-api/internal/application/dto"
)

type GetReceivablesUseCase interface {
    Execute(ctx context.Context, req dto.GetReceivablesRequest) (*dto.PaginatedResponse[dto.ReceivableDTO], error)
}

type getReceivablesUseCase struct {
    memberRepo     repositories.MemberRepository
    calculationSvc services.CalculationService
}

func NewGetReceivablesUseCase(
    memberRepo repositories.MemberRepository,
    calculationSvc services.CalculationService,
) GetReceivablesUseCase {
    return &getReceivablesUseCase{
        memberRepo:     memberRepo,
        calculationSvc: calculationSvc,
    }
}

func (uc *getReceivablesUseCase) Execute(
    ctx context.Context,
    req dto.GetReceivablesRequest,
) (*dto.PaginatedResponse[dto.ReceivableDTO], error) {
    // Get all students
    students, err := uc.memberRepo.GetByRole(ctx, "STUDENT")
    if err != nil {
        return nil, err
    }

    var receivables []dto.ReceivableDTO
    for _, student := range students {
        balance, err := uc.calculationSvc.CalculateFinancialBalance(ctx, student.ID)
        if err != nil {
            continue
        }

        // Only include if balance is negative (receivable)
        if balance < 0 {
            receivables = append(receivables, dto.ReceivableDTO{
                ID:         uint(student.ID),
                MemberName: student.GetFullName(),
                Balance:    float64(balance),
                Type:       "Training Balance",
                Link:       fmt.Sprintf("/transaction?id=%d", student.ID),
            })
        }
    }

    // Sort by balance (most negative first)
    sort.Slice(receivables, func(i, j int) bool {
        return receivables[i].Balance < receivables[j].Balance
    })

    total := int64(len(receivables))

    // Apply pagination
    start := req.Offset
    end := req.Offset + req.Limit
    if start > len(receivables) {
        receivables = []dto.ReceivableDTO{}
    } else {
        if end > len(receivables) {
            end = len(receivables)
        }
        receivables = receivables[start:end]
    }

    return &dto.PaginatedResponse[dto.ReceivableDTO]{
        Data:        receivables,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}
```

```go
// internal/application/usecases/dashboard/get_upcoming.go
package dashboard

import (
    "context"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/application/dto"
)

type GetUpcomingUseCase interface {
    Execute(ctx context.Context, req dto.GetUpcomingRequest) (*dto.PaginatedResponse[dto.UpcomingDTO], error)
}

type getUpcomingUseCase struct {
    memberRepo repositories.MemberRepository
}

func NewGetUpcomingUseCase(memberRepo repositories.MemberRepository) GetUpcomingUseCase {
    return &getUpcomingUseCase{memberRepo: memberRepo}
}

func (uc *getUpcomingUseCase) Execute(
    ctx context.Context,
    req dto.GetUpcomingRequest,
) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
    switch req.Type {
    case "Unpaid":
        return uc.getUnpaidPayments(ctx, req)
    case "Document":
        return uc.getDocumentDeadlines(ctx, req)
    default:
        return uc.getUpcomingPayments(ctx, req)
    }
}

func (uc *getUpcomingUseCase) getUnpaidPayments(
    ctx context.Context,
    req dto.GetUpcomingRequest,
) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
    // Implementation for unpaid payments
    return &dto.PaginatedResponse[dto.UpcomingDTO]{
        Data:        []dto.UpcomingDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}

func (uc *getUpcomingUseCase) getDocumentDeadlines(
    ctx context.Context,
    req dto.GetUpcomingRequest,
) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
    // Implementation for document deadlines
    return &dto.PaginatedResponse[dto.UpcomingDTO]{
        Data:        []dto.UpcomingDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}

func (uc *getUpcomingUseCase) getUpcomingPayments(
    ctx context.Context,
    req dto.GetUpcomingRequest,
) (*dto.PaginatedResponse[dto.UpcomingDTO], error) {
    // Implementation for upcoming payments
    return &dto.PaginatedResponse[dto.UpcomingDTO]{
        Data:        []dto.UpcomingDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}
```

```go
// internal/application/usecases/dashboard/get_cfi_payables.go
package dashboard

import (
    "context"
    "sort"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/domain/services"
    "aviation-api/internal/application/dto"
)

type GetCFIPayablesUseCase interface {
    Execute(ctx context.Context, req dto.GetCFIPayablesRequest) (*dto.PaginatedResponse[dto.PayableDTO], error)
}

type getCFIPayablesUseCase struct {
    memberRepo     repositories.MemberRepository
    calculationSvc services.CalculationService
}

func NewGetCFIPayablesUseCase(
    memberRepo repositories.MemberRepository,
    calculationSvc services.CalculationService,
) GetCFIPayablesUseCase {
    return &getCFIPayablesUseCase{
        memberRepo:     memberRepo,
        calculationSvc: calculationSvc,
    }
}

func (uc *getCFIPayablesUseCase) Execute(
    ctx context.Context,
    req dto.GetCFIPayablesRequest,
) (*dto.PaginatedResponse[dto.PayableDTO], error) {
    // Get all instructors with specified role
    instructors, err := uc.memberRepo.GetByRole(ctx, req.Type)
    if err != nil {
        return nil, err
    }

    var payableDTOs []dto.PayableDTO
    for _, instructor := range instructors {
        balance, err := uc.calculationSvc.CalculateInstructorPayable(ctx, instructor.ID)
        if err != nil {
            continue
        }

        // Only include if balance is negative (payable)
        if balance < 0 {
            payableDTOs = append(payableDTOs, dto.PayableDTO{
                ID:      uint(instructor.ID),
                Name:    instructor.GetFullName(),
                Type:    req.Type,
                Balance: float64(balance),
            })
        }
    }

    // Sort by balance (most negative first)
    sort.Slice(payableDTOs, func(i, j int) bool {
        return payableDTOs[i].Balance < payableDTOs[j].Balance
    })

    total := int64(len(payableDTOs))

    // Apply pagination
    start := req.Offset
    end := req.Offset + req.Limit
    if start > len(payableDTOs) {
        payableDTOs = []dto.PayableDTO{}
    } else {
        if end > len(payableDTOs) {
            end = len(payableDTOs)
        }
        payableDTOs = payableDTOs[start:end]
    }

    return &dto.PaginatedResponse[dto.PayableDTO]{
        Data:        payableDTOs,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}
```

```go
// internal/application/usecases/dashboard/get_aircraft_payables.go
package dashboard

import (
    "context"
    "aviation-api/internal/domain/services"
    "aviation-api/internal/application/dto"
)

type GetAircraftPayablesUseCase interface {
    Execute(ctx context.Context, req dto.GetAircraftPayablesRequest) (*dto.PaginatedResponse[dto.PayableDTO], error)
}

type getAircraftPayablesUseCase struct {
    calculationSvc services.CalculationService
}

func NewGetAircraftPayablesUseCase(calculationSvc services.CalculationService) GetAircraftPayablesUseCase {
    return &getAircraftPayablesUseCase{calculationSvc: calculationSvc}
}

func (uc *getAircraftPayablesUseCase) Execute(
    ctx context.Context,
    req dto.GetAircraftPayablesRequest,
) (*dto.PaginatedResponse[dto.PayableDTO], error) {
    // Implementation for aircraft payables
    return &dto.PaginatedResponse[dto.PayableDTO]{
        Data:        []dto.PayableDTO{},
        Total:       0,
        CurrentPage: 1,
        PerPage:     req.Limit,
        LastPage:    1,
    }, nil
}
```

```go
// internal/application/usecases/dashboard/get_progress.go
package dashboard

import (
    "context"
    "fmt"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/domain/services"
    "aviation-api/internal/application/dto"
)

type GetProgressUseCase interface {
    Execute(ctx context.Context, req dto.GetProgressRequest) (*dto.PaginatedResponse[dto.ProgressDTO], error)
}

type getProgressUseCase struct {
    memberRepo     repositories.MemberRepository
    calculationSvc services.CalculationService
}

func NewGetProgressUseCase(
    memberRepo repositories.MemberRepository,
    calculationSvc services.CalculationService,
) GetProgressUseCase {
    return &getProgressUseCase{
        memberRepo:     memberRepo,
        calculationSvc: calculationSvc,
    }
}

func (uc *getProgressUseCase) Execute(
    ctx context.Context,
    req dto.GetProgressRequest,
) (*dto.PaginatedResponse[dto.ProgressDTO], error) {
    // Get all students
    filter := repositories.MemberFilter{
        Role: &[]string{"STUDENT"}[0],
    }

    if req.Search != "" {
        filter.SearchName = &req.Search
    }

    students, err := uc.memberRepo.GetAll(ctx, filter)
    if err != nil {
        return nil, err
    }

    var progressDTOs []dto.ProgressDTO
    for _, student := range students {
        // Get student training progress (simplified)
        progressDTOs = append(progressDTOs, dto.ProgressDTO{
            ID:           uint(student.ID),
            MemberName:   student.GetFullName(),
            TrainingName: "Private Pilot", // Would come from actual training
            Start:        25.5,           // Would come from calculation service
            End:          40.0,           // Would come from training requirements
            DayStart:     8.0,            // Would come from calculation service
            DayEnd:       14.0,           // Would come from training requirements
            Link:         fmt.Sprintf("/transaction?id=%d", student.ID),
        })
    }

    total := int64(len(progressDTOs))

    // Apply pagination
    start := req.Offset
    end := req.Offset + req.Limit
    if start > len(progressDTOs) {
        progressDTOs = []dto.ProgressDTO{}
    } else {
        if end > len(progressDTOs) {
            end = len(progressDTOs)
        }
        progressDTOs = progressDTOs[start:end]
    }

    return &dto.PaginatedResponse[dto.ProgressDTO]{
        Data:        progressDTOs,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}
```

```go
// internal/application/usecases/dashboard/get_student_balance.go
package dashboard

import (
    "context"
    "aviation-api/internal/domain/services"
    "aviation-api/internal/application/dto"
)

type GetStudentBalanceUseCase interface {
    Execute(ctx context.Context, req dto.GetStudentBalanceRequest) (interface{}, error)
}

type getStudentBalanceUseCase struct {
    calculationSvc services.CalculationService
}

func NewGetStudentBalanceUseCase(calculationSvc services.CalculationService) GetStudentBalanceUseCase {
    return &getStudentBalanceUseCase{calculationSvc: calculationSvc}
}

func (uc *getStudentBalanceUseCase) Execute(
    ctx context.Context,
    req dto.GetStudentBalanceRequest,
) (interface{}, error) {
    balance, err := uc.calculationSvc.CalculateFinancialBalance(ctx, entities.MemberID(req.MemberID))
    if err != nil {
        return nil, err
    }

    return map[string]interface{}{
        "member_id": req.MemberID,
        "balance":   float64(balance),
    }, nil
}
```

### DTOs (Data Transfer Objects)

```go
// internal/application/dto/dashboard_dto.go
package dto

import "time"

type DashboardResponse struct {
    Trainings []TrainingDTO `json:"trainings"`
}

type TrainingDTO struct {
    ID          uint    `json:"id"`
    Name        string  `json:"name"`
    Title       *string `json:"title"`
    Description *string `json:"description"`
    IsActive    bool    `json:"is_active"`
}

type GetTodaysTrainingsRequest struct {
    Filter string `query:"filter"`
    Limit  int    `query:"limit"`
    Offset int    `query:"offset"`
}

type ScheduleDTO struct {
    ID             uint      `json:"id"`
    Title          string    `json:"title"`
    FlightDate     *int64    `json:"flight_date"`
    Status         string    `json:"status"`
    MemberName     string    `json:"member_name"`
    InstructorName string    `json:"instructor_name"`
}

type GetDailyReportRequest struct {
    StartDate string `query:"start" validate:"required,datetime=2006-01-02"`
    EndDate   string `query:"end" validate:"required,datetime=2006-01-02"`
}

type DailyReportResponse struct {
    Receipt    float64            `json:"receipt"`
    Students   int                `json:"students"`
    Flight     int                `json:"flight"`
    Ground     int                `json:"ground"`
    Instructor []MemberBalanceDTO `json:"instructor"`
    Student    []MemberBalanceDTO `json:"student"`
    Ownership  []OwnershipDTO     `json:"ownership"`
}

type MemberBalanceDTO struct {
    ID      uint     `json:"id"`
    Name    string   `json:"name"`
    Balance float64  `json:"balance"`
    Avatar  *string  `json:"avatar"`
    Roles   []string `json:"roles,omitempty"`
}

type OwnershipDTO struct {
    ID       uint    `json:"id"`
    Name     string  `json:"name"`
    Location *string `json:"location"`
    Balance  float64 `json:"balance"`
}

type PaginatedResponse[T any] struct {
    Data        []T   `json:"data"`
    Total       int64 `json:"total"`
    CurrentPage int   `json:"current_page"`
    LastPage    int   `json:"last_page"`
    PerPage     int   `json:"per_page"`
}

// Additional DTOs for missing endpoints
type GetReceivablesRequest struct {
    Refresh bool `query:"refresh"`
    Limit   int  `query:"limit"`
    Offset  int  `query:"offset"`
}

type ReceivableDTO struct {
    ID         uint    `json:"id"`
    MemberName string  `json:"member_name"`
    Balance    float64 `json:"balance"`
    Type       string  `json:"type"`
    Link       string  `json:"link"`
}

type GetUpcomingRequest struct {
    Type   string `query:"type"`
    Limit  int    `query:"limit"`
    Offset int    `query:"offset"`
}

type UpcomingDTO struct {
    ID         uint    `json:"id"`
    Type       string  `json:"type"`
    Title      string  `json:"title"`
    MemberName string  `json:"member_name"`
    Amount     float64 `json:"amount"`
    DueDate    string  `json:"due_date"`
}

type GetCFIPayablesRequest struct {
    Type    string `query:"type"`
    Refresh bool   `query:"refresh"`
    Limit   int    `query:"limit"`
    Offset  int    `query:"offset"`
}

type PayableDTO struct {
    ID      uint    `json:"id"`
    Name    string  `json:"name"`
    Type    string  `json:"type"`
    Balance float64 `json:"balance"`
}

type GetAircraftPayablesRequest struct {
    Limit  int `query:"limit"`
    Offset int `query:"offset"`
}

type GetProgressRequest struct {
    Refresh bool   `query:"refresh"`
    Search  string `query:"search"`
    Limit   int    `query:"limit"`
    Offset  int    `query:"offset"`
}

type ProgressDTO struct {
    ID           uint    `json:"id"`
    MemberName   string  `json:"member_name"`
    TrainingName string  `json:"training_name"`
    Start        float64 `json:"start"`
    End          float64 `json:"end"`
    DayStart     float64 `json:"day_start"`
    DayEnd       float64 `json:"day_end"`
    Link         string  `json:"link"`
}

type GetStudentBalanceRequest struct {
    MemberID uint `param:"id"`
}
```

### Application Ports

```go
// internal/application/ports/cache_port.go
package ports

import (
    "context"
    "time"
)

type CachePort interface {
    Get(ctx context.Context, key string, dest interface{}) error
    Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
    Delete(ctx context.Context, key string) error
    Clear(ctx context.Context, pattern string) error
}
```

```go
// internal/application/ports/notification_port.go
package ports

import (
    "context"
)

type NotificationPort interface {
    SendEmail(ctx context.Context, to []string, subject, body string) error
    SendPushNotification(ctx context.Context, userID uint, title, message string) error
}
```

## 🔧 Infrastructure Layer (Frameworks & Drivers)

### Database Implementation

```go
// internal/infrastructure/database/gorm/member_repository_impl.go
package gorm

import (
    "context"
    "gorm.io/gorm"
    "aviation-api/internal/domain/entities"
    "aviation-api/internal/domain/repositories"
)

type memberRepositoryImpl struct {
    db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) repositories.MemberRepository {
    return &memberRepositoryImpl{db: db}
}

func (r *memberRepositoryImpl) GetByID(ctx context.Context, id entities.MemberID) (*entities.Member, error) {
    var dbMember DBMember
    err := r.db.WithContext(ctx).
        Preload("Roles").
        First(&dbMember, uint(id)).Error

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
        query = query.Where("first_name LIKE ? OR last_name LIKE ? OR nickname LIKE ?",
                           searchTerm, searchTerm, searchTerm)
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

// Database model (separate from domain entity)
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
    ID   uint   `gorm:"primaryKey"`
    Name string `gorm:"column:name"`
}

func (DBMember) TableName() string {
    return "members"
}

func (DBRole) TableName() string {
    return "roles"
}

// Mapping functions
func (r *memberRepositoryImpl) toDomainEntity(dbMember *DBMember) *entities.Member {
    roles := make([]entities.Role, len(dbMember.Roles))
    for i, dbRole := range dbMember.Roles {
        roles[i] = entities.Role{
            ID:   dbRole.ID,
            Name: dbRole.Name,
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
```

```go
// internal/infrastructure/database/gorm/training_repository_impl.go
package gorm

import (
    "context"
    "time"
    "gorm.io/gorm"
    "aviation-api/internal/domain/entities"
    "aviation-api/internal/domain/repositories"
)

type trainingRepositoryImpl struct {
    db *gorm.DB
}

func NewTrainingRepository(db *gorm.DB) repositories.TrainingRepository {
    return &trainingRepositoryImpl{db: db}
}

func (r *trainingRepositoryImpl) GetByID(ctx context.Context, id entities.TrainingID) (*entities.Training, error) {
    var dbTraining DBTraining
    err := r.db.WithContext(ctx).First(&dbTraining, uint(id)).Error
    if err != nil {
        return nil, err
    }
    return r.toDomainEntity(&dbTraining), nil
}

func (r *trainingRepositoryImpl) GetAll(ctx context.Context, filter repositories.TrainingFilter) ([]*entities.Training, error) {
    query := r.db.WithContext(ctx).Model(&DBTraining{})

    if filter.IsActive != nil {
        query = query.Where("is_active = ?", *filter.IsActive)
    }

    if filter.Search != nil {
        searchTerm := "%" + *filter.Search + "%"
        query = query.Where("name LIKE ? OR title LIKE ?", searchTerm, searchTerm)
    }

    if filter.Limit > 0 {
        query = query.Limit(filter.Limit)
    }

    if filter.Offset > 0 {
        query = query.Offset(filter.Offset)
    }

    var dbTrainings []DBTraining
    err := query.Find(&dbTrainings).Error
    if err != nil {
        return nil, err
    }

    trainings := make([]*entities.Training, len(dbTrainings))
    for i, dbTraining := range dbTrainings {
        trainings[i] = r.toDomainEntity(&dbTraining)
    }

    return trainings, nil
}

func (r *trainingRepositoryImpl) Create(ctx context.Context, training *entities.Training) error {
    dbTraining := r.toDBModel(training)
    return r.db.WithContext(ctx).Create(dbTraining).Error
}

func (r *trainingRepositoryImpl) Update(ctx context.Context, training *entities.Training) error {
    dbTraining := r.toDBModel(training)
    return r.db.WithContext(ctx).Save(dbTraining).Error
}

func (r *trainingRepositoryImpl) Delete(ctx context.Context, id entities.TrainingID) error {
    return r.db.WithContext(ctx).Delete(&DBTraining{}, uint(id)).Error
}

type memberTrainingRepositoryImpl struct {
    db *gorm.DB
}

func NewMemberTrainingRepository(db *gorm.DB) repositories.MemberTrainingRepository {
    return &memberTrainingRepositoryImpl{db: db}
}

func (r *memberTrainingRepositoryImpl) GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.MemberTraining, error) {
    var dbMemberTrainings []DBMemberTraining
    err := r.db.WithContext(ctx).Where("member_id = ?", uint(memberID)).Find(&dbMemberTrainings).Error
    if err != nil {
        return nil, err
    }

    memberTrainings := make([]*entities.MemberTraining, len(dbMemberTrainings))
    for i, dbMemberTraining := range dbMemberTrainings {
        memberTrainings[i] = r.toDomainMemberTrainingEntity(&dbMemberTraining)
    }

    return memberTrainings, nil
}

func (r *memberTrainingRepositoryImpl) GetByTrainingID(ctx context.Context, trainingID entities.TrainingID) ([]*entities.MemberTraining, error) {
    var dbMemberTrainings []DBMemberTraining
    err := r.db.WithContext(ctx).Where("training_id = ?", uint(trainingID)).Find(&dbMemberTrainings).Error
    if err != nil {
        return nil, err
    }

    memberTrainings := make([]*entities.MemberTraining, len(dbMemberTrainings))
    for i, dbMemberTraining := range dbMemberTrainings {
        memberTrainings[i] = r.toDomainMemberTrainingEntity(&dbMemberTraining)
    }

    return memberTrainings, nil
}

func (r *memberTrainingRepositoryImpl) Create(ctx context.Context, memberTraining *entities.MemberTraining) error {
    dbMemberTraining := r.toDBMemberTrainingModel(memberTraining)
    return r.db.WithContext(ctx).Create(dbMemberTraining).Error
}

func (r *memberTrainingRepositoryImpl) Update(ctx context.Context, memberTraining *entities.MemberTraining) error {
    dbMemberTraining := r.toDBMemberTrainingModel(memberTraining)
    return r.db.WithContext(ctx).Save(dbMemberTraining).Error
}

func (r *memberTrainingRepositoryImpl) CalculateProgress(ctx context.Context, memberID entities.MemberID, trainingID entities.TrainingID) (*entities.TrainingProgress, error) {
    // Implementation for calculating training progress from schedules and training data
    // This would typically involve complex queries to sum hours, days, and parts
    return &entities.TrainingProgress{
        HoursUsed:  25.5,
        HoursTotal: 40.0,
        DaysUsed:   8.0,
        DaysTotal:  14.0,
        PartsUsed:  3.0,
        PartsTotal: 5.0,
    }, nil
}

// Database models for Training
type DBTraining struct {
    ID          uint      `gorm:"primaryKey"`
    Name        string    `gorm:"column:name"`
    Title       *string   `gorm:"column:title"`
    Description *string   `gorm:"column:description"`
    IsActive    bool      `gorm:"column:is_active"`
    CreatedAt   time.Time `gorm:"column:created_at"`
    UpdatedAt   time.Time `gorm:"column:updated_at"`
}

type DBMemberTraining struct {
    ID         uint       `gorm:"primaryKey"`
    MemberID   uint       `gorm:"column:member_id"`
    TrainingID uint       `gorm:"column:training_id"`
    Status     string     `gorm:"column:status"`
    StartDate  time.Time  `gorm:"column:start_date"`
    EndDate    *time.Time `gorm:"column:end_date"`
    HoursUsed  float64    `gorm:"column:hours_used"`
    HoursTotal float64    `gorm:"column:hours_total"`
    DaysUsed   float64    `gorm:"column:days_used"`
    DaysTotal  float64    `gorm:"column:days_total"`
    PartsUsed  float64    `gorm:"column:parts_used"`
    PartsTotal float64    `gorm:"column:parts_total"`
}

func (DBTraining) TableName() string {
    return "trainings"
}

func (DBMemberTraining) TableName() string {
    return "member_trainings"
}

// Mapping functions for Training
func (r *trainingRepositoryImpl) toDomainEntity(dbTraining *DBTraining) *entities.Training {
    return &entities.Training{
        ID:          entities.TrainingID(dbTraining.ID),
        Name:        dbTraining.Name,
        Title:       dbTraining.Title,
        Description: dbTraining.Description,
        IsActive:    dbTraining.IsActive,
        CreatedAt:   dbTraining.CreatedAt,
        UpdatedAt:   dbTraining.UpdatedAt,
    }
}

func (r *trainingRepositoryImpl) toDBModel(training *entities.Training) *DBTraining {
    return &DBTraining{
        ID:          uint(training.ID),
        Name:        training.Name,
        Title:       training.Title,
        Description: training.Description,
        IsActive:    training.IsActive,
        CreatedAt:   training.CreatedAt,
        UpdatedAt:   training.UpdatedAt,
    }
}

func (r *memberTrainingRepositoryImpl) toDomainMemberTrainingEntity(dbMemberTraining *DBMemberTraining) *entities.MemberTraining {
    return &entities.MemberTraining{
        ID:         dbMemberTraining.ID,
        MemberID:   entities.MemberID(dbMemberTraining.MemberID),
        TrainingID: entities.TrainingID(dbMemberTraining.TrainingID),
        Status:     entities.TrainingStatus(dbMemberTraining.Status),
        StartDate:  dbMemberTraining.StartDate,
        EndDate:    dbMemberTraining.EndDate,
        Progress: entities.TrainingProgress{
            HoursUsed:  dbMemberTraining.HoursUsed,
            HoursTotal: dbMemberTraining.HoursTotal,
            DaysUsed:   dbMemberTraining.DaysUsed,
            DaysTotal:  dbMemberTraining.DaysTotal,
            PartsUsed:  dbMemberTraining.PartsUsed,
            PartsTotal: dbMemberTraining.PartsTotal,
        },
    }
}

func (r *memberTrainingRepositoryImpl) toDBMemberTrainingModel(memberTraining *entities.MemberTraining) *DBMemberTraining {
    return &DBMemberTraining{
        ID:         memberTraining.ID,
        MemberID:   uint(memberTraining.MemberID),
        TrainingID: uint(memberTraining.TrainingID),
        Status:     string(memberTraining.Status),
        StartDate:  memberTraining.StartDate,
        EndDate:    memberTraining.EndDate,
        HoursUsed:  memberTraining.Progress.HoursUsed,
        HoursTotal: memberTraining.Progress.HoursTotal,
        DaysUsed:   memberTraining.Progress.DaysUsed,
        DaysTotal:  memberTraining.Progress.DaysTotal,
        PartsUsed:  memberTraining.Progress.PartsUsed,
        PartsTotal: memberTraining.Progress.PartsTotal,
    }
}
```

```go
// internal/infrastructure/database/gorm/financial_repository_impl.go
package gorm

import (
    "context"
    "time"
    "gorm.io/gorm"
    "aviation-api/internal/domain/entities"
    "aviation-api/internal/domain/repositories"
)

type financialRepositoryImpl struct {
    db *gorm.DB
}

func NewFinancialRepository(db *gorm.DB) repositories.FinancialRepository {
    return &financialRepositoryImpl{db: db}
}

func (r *financialRepositoryImpl) GetByMemberID(ctx context.Context, memberID entities.MemberID) ([]*entities.Financial, error) {
    var dbFinancials []DBFinancial
    err := r.db.WithContext(ctx).Where("member_id = ?", uint(memberID)).Find(&dbFinancials).Error
    if err != nil {
        return nil, err
    }

    financials := make([]*entities.Financial, len(dbFinancials))
    for i, dbFinancial := range dbFinancials {
        financials[i] = r.toDomainEntity(&dbFinancial)
    }

    return financials, nil
}

func (r *financialRepositoryImpl) GetReceivables(ctx context.Context, filter repositories.FinancialFilter) ([]*entities.Financial, error) {
    query := r.db.WithContext(ctx).Model(&DBFinancial{}).Where("type = ?", "RECEIVABLE")

    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }

    if filter.MemberID != nil {
        query = query.Where("member_id = ?", uint(*filter.MemberID))
    }

    if filter.IsOverdue != nil && *filter.IsOverdue {
        query = query.Where("due_date < ? AND status = ?", time.Now(), "PENDING")
    }

    if filter.Limit > 0 {
        query = query.Limit(filter.Limit)
    }

    if filter.Offset > 0 {
        query = query.Offset(filter.Offset)
    }

    var dbFinancials []DBFinancial
    err := query.Find(&dbFinancials).Error
    if err != nil {
        return nil, err
    }

    financials := make([]*entities.Financial, len(dbFinancials))
    for i, dbFinancial := range dbFinancials {
        financials[i] = r.toDomainEntity(&dbFinancial)
    }

    return financials, nil
}

func (r *financialRepositoryImpl) GetPayables(ctx context.Context, filter repositories.FinancialFilter) ([]*entities.Financial, error) {
    query := r.db.WithContext(ctx).Model(&DBFinancial{}).Where("type = ?", "PAYABLE")

    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }

    if filter.MemberID != nil {
        query = query.Where("member_id = ?", uint(*filter.MemberID))
    }

    if filter.Limit > 0 {
        query = query.Limit(filter.Limit)
    }

    if filter.Offset > 0 {
        query = query.Offset(filter.Offset)
    }

    var dbFinancials []DBFinancial
    err := query.Find(&dbFinancials).Error
    if err != nil {
        return nil, err
    }

    financials := make([]*entities.Financial, len(dbFinancials))
    for i, dbFinancial := range dbFinancials {
        financials[i] = r.toDomainEntity(&dbFinancial)
    }

    return financials, nil
}

func (r *financialRepositoryImpl) Create(ctx context.Context, financial *entities.Financial) error {
    dbFinancial := r.toDBModel(financial)
    return r.db.WithContext(ctx).Create(dbFinancial).Error
}

func (r *financialRepositoryImpl) Update(ctx context.Context, financial *entities.Financial) error {
    dbFinancial := r.toDBModel(financial)
    return r.db.WithContext(ctx).Save(dbFinancial).Error
}

func (r *financialRepositoryImpl) GetDailyReceipt(ctx context.Context, startDate, endDate time.Time) (entities.Money, error) {
    var total float64
    err := r.db.WithContext(ctx).
        Model(&DBFinancial{}).
        Select("SUM(amount)").
        Where("type = ? AND status = ? AND paid_date BETWEEN ? AND ?", "RECEIVABLE", "PAID", startDate, endDate).
        Scan(&total).Error

    return entities.Money(total), err
}

// Database model for Financial
type DBFinancial struct {
    ID       uint       `gorm:"primaryKey"`
    MemberID uint       `gorm:"column:member_id"`
    Type     string     `gorm:"column:type"`
    Amount   float64    `gorm:"column:amount"`
    Balance  float64    `gorm:"column:balance"`
    Status   string     `gorm:"column:status"`
    DueDate  *time.Time `gorm:"column:due_date"`
    PaidDate *time.Time `gorm:"column:paid_date"`
}

func (DBFinancial) TableName() string {
    return "financials"
}

// Mapping functions for Financial
func (r *financialRepositoryImpl) toDomainEntity(dbFinancial *DBFinancial) *entities.Financial {
    return &entities.Financial{
        ID:       dbFinancial.ID,
        MemberID: entities.MemberID(dbFinancial.MemberID),
        Type:     entities.FinancialType(dbFinancial.Type),
        Amount:   entities.Money(dbFinancial.Amount),
        Balance:  entities.Money(dbFinancial.Balance),
        Status:   entities.FinancialStatus(dbFinancial.Status),
        DueDate:  dbFinancial.DueDate,
        PaidDate: dbFinancial.PaidDate,
    }
}

func (r *financialRepositoryImpl) toDBModel(financial *entities.Financial) *DBFinancial {
    return &DBFinancial{
        ID:       financial.ID,
        MemberID: uint(financial.MemberID),
        Type:     string(financial.Type),
        Amount:   float64(financial.Amount),
        Balance:  float64(financial.Balance),
        Status:   string(financial.Status),
        DueDate:  financial.DueDate,
        PaidDate: financial.PaidDate,
    }
}
```

```go
// internal/infrastructure/database/gorm/schedule_repository_impl.go
package gorm

import (
    "context"
    "time"
    "gorm.io/gorm"
    "aviation-api/internal/domain/entities"
    "aviation-api/internal/domain/repositories"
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
```

### Cache Implementation

```go
// internal/infrastructure/cache/redis_cache_impl.go
package cache

import (
    "context"
    "encoding/json"
    "time"
    "github.com/go-redis/redis/v8"
    "aviation-api/internal/application/ports"
)

type redisCacheImpl struct {
    client *redis.Client
}

func NewRedisCache(redisURL string) ports.CachePort {
    rdb := redis.NewClient(&redis.Options{
        Addr: redisURL,
    })

    return &redisCacheImpl{
        client: rdb,
    }
}

func (c *redisCacheImpl) Get(ctx context.Context, key string, dest interface{}) error {
    val, err := c.client.Get(ctx, key).Result()
    if err != nil {
        return err
    }

    return json.Unmarshal([]byte(val), dest)
}

func (c *redisCacheImpl) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
    jsonData, err := json.Marshal(value)
    if err != nil {
        return err
    }

    return c.client.Set(ctx, key, jsonData, expiration).Err()
}

func (c *redisCacheImpl) Delete(ctx context.Context, key string) error {
    return c.client.Del(ctx, key).Err()
}

func (c *redisCacheImpl) Clear(ctx context.Context, pattern string) error {
    keys, err := c.client.Keys(ctx, pattern).Result()
    if err != nil {
        return err
    }

    if len(keys) > 0 {
        return c.client.Del(ctx, keys...).Err()
    }

    return nil
}
```

## 🌐 Interface Layer (Interface Adapters)

### HTTP Handlers

```go
// internal/interfaces/http/handlers/dashboard_handler.go
package handlers

import (
    "strconv"
    "github.com/gofiber/fiber/v2"
    "aviation-api/internal/application/usecases/dashboard"
    "aviation-api/internal/application/dto"
    "aviation-api/internal/interfaces/http/presenters"
    "aviation-api/pkg/response"
    "aviation-api/pkg/validator"
)

type DashboardHandler struct {
    getDashboardDataUC      dashboard.GetDashboardDataUseCase
    getTodaysTrainingsUC    dashboard.GetTodaysTrainingsUseCase
    getReceivablesUC        dashboard.GetReceivablesUseCase
    getUpcomingUC           dashboard.GetUpcomingUseCase
    getCFIPayablesUC        dashboard.GetCFIPayablesUseCase
    getAircraftPayablesUC   dashboard.GetAircraftPayablesUseCase
    getProgressUC           dashboard.GetProgressUseCase
    getDailyReportUC        dashboard.GetDailyReportUseCase
    getStudentBalanceUC     dashboard.GetStudentBalanceUseCase
    presenter               presenters.DashboardPresenter
    validator               validator.Validator
}

func NewDashboardHandler(
    getDashboardDataUC dashboard.GetDashboardDataUseCase,
    getTodaysTrainingsUC dashboard.GetTodaysTrainingsUseCase,
    getReceivablesUC dashboard.GetReceivablesUseCase,
    getUpcomingUC dashboard.GetUpcomingUseCase,
    getCFIPayablesUC dashboard.GetCFIPayablesUseCase,
    getAircraftPayablesUC dashboard.GetAircraftPayablesUseCase,
    getProgressUC dashboard.GetProgressUseCase,
    getDailyReportUC dashboard.GetDailyReportUseCase,
    getStudentBalanceUC dashboard.GetStudentBalanceUseCase,
    presenter presenters.DashboardPresenter,
    validator validator.Validator,
) *DashboardHandler {
    return &DashboardHandler{
        getDashboardDataUC:    getDashboardDataUC,
        getTodaysTrainingsUC:  getTodaysTrainingsUC,
        getReceivablesUC:      getReceivablesUC,
        getUpcomingUC:         getUpcomingUC,
        getCFIPayablesUC:      getCFIPayablesUC,
        getAircraftPayablesUC: getAircraftPayablesUC,
        getProgressUC:         getProgressUC,
        getDailyReportUC:      getDailyReportUC,
        getStudentBalanceUC:   getStudentBalanceUC,
        presenter:             presenter,
        validator:             validator,
    }
}

func (h *DashboardHandler) GetDashboardData(c *fiber.Ctx) error {
    result, err := h.getDashboardDataUC.Execute(c.Context())
    if err != nil {
        return response.Error(c, "Failed to get dashboard data", err)
    }

    return h.presenter.PresentDashboardData(c, result)
}

func (h *DashboardHandler) GetTodaysTrainings(c *fiber.Ctx) error {
    var req dto.GetTodaysTrainingsRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    if err := h.validator.Validate(&req); err != nil {
        return response.ValidationError(c, err)
    }

    // Set defaults
    if req.Limit == 0 {
        req.Limit = 10
    }
    if req.Offset == 0 {
        req.Offset = 0
    }

    result, err := h.getTodaysTrainingsUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get today's trainings", err)
    }

    return h.presenter.PresentTodaysTrainings(c, result)
}

func (h *DashboardHandler) GetDailyReport(c *fiber.Ctx) error {
    var req dto.GetDailyReportRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    if err := h.validator.Validate(&req); err != nil {
        return response.ValidationError(c, err)
    }

    result, err := h.getDailyReportUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get daily report", err)
    }

    return h.presenter.PresentDailyReport(c, result)
}

func (h *DashboardHandler) GetReceivables(c *fiber.Ctx) error {
    var req dto.GetReceivablesRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    // Set defaults
    if req.Limit == 0 {
        req.Limit = 5
    }

    result, err := h.getReceivablesUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get receivables", err)
    }

    return h.presenter.PresentReceivables(c, result)
}

func (h *DashboardHandler) GetUpcoming(c *fiber.Ctx) error {
    var req dto.GetUpcomingRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    // Set defaults
    if req.Limit == 0 {
        req.Limit = 5
    }
    if req.Type == "" {
        req.Type = "Upcoming"
    }

    result, err := h.getUpcomingUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get upcoming items", err)
    }

    return h.presenter.PresentUpcoming(c, result)
}

func (h *DashboardHandler) GetCFIPayables(c *fiber.Ctx) error {
    var req dto.GetCFIPayablesRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    // Set defaults
    if req.Limit == 0 {
        req.Limit = 5
    }
    if req.Type == "" {
        req.Type = "CFI"
    }

    result, err := h.getCFIPayablesUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get CFI payables", err)
    }

    return h.presenter.PresentCFIPayables(c, result)
}

func (h *DashboardHandler) GetAircraftPayables(c *fiber.Ctx) error {
    var req dto.GetAircraftPayablesRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    if req.Limit == 0 {
        req.Limit = 5
    }

    result, err := h.getAircraftPayablesUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get aircraft payables", err)
    }

    return h.presenter.PresentAircraftPayables(c, result)
}

func (h *DashboardHandler) GetProgress(c *fiber.Ctx) error {
    var req dto.GetProgressRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    if req.Limit == 0 {
        req.Limit = 2
    }

    result, err := h.getProgressUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get progress", err)
    }

    return h.presenter.PresentProgress(c, result)
}

func (h *DashboardHandler) GetStudentBalance(c *fiber.Ctx) error {
    memberID, err := strconv.ParseUint(c.Params("id"), 10, 32)
    if err != nil {
        return response.BadRequest(c, "Invalid member ID", err)
    }

    req := dto.GetStudentBalanceRequest{
        MemberID: uint(memberID),
    }

    result, err := h.getStudentBalanceUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get student balance", err)
    }

    return h.presenter.PresentStudentBalance(c, result)
}

func (h *DashboardHandler) SendDailyReport(c *fiber.Ctx) error {
    // Handle file upload and send daily report via email
    // Implementation would involve file handling and email service
    return response.Success(c, "Send daily report success", nil)
}
```

### Presenters

```go
// internal/interfaces/http/presenters/dashboard_presenter.go
package presenters

import (
    "github.com/gofiber/fiber/v2"
    "aviation-api/internal/application/dto"
    "aviation-api/pkg/response"
)

type DashboardPresenter interface {
    PresentDashboardData(c *fiber.Ctx, data *dto.DashboardResponse) error
    PresentTodaysTrainings(c *fiber.Ctx, data *dto.PaginatedResponse[dto.ScheduleDTO]) error
    PresentDailyReport(c *fiber.Ctx, data *dto.DailyReportResponse) error
    PresentReceivables(c *fiber.Ctx, data *dto.PaginatedResponse[dto.ReceivableDTO]) error
    PresentUpcoming(c *fiber.Ctx, data *dto.PaginatedResponse[dto.UpcomingDTO]) error
    PresentCFIPayables(c *fiber.Ctx, data *dto.PaginatedResponse[dto.PayableDTO]) error
    PresentAircraftPayables(c *fiber.Ctx, data *dto.PaginatedResponse[dto.PayableDTO]) error
    PresentProgress(c *fiber.Ctx, data *dto.PaginatedResponse[dto.ProgressDTO]) error
    PresentStudentBalance(c *fiber.Ctx, data interface{}) error
}

type dashboardPresenter struct{}

func NewDashboardPresenter() DashboardPresenter {
    return &dashboardPresenter{}
}

func (p *dashboardPresenter) PresentDashboardData(c *fiber.Ctx, data *dto.DashboardResponse) error {
    return response.Success(c, "Dashboard data retrieved successfully", data)
}

func (p *dashboardPresenter) PresentTodaysTrainings(c *fiber.Ctx, data *dto.PaginatedResponse[dto.ScheduleDTO]) error {
    return response.Success(c, "Today's trainings retrieved successfully", data)
}

func (p *dashboardPresenter) PresentDailyReport(c *fiber.Ctx, data *dto.DailyReportResponse) error {
    return response.Success(c, "Daily report retrieved successfully", data)
}

func (p *dashboardPresenter) PresentReceivables(c *fiber.Ctx, data *dto.PaginatedResponse[dto.ReceivableDTO]) error {
    return response.Success(c, "Receivables retrieved successfully", data)
}

func (p *dashboardPresenter) PresentUpcoming(c *fiber.Ctx, data *dto.PaginatedResponse[dto.UpcomingDTO]) error {
    return response.Success(c, "Upcoming items retrieved successfully", data)
}

func (p *dashboardPresenter) PresentCFIPayables(c *fiber.Ctx, data *dto.PaginatedResponse[dto.PayableDTO]) error {
    return response.Success(c, "CFI payables retrieved successfully", data)
}

func (p *dashboardPresenter) PresentAircraftPayables(c *fiber.Ctx, data *dto.PaginatedResponse[dto.PayableDTO]) error {
    return response.Success(c, "Aircraft payables retrieved successfully", data)
}

func (p *dashboardPresenter) PresentProgress(c *fiber.Ctx, data *dto.PaginatedResponse[dto.ProgressDTO]) error {
    return response.Success(c, "Progress retrieved successfully", data)
}

func (p *dashboardPresenter) PresentStudentBalance(c *fiber.Ctx, data interface{}) error {
    return response.Success(c, "Student balance retrieved successfully", data)
}
```

### Routes

```go
// internal/interfaces/http/routes/dashboard_routes.go
package routes

import (
    "github.com/gofiber/fiber/v2"
    "aviation-api/internal/interfaces/http/handlers"
    "aviation-api/internal/interfaces/http/middleware"
)

func SetupDashboardRoutes(app *fiber.App, handler *handlers.DashboardHandler) {
    dashboard := app.Group("/dashboard")
    dashboard.Use(middleware.AuthMiddleware()) // Apply auth middleware

    dashboard.Get("/", handler.GetDashboardData)
    dashboard.Get("/trainings", handler.GetTodaysTrainings)
    dashboard.Get("/receivables", handler.GetReceivables)
    dashboard.Get("/upcoming", handler.GetUpcoming)
    dashboard.Get("/cfi-payables", handler.GetCFIPayables)
    dashboard.Get("/aircraft-payables", handler.GetAircraftPayables)
    dashboard.Get("/progress", handler.GetProgress)
    dashboard.Get("/student-balance/:id", handler.GetStudentBalance)

    report := app.Group("/report")
    report.Use(middleware.AuthMiddleware())

    report.Get("/daily", handler.GetDailyReport)
    report.Post("/send-daily", handler.SendDailyReport)
}
```

## 📦 Shared Utilities (pkg)

### Response Package

```go
// pkg/response/response.go
package response

import (
    "github.com/gofiber/fiber/v2"
    "aviation-api/pkg/errors"
)

type Response struct {
    Status  bool        `json:"status"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
    Error   interface{} `json:"error,omitempty"`
}

func Success(c *fiber.Ctx, message string, data interface{}) error {
    return c.JSON(Response{
        Status:  true,
        Message: message,
        Data:    data,
    })
}

func Error(c *fiber.Ctx, message string, err error) error {
    return c.Status(500).JSON(Response{
        Status:  false,
        Message: message,
        Error:   err.Error(),
    })
}

func BadRequest(c *fiber.Ctx, message string, err error) error {
    return c.Status(400).JSON(Response{
        Status:  false,
        Message: message,
        Error:   err.Error(),
    })
}

func ValidationError(c *fiber.Ctx, err error) error {
    return c.Status(422).JSON(Response{
        Status:  false,
        Message: "Validation failed",
        Error:   err.Error(),
    })
}

func NotFound(c *fiber.Ctx, message string) error {
    return c.Status(404).JSON(Response{
        Status:  false,
        Message: message,
    })
}
```

### Validator Package

```go
// pkg/validator/validator.go
package validator

import (
    "github.com/go-playground/validator/v10"
)

type Validator interface {
    Validate(s interface{}) error
}

type validatorImpl struct {
    validator *validator.Validate
}

func New() Validator {
    return &validatorImpl{
        validator: validator.New(),
    }
}

func (v *validatorImpl) Validate(s interface{}) error {
    return v.validator.Struct(s)
}
```

## 🔧 Main Application & Dependency Injection

```go
// cmd/server/main.go
package main

import (
    "log"
    "aviation-api/internal/infrastructure/config"
    "aviation-api/internal/application/container"
    "aviation-api/internal/interfaces/http/server"
)

func main() {
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }

    // Initialize dependency container
    container, err := container.NewContainer(cfg)
    if err != nil {
        log.Fatal("Failed to initialize container:", err)
    }
    defer container.Close()

    // Start HTTP server
    srv := server.NewServer(cfg, container)
    if err := srv.Start(); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}
```

```go
// internal/application/container/container.go
package container

import (
    "aviation-api/internal/infrastructure/config"
    "aviation-api/internal/infrastructure/database/gorm"
    "aviation-api/internal/infrastructure/cache"
    "aviation-api/internal/domain/services"
    "aviation-api/internal/application/usecases/dashboard"
    "aviation-api/internal/interfaces/http/handlers"
    "aviation-api/internal/interfaces/http/presenters"
    "aviation-api/pkg/validator"
)

type Container struct {
    cfg     *config.Config
    db      *gorm.DB
    cache   ports.CachePort

    // Repositories
    memberRepo         repositories.MemberRepository
    trainingRepo       repositories.TrainingRepository
    memberTrainingRepo repositories.MemberTrainingRepository
    financialRepo      repositories.FinancialRepository
    scheduleRepo       repositories.ScheduleRepository

    // Domain Services
    calculationSvc services.CalculationService

    // Use Cases
    getDashboardDataUC      dashboard.GetDashboardDataUseCase
    getTodaysTrainingsUC    dashboard.GetTodaysTrainingsUseCase
    getReceivablesUC        dashboard.GetReceivablesUseCase
    getUpcomingUC           dashboard.GetUpcomingUseCase
    getCFIPayablesUC        dashboard.GetCFIPayablesUseCase
    getAircraftPayablesUC   dashboard.GetAircraftPayablesUseCase
    getProgressUC           dashboard.GetProgressUseCase
    getDailyReportUC        dashboard.GetDailyReportUseCase
    getStudentBalanceUC     dashboard.GetStudentBalanceUseCase

    // Handlers
    dashboardHandler *handlers.DashboardHandler

    // Utils
    validator validator.Validator
}

func NewContainer(cfg *config.Config) (*Container, error) {
    container := &Container{cfg: cfg}

    if err := container.initializeInfrastructure(); err != nil {
        return nil, err
    }

    container.initializeRepositories()
    container.initializeDomainServices()
    container.initializeUseCases()
    container.initializeHandlers()

    return container, nil
}

func (c *Container) initializeInfrastructure() error {
    // Initialize database
    db, err := gorm.NewConnection(c.cfg.Database)
    if err != nil {
        return err
    }
    c.db = db

    // Initialize cache
    c.cache = cache.NewRedisCache(c.cfg.Redis.URL)

    // Initialize validator
    c.validator = validator.New()

    return nil
}

func (c *Container) initializeRepositories() {
    c.memberRepo = gorm.NewMemberRepository(c.db)
    c.trainingRepo = gorm.NewTrainingRepository(c.db)
    c.memberTrainingRepo = gorm.NewMemberTrainingRepository(c.db)
    c.financialRepo = gorm.NewFinancialRepository(c.db)
    c.scheduleRepo = gorm.NewScheduleRepository(c.db)
}

func (c *Container) initializeDomainServices() {
    c.calculationSvc = services.NewCalculationService(
        c.memberTrainingRepo,
        c.financialRepo,
    )
}

func (c *Container) initializeUseCases() {
    c.getDashboardDataUC = dashboard.NewGetDashboardDataUseCase(c.trainingRepo)
    c.getTodaysTrainingsUC = dashboard.NewGetTodaysTrainingsUseCase(c.scheduleRepo)
    c.getReceivablesUC = dashboard.NewGetReceivablesUseCase(c.memberRepo, c.calculationSvc)
    c.getUpcomingUC = dashboard.NewGetUpcomingUseCase(c.memberRepo)
    c.getCFIPayablesUC = dashboard.NewGetCFIPayablesUseCase(c.memberRepo, c.calculationSvc)
    c.getAircraftPayablesUC = dashboard.NewGetAircraftPayablesUseCase(c.calculationSvc)
    c.getProgressUC = dashboard.NewGetProgressUseCase(c.memberRepo, c.calculationSvc)
    c.getStudentBalanceUC = dashboard.NewGetStudentBalanceUseCase(c.calculationSvc)
    c.getDailyReportUC = dashboard.NewGetDailyReportUseCase(
        c.financialRepo,
        c.memberRepo,
        c.scheduleRepo,
        c.calculationSvc,
        c.cache,
    )
}

func (c *Container) initializeHandlers() {
    presenter := presenters.NewDashboardPresenter()

    c.dashboardHandler = handlers.NewDashboardHandler(
        c.getDashboardDataUC,
        c.getTodaysTrainingsUC,
        c.getReceivablesUC,
        c.getUpcomingUC,
        c.getCFIPayablesUC,
        c.getAircraftPayablesUC,
        c.getProgressUC,
        c.getDailyReportUC,
        c.getStudentBalanceUC,
        presenter,
        c.validator,
    )
}

func (c *Container) GetDashboardHandler() *handlers.DashboardHandler {
    return c.dashboardHandler
}

func (c *Container) Close() error {
    // Close database connections, cache connections, etc.
    if sqlDB, err := c.db.DB(); err == nil {
        return sqlDB.Close()
    }
    return nil
}
```

## 🎯 Menambahkan Page Baru (Contoh: Member Management)

### 1. Domain Layer

```go
// internal/domain/entities/member.go (sudah ada, tambah method jika perlu)

// internal/domain/repositories/member_repository.go (sudah ada, tambah method jika perlu)
```

### 2. Application Layer

```go
// internal/application/usecases/member/get_member_list.go
package member

import (
    "context"
    "aviation-api/internal/domain/repositories"
    "aviation-api/internal/application/dto"
)

type GetMemberListUseCase interface {
    Execute(ctx context.Context, req dto.GetMemberListRequest) (*dto.PaginatedResponse[dto.MemberDTO], error)
}

type getMemberListUseCase struct {
    memberRepo repositories.MemberRepository
}

func NewGetMemberListUseCase(memberRepo repositories.MemberRepository) GetMemberListUseCase {
    return &getMemberListUseCase{memberRepo: memberRepo}
}

func (uc *getMemberListUseCase) Execute(
    ctx context.Context,
    req dto.GetMemberListRequest,
) (*dto.PaginatedResponse[dto.MemberDTO], error) {
    filter := repositories.MemberFilter{
        Role:       req.Role,
        SearchName: req.Search,
        Limit:      req.Limit,
        Offset:     req.Offset,
    }

    members, err := uc.memberRepo.GetAll(ctx, filter)
    if err != nil {
        return nil, err
    }

    total, err := uc.memberRepo.Count(ctx, filter)
    if err != nil {
        return nil, err
    }

    memberDTOs := make([]dto.MemberDTO, len(members))
    for i, member := range members {
        memberDTOs[i] = dto.MemberDTO{
            ID:        uint(member.ID),
            FirstName: member.FirstName,
            LastName:  member.LastName,
            Nickname:  member.Nickname,
            Email:     string(member.Email),
            Avatar:    member.Avatar,
            FullName:  member.GetFullName(),
        }
    }

    return &dto.PaginatedResponse[dto.MemberDTO]{
        Data:        memberDTOs,
        Total:       total,
        CurrentPage: (req.Offset / req.Limit) + 1,
        PerPage:     req.Limit,
        LastPage:    int((total + int64(req.Limit) - 1) / int64(req.Limit)),
    }, nil
}
```

```go
// internal/application/dto/member_dto.go
package dto

type GetMemberListRequest struct {
    Role   *string `query:"role"`
    Search *string `query:"search"`
    Limit  int     `query:"limit"`
    Offset int     `query:"offset"`
}

type MemberDTO struct {
    ID        uint    `json:"id"`
    FirstName string  `json:"first_name"`
    LastName  string  `json:"last_name"`
    Nickname  string  `json:"nickname"`
    Email     string  `json:"email"`
    Avatar    *string `json:"avatar"`
    FullName  string  `json:"full_name"`
}
```

### 3. Interface Layer

```go
// internal/interfaces/http/handlers/member_handler.go
package handlers

import (
    "github.com/gofiber/fiber/v2"
    "aviation-api/internal/application/usecases/member"
    "aviation-api/internal/application/dto"
    "aviation-api/pkg/response"
)

type MemberHandler struct {
    getMemberListUC member.GetMemberListUseCase
}

func NewMemberHandler(getMemberListUC member.GetMemberListUseCase) *MemberHandler {
    return &MemberHandler{getMemberListUC: getMemberListUC}
}

func (h *MemberHandler) GetMemberList(c *fiber.Ctx) error {
    var req dto.GetMemberListRequest
    if err := c.QueryParser(&req); err != nil {
        return response.BadRequest(c, "Invalid query parameters", err)
    }

    // Set defaults
    if req.Limit == 0 {
        req.Limit = 10
    }

    result, err := h.getMemberListUC.Execute(c.Context(), req)
    if err != nil {
        return response.Error(c, "Failed to get member list", err)
    }

    return response.Success(c, "Member list retrieved successfully", result)
}
```

### 4. Routes

```go
// internal/interfaces/http/routes/member_routes.go
package routes

import (
    "github.com/gofiber/fiber/v2"
    "aviation-api/internal/interfaces/http/handlers"
)

func SetupMemberRoutes(app *fiber.App, handler *handlers.MemberHandler) {
    members := app.Group("/members")

    members.Get("/", handler.GetMemberList)
    // members.Post("/", handler.CreateMember)
    // members.Get("/:id", handler.GetMember)
    // members.Put("/:id", handler.UpdateMember)
    // members.Delete("/:id", handler.DeleteMember)
}
```

### 5. Update Container

```go
// internal/application/container/container.go (tambahkan)

// Add to Container struct
memberHandler *handlers.MemberHandler
getMemberListUC member.GetMemberListUseCase

// Add to initializeUseCases()
func (c *Container) initializeUseCases() {
    // ... existing use cases
    c.getMemberListUC = member.NewGetMemberListUseCase(c.memberRepo)
}

// Add to initializeHandlers()
func (c *Container) initializeHandlers() {
    // ... existing handlers
    c.memberHandler = handlers.NewMemberHandler(c.getMemberListUC)
}

// Add getter
func (c *Container) GetMemberHandler() *handlers.MemberHandler {
    return c.memberHandler
}
```

### 6. Update Server

```go
// internal/interfaces/http/server/server.go (tambahkan route)

func (s *Server) setupRoutes() {
    routes.SetupDashboardRoutes(s.app, s.container.GetDashboardHandler())
    routes.SetupMemberRoutes(s.app, s.container.GetMemberHandler()) // New
}
```

## ✅ Keuntungan Clean Architecture

### 1. **Separation of Concerns**

- Business logic terpisah dari infrastructure
- Easy to test dan mock
- Independent dari framework

### 2. **Scalability**

- Mudah menambah page/feature baru
- Follow same pattern untuk consistency
- Repository pattern memudahkan database switching

### 3. **Maintainability**

- Clear dependencies flow
- Single responsibility principle
- Easy to debug dan trace

### 4. **Testability**

- Mock interfaces easily
- Unit test untuk each layer
- Integration test untuk end-to-end

### 5. **Flexibility**

- Can change database (MySQL to PostgreSQL)
- Can change cache (Redis to Memcached)
- Can change framework (Fiber to Gin)

## 🔄 Testing Strategy

```go
// tests/unit/usecases/dashboard/get_dashboard_data_test.go
package dashboard_test

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "aviation-api/internal/application/usecases/dashboard"
    "aviation-api/internal/domain/entities"
    "aviation-api/tests/mocks"
)

func TestGetDashboardDataUseCase_Execute(t *testing.T) {
    // Arrange
    mockRepo := new(mocks.TrainingRepository)
    useCase := dashboard.NewGetDashboardDataUseCase(mockRepo)

    expectedTrainings := []*entities.Training{
        {ID: 1, Name: "Private Pilot", IsActive: true},
        {ID: 2, Name: "Commercial Pilot", IsActive: true},
    }

    mockRepo.On("GetAll", mock.Anything, mock.Anything).Return(expectedTrainings, nil)

    // Act
    result, err := useCase.Execute(context.Background())

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.Len(t, result.Trainings, 2)
    assert.Equal(t, "Private Pilot", result.Trainings[0].Name)

    mockRepo.AssertExpectations(t)
}
```

Dengan struktur Clean Architecture ini, menambahkan page baru menjadi sangat mudah dan mengikuti pattern yang konsisten. Setiap layer memiliki tanggung jawab yang jelas dan dependencies yang explicit.
