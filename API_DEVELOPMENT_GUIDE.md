# Panduan Pengembangan API - Go Admin 14DP

## Overview
Dokumen ini menjelaskan langkah-langkah lengkap untuk menambahkan API endpoint baru dalam project Go Admin 14DP yang mengikuti Clean Architecture.

## Flow Pengembangan API

### 1. Analisis Requirements
Sebelum mulai coding, tentukan:
- **Endpoint yang dibutuhkan** (GET, POST, PUT, DELETE)
- **Data yang akan dikelola** (entities)
- **Business logic** yang diperlukan
- **Validasi** yang harus diterapkan
- **Response format** yang diinginkan

### 2. Langkah-langkah Implementasi

#### Step 1: Domain Layer - Entities & Repository Interface

**A. Buat/Update Entity (jika diperlukan)**
```
File: internal/domain/entities/{entity_name}.go
```

Contoh entity baru:
```go
package entities

import (
    "time"
    "gorm.io/gorm"
)

type Aircraft struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    RegNumber   string         `json:"reg_number" gorm:"uniqueIndex;not null"`
    Type        string         `json:"type" gorm:"not null"`
    Status      string         `json:"status" gorm:"default:active"`
    HourRate    float64        `json:"hour_rate"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
```

**B. Buat Repository Interface**
```
File: internal/domain/repositories/{entity_name}_repository.go
```

```go
package repositories

import (
    "context"
    "go-admin14dp/internal/domain/entities"
)

type AircraftRepository interface {
    GetAll(ctx context.Context) ([]*entities.Aircraft, error)
    GetByID(ctx context.Context, id uint) (*entities.Aircraft, error)
    Create(ctx context.Context, aircraft *entities.Aircraft) error
    Update(ctx context.Context, aircraft *entities.Aircraft) error
    Delete(ctx context.Context, id uint) error
    GetByStatus(ctx context.Context, status string) ([]*entities.Aircraft, error)
}
```

#### Step 2: Infrastructure Layer - Repository Implementation

**Buat Repository Implementation**
```
File: internal/infrastructure/database/gorm/{entity_name}_repository_impl.go
```

```go
package gorm

import (
    "context"
    "go-admin14dp/internal/domain/entities"
    "go-admin14dp/internal/domain/repositories"
    "gorm.io/gorm"
)

type aircraftRepository struct {
    db *gorm.DB
}

func NewAircraftRepository(db *gorm.DB) repositories.AircraftRepository {
    return &aircraftRepository{db: db}
}

func (r *aircraftRepository) GetAll(ctx context.Context) ([]*entities.Aircraft, error) {
    var aircraft []*entities.Aircraft
    if err := r.db.WithContext(ctx).Find(&aircraft).Error; err != nil {
        return nil, err
    }
    return aircraft, nil
}

func (r *aircraftRepository) GetByID(ctx context.Context, id uint) (*entities.Aircraft, error) {
    var aircraft entities.Aircraft
    if err := r.db.WithContext(ctx).First(&aircraft, id).Error; err != nil {
        return nil, err
    }
    return &aircraft, nil
}

func (r *aircraftRepository) Create(ctx context.Context, aircraft *entities.Aircraft) error {
    return r.db.WithContext(ctx).Create(aircraft).Error
}

func (r *aircraftRepository) Update(ctx context.Context, aircraft *entities.Aircraft) error {
    return r.db.WithContext(ctx).Save(aircraft).Error
}

func (r *aircraftRepository) Delete(ctx context.Context, id uint) error {
    return r.db.WithContext(ctx).Delete(&entities.Aircraft{}, id).Error
}

func (r *aircraftRepository) GetByStatus(ctx context.Context, status string) ([]*entities.Aircraft, error) {
    var aircraft []*entities.Aircraft
    if err := r.db.WithContext(ctx).Where("status = ?", status).Find(&aircraft).Error; err != nil {
        return nil, err
    }
    return aircraft, nil
}
```

#### Step 3: Application Layer - DTOs & Use Cases

**A. Buat DTOs**
```
File: internal/application/dto/{entity_name}_dto.go
```

```go
package dto

type CreateAircraftRequest struct {
    RegNumber string  `json:"reg_number" validate:"required"`
    Type      string  `json:"type" validate:"required"`
    HourRate  float64 `json:"hour_rate" validate:"required,min=0"`
}

type UpdateAircraftRequest struct {
    RegNumber string  `json:"reg_number" validate:"required"`
    Type      string  `json:"type" validate:"required"`
    Status    string  `json:"status" validate:"required,oneof=active inactive maintenance"`
    HourRate  float64 `json:"hour_rate" validate:"required,min=0"`
}

type AircraftResponse struct {
    ID        uint    `json:"id"`
    RegNumber string  `json:"reg_number"`
    Type      string  `json:"type"`
    Status    string  `json:"status"`
    HourRate  float64 `json:"hour_rate"`
    CreatedAt string  `json:"created_at"`
    UpdatedAt string  `json:"updated_at"`
}
```

**B. Buat Use Cases**
```
File: internal/application/usecases/{entity_name}/{action}_usecase.go
```

Contoh untuk GetAllAircraft:
```go
package aircraft

import (
    "context"
    "go-admin14dp/internal/domain/entities"
    "go-admin14dp/internal/domain/repositories"
)

type GetAllAircraftUseCase interface {
    Execute(ctx context.Context) ([]*entities.Aircraft, error)
}

type getAllAircraftUseCase struct {
    aircraftRepo repositories.AircraftRepository
}

func NewGetAllAircraftUseCase(aircraftRepo repositories.AircraftRepository) GetAllAircraftUseCase {
    return &getAllAircraftUseCase{
        aircraftRepo: aircraftRepo,
    }
}

func (uc *getAllAircraftUseCase) Execute(ctx context.Context) ([]*entities.Aircraft, error) {
    return uc.aircraftRepo.GetAll(ctx)
}
```

#### Step 4: Interface Layer - Presenters, Handlers, Routes

**A. Buat Presenter**
```
File: internal/interfaces/http/presenters/{entity_name}_presenter.go
```

```go
package presenters

import (
    "go-admin14dp/internal/application/dto"
    "go-admin14dp/internal/domain/entities"
)

type AircraftPresenter interface {
    ToResponse(aircraft *entities.Aircraft) *dto.AircraftResponse
    ToResponseList(aircraft []*entities.Aircraft) []*dto.AircraftResponse
}

type aircraftPresenter struct{}

func NewAircraftPresenter() AircraftPresenter {
    return &aircraftPresenter{}
}

func (p *aircraftPresenter) ToResponse(aircraft *entities.Aircraft) *dto.AircraftResponse {
    return &dto.AircraftResponse{
        ID:        aircraft.ID,
        RegNumber: aircraft.RegNumber,
        Type:      aircraft.Type,
        Status:    aircraft.Status,
        HourRate:  aircraft.HourRate,
        CreatedAt: aircraft.CreatedAt.Format("2006-01-02 15:04:05"),
        UpdatedAt: aircraft.UpdatedAt.Format("2006-01-02 15:04:05"),
    }
}

func (p *aircraftPresenter) ToResponseList(aircraft []*entities.Aircraft) []*dto.AircraftResponse {
    var responses []*dto.AircraftResponse
    for _, a := range aircraft {
        responses = append(responses, p.ToResponse(a))
    }
    return responses
}
```

**B. Buat Handler**
```
File: internal/interfaces/http/handlers/{entity_name}_handler.go
```

```go
package handlers

import (
    "strconv"

    "go-admin14dp/internal/application/dto"
    "go-admin14dp/internal/application/usecases/aircraft"
    "go-admin14dp/internal/interfaces/http/presenters"
    "go-admin14dp/pkg/response"
    "go-admin14dp/pkg/validator"

    "github.com/gofiber/fiber/v2"
)

type AircraftHandler struct {
    getAllUC     aircraft.GetAllAircraftUseCase
    getByIDUC    aircraft.GetAircraftByIDUseCase
    createUC     aircraft.CreateAircraftUseCase
    updateUC     aircraft.UpdateAircraftUseCase
    deleteUC     aircraft.DeleteAircraftUseCase
    presenter    presenters.AircraftPresenter
    validator    validator.Validator
}

func NewAircraftHandler(
    getAllUC aircraft.GetAllAircraftUseCase,
    getByIDUC aircraft.GetAircraftByIDUseCase,
    createUC aircraft.CreateAircraftUseCase,
    updateUC aircraft.UpdateAircraftUseCase,
    deleteUC aircraft.DeleteAircraftUseCase,
    presenter presenters.AircraftPresenter,
    validator validator.Validator,
) *AircraftHandler {
    return &AircraftHandler{
        getAllUC:  getAllUC,
        getByIDUC: getByIDUC,
        createUC:  createUC,
        updateUC:  updateUC,
        deleteUC:  deleteUC,
        presenter: presenter,
        validator: validator,
    }
}

func (h *AircraftHandler) GetAll(c *fiber.Ctx) error {
    ctx := c.Context()

    aircraft, err := h.getAllUC.Execute(ctx)
    if err != nil {
        return response.Error(c, fiber.StatusInternalServerError, "Failed to get aircraft", err)
    }

    responseData := h.presenter.ToResponseList(aircraft)
    return response.Success(c, responseData, "Aircraft retrieved successfully")
}

func (h *AircraftHandler) GetByID(c *fiber.Ctx) error {
    ctx := c.Context()

    id, err := strconv.ParseUint(c.Params("id"), 10, 32)
    if err != nil {
        return response.Error(c, fiber.StatusBadRequest, "Invalid aircraft ID", err)
    }

    aircraft, err := h.getByIDUC.Execute(ctx, uint(id))
    if err != nil {
        return response.Error(c, fiber.StatusNotFound, "Aircraft not found", err)
    }

    responseData := h.presenter.ToResponse(aircraft)
    return response.Success(c, responseData, "Aircraft retrieved successfully")
}

func (h *AircraftHandler) Create(c *fiber.Ctx) error {
    ctx := c.Context()

    var req dto.CreateAircraftRequest
    if err := c.BodyParser(&req); err != nil {
        return response.Error(c, fiber.StatusBadRequest, "Invalid request body", err)
    }

    if err := h.validator.Validate(&req); err != nil {
        return response.Error(c, fiber.StatusBadRequest, "Validation failed", err)
    }

    aircraft, err := h.createUC.Execute(ctx, &req)
    if err != nil {
        return response.Error(c, fiber.StatusInternalServerError, "Failed to create aircraft", err)
    }

    responseData := h.presenter.ToResponse(aircraft)
    return response.Success(c, responseData, "Aircraft created successfully")
}
```

**C. Buat Routes**
```
File: internal/interfaces/http/routes/{entity_name}_routes.go
```

```go
package routes

import (
    "go-admin14dp/internal/interfaces/http/handlers"
    "go-admin14dp/internal/interfaces/http/middleware"

    "github.com/gofiber/fiber/v2"
)

func SetupAircraftRoutes(app *fiber.App, handler *handlers.AircraftHandler, jwtSecret string) {
    api := app.Group("/api")

    // Aircraft routes dengan JWT middleware
    aircraft := api.Group("/aircraft")
    aircraft.Use(middleware.AuthMiddleware(jwtSecret))

    aircraft.Get("/", handler.GetAll)
    aircraft.Get("/:id", handler.GetByID)
    aircraft.Post("/", handler.Create)
    aircraft.Put("/:id", handler.Update)
    aircraft.Delete("/:id", handler.Delete)
}
```

#### Step 5: Dependency Injection - Update Container

**Update Container**
```
File: internal/application/container/container.go
```

Tambahkan field baru dan inisialisasi di container:

```go
// Tambahkan di struct Container
type Container struct {
    // ... existing fields ...

    // Repositories
    aircraftRepository repositories.AircraftRepository

    // Use Cases
    getAllAircraftUC    aircraft.GetAllAircraftUseCase
    getAircraftByIDUC   aircraft.GetAircraftByIDUseCase
    createAircraftUC    aircraft.CreateAircraftUseCase
    updateAircraftUC    aircraft.UpdateAircraftUseCase
    deleteAircraftUC    aircraft.DeleteAircraftUseCase

    // Handlers
    aircraftHandler *handlers.AircraftHandler
}

// Update initRepositories()
func (c *Container) initRepositories() error {
    // ... existing repositories ...
    c.aircraftRepository = gorm.NewAircraftRepository(c.db)
    return nil
}

// Update initUseCases()
func (c *Container) initUseCases() error {
    // ... existing use cases ...

    c.getAllAircraftUC = aircraft.NewGetAllAircraftUseCase(c.aircraftRepository)
    c.getAircraftByIDUC = aircraft.NewGetAircraftByIDUseCase(c.aircraftRepository)
    c.createAircraftUC = aircraft.NewCreateAircraftUseCase(c.aircraftRepository)
    c.updateAircraftUC = aircraft.NewUpdateAircraftUseCase(c.aircraftRepository)
    c.deleteAircraftUC = aircraft.NewDeleteAircraftUseCase(c.aircraftRepository)

    return nil
}

// Update initHandlers()
func (c *Container) initHandlers() error {
    // ... existing handlers ...

    aircraftPresenter := presenters.NewAircraftPresenter()
    c.aircraftHandler = handlers.NewAircraftHandler(
        c.getAllAircraftUC,
        c.getAircraftByIDUC,
        c.createAircraftUC,
        c.updateAircraftUC,
        c.deleteAircraftUC,
        aircraftPresenter,
        c.validator,
    )

    return nil
}

// Tambahkan getter method
func (c *Container) GetAircraftHandler() *handlers.AircraftHandler {
    return c.aircraftHandler
}
```

#### Step 6: Update Main Application

**Update main.go**
```
File: cmd/server/main.go
```

Tambahkan setup routes di fungsi main:

```go
// Setup routes
routes.SetupDashboardRoutes(app, cont.GetDashboardHandler(), cont.GetJWTSecret())
routes.SetupAircraftRoutes(app, cont.GetAircraftHandler(), cont.GetJWTSecret())  // ← Tambahkan ini
```

## Best Practices

### 1. Naming Conventions
- **Files**: snake_case (user_repository.go)
- **Structs**: PascalCase (UserRepository)
- **Functions**: PascalCase untuk public, camelCase untuk private
- **Variables**: camelCase

### 2. Error Handling
- Selalu handle error dengan proper
- Gunakan custom error types jika diperlukan
- Return error yang informatif

### 3. Validation
- Gunakan struct tags untuk validation
- Validate di application layer (use case)
- Return proper validation errors

### 4. Testing
- Unit test untuk setiap use case
- Mock dependencies menggunakan interfaces
- Integration test untuk repository layer

### 5. Documentation
- Comment untuk public functions
- Documenting API endpoints
- Update documentation saat ada perubahan

## Contoh Testing

```go
// Test file: internal/application/usecases/aircraft/get_all_aircraft_test.go
package aircraft_test

import (
    "context"
    "testing"

    "go-admin14dp/internal/application/usecases/aircraft"
    "go-admin14dp/internal/domain/entities"
    "go-admin14dp/internal/domain/repositories/mocks"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestGetAllAircraft_Success(t *testing.T) {
    // Arrange
    mockRepo := new(mocks.AircraftRepository)
    useCase := aircraft.NewGetAllAircraftUseCase(mockRepo)

    expectedAircraft := []*entities.Aircraft{
        {ID: 1, RegNumber: "PK-ABC", Type: "Cessna 172"},
        {ID: 2, RegNumber: "PK-DEF", Type: "Piper PA-28"},
    }

    mockRepo.On("GetAll", mock.Anything).Return(expectedAircraft, nil)

    // Act
    result, err := useCase.Execute(context.Background())

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, expectedAircraft, result)
    mockRepo.AssertExpectations(t)
}
```

## Checklist Pengembangan API

- [ ] **Domain Layer**
  - [ ] Entity dibuat/diupdate
  - [ ] Repository interface didefinisikan

- [ ] **Infrastructure Layer**
  - [ ] Repository implementation dibuat
  - [ ] Database migration (auto-migration GORM)

- [ ] **Application Layer**
  - [ ] DTOs untuk request/response dibuat
  - [ ] Use cases diimplementasi
  - [ ] Validation rules ditambahkan

- [ ] **Interface Layer**
  - [ ] Presenter dibuat
  - [ ] Handler diimplementasi
  - [ ] Routes didefinisikan

- [ ] **Dependency Injection**
  - [ ] Container diupdate
  - [ ] Dependencies di-wire dengan benar

- [ ] **Integration**
  - [ ] Routes ditambahkan ke main.go
  - [ ] Testing dilakukan
  - [ ] Documentation diupdate

Dengan mengikuti flow ini, Anda dapat menambahkan API endpoint baru dengan konsisten mengikuti Clean Architecture pattern yang sudah diterapkan dalam project ini.