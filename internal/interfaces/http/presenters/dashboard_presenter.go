package presenters

import (
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/pkg/response"

	"github.com/gofiber/fiber/v2"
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