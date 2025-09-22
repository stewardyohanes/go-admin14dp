package container

import (
	"context"
	"log"

	"go-admin14dp/internal/application/ports"
	"go-admin14dp/internal/application/usecases/dashboard"
	"go-admin14dp/internal/domain/repositories"
	"go-admin14dp/internal/domain/services"
	"go-admin14dp/internal/infrastructure/cache"
	"go-admin14dp/internal/infrastructure/config"
	"go-admin14dp/internal/infrastructure/database/gorm"
	"go-admin14dp/internal/interfaces/http/handlers"
	"go-admin14dp/internal/interfaces/http/presenters"
	"go-admin14dp/pkg/validator"

	"gorm.io/driver/mysql"
	gormLib "gorm.io/gorm"
)

type Container struct {
	cfg *config.Config
	db  *gormLib.DB

	// Infrastructure
	cache     ports.CachePort
	validator validator.Validator

	// Repositories
	memberRepository         repositories.MemberRepository
	trainingRepository       repositories.TrainingRepository
	memberTrainingRepository repositories.MemberTrainingRepository
	financialRepository      repositories.FinancialRepository
	scheduleRepository       repositories.ScheduleRepository

	// Domain Services
	calculationService services.CalculationService

	// Use Cases
	getDashboardDataUC      dashboard.GetDashboardDataUseCase
	getTodaysTrainingsUC    dashboard.GetTodaysTrainingsUseCase
	getDailyReportUC        dashboard.GetDailyReportUseCase
	getReceivablesUC        dashboard.GetReceivablesUseCase
	getUpcomingUC           dashboard.GetUpcomingUseCase
	getCFIPayablesUC        dashboard.GetCFIPayablesUseCase
	getAircraftPayablesUC   dashboard.GetAircraftPayablesUseCase
	getProgressUC           dashboard.GetProgressUseCase
	getStudentBalanceUC     dashboard.GetStudentBalanceUseCase

	// Handlers
	dashboardHandler *handlers.DashboardHandler
}

func NewContainer(cfg *config.Config) (*Container, error) {
	c := &Container{cfg: cfg}

	if err := c.initInfrastructure(); err != nil {
		return nil, err
	}

	if err := c.initRepositories(); err != nil {
		return nil, err
	}

	if err := c.initDomainServices(); err != nil {
		return nil, err
	}

	if err := c.initUseCases(); err != nil {
		return nil, err
	}

	if err := c.initHandlers(); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Container) initInfrastructure() error {
	// Initialize database
	db, err := gormLib.Open(mysql.Open(c.cfg.GetDatabaseDSN()), &gormLib.Config{})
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

func (c *Container) initRepositories() error {
	c.memberRepository = gorm.NewMemberRepository(c.db)
	c.trainingRepository = gorm.NewTrainingRepository(c.db)
	c.memberTrainingRepository = gorm.NewMemberTrainingRepository(c.db)
	c.financialRepository = gorm.NewFinancialRepository(c.db)
	c.scheduleRepository = gorm.NewScheduleRepository(c.db)

	return nil
}

func (c *Container) initDomainServices() error {
	c.calculationService = services.NewCalculationService(
		c.memberTrainingRepository,
		c.financialRepository,
	)

	return nil
}

func (c *Container) initUseCases() error {
	c.getDashboardDataUC = dashboard.NewGetDashboardDataUseCase(
		c.trainingRepository,
	)

	c.getTodaysTrainingsUC = dashboard.NewGetTodaysTrainingsUseCase(
		c.scheduleRepository,
	)

	c.getDailyReportUC = dashboard.NewGetDailyReportUseCase(
		c.financialRepository,
		c.memberRepository,
		c.scheduleRepository,
		c.calculationService,
		c.cache,
	)

	c.getReceivablesUC = dashboard.NewGetReceivablesUseCase(
		c.memberRepository,
		c.calculationService,
	)

	c.getUpcomingUC = dashboard.NewGetUpcomingUseCase(
		c.memberRepository,
	)

	c.getCFIPayablesUC = dashboard.NewGetCFIPayablesUseCase(
		c.memberRepository,
		c.calculationService,
	)

	c.getAircraftPayablesUC = dashboard.NewGetAircraftPayablesUseCase(
		c.calculationService,
	)

	c.getProgressUC = dashboard.NewGetProgressUseCase(
		c.memberRepository,
		c.calculationService,
	)

	c.getStudentBalanceUC = dashboard.NewGetStudentBalanceUseCase(
		c.calculationService,
	)

	return nil
}

func (c *Container) initHandlers() error {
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

	return nil
}

func (c *Container) GetDashboardHandler() *handlers.DashboardHandler {
	return c.dashboardHandler
}

func (c *Container) GetJWTSecret() string {
	return c.cfg.JWT.Secret
}

func (c *Container) GetServerAddress() string {
	return c.cfg.GetServerAddress()
}

func (c *Container) Close() {
	if c.db != nil {
		sqlDB, err := c.db.DB()
		if err != nil {
			log.Printf("Error getting underlying sql.DB: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}

	if c.cache != nil {
		if err := c.cache.Close(context.Background()); err != nil {
			log.Printf("Error closing cache: %v", err)
		}
	}
}