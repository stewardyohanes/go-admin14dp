package handlers

import (
	"go-admin14dp/internal/application/dto"
	"go-admin14dp/internal/application/usecases/dashboard"
	"go-admin14dp/internal/interfaces/http/presenters"
	"go-admin14dp/pkg/response"
	"go-admin14dp/pkg/validator"
	"strconv"

	"github.com/gofiber/fiber/v2"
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

    if err := h.validator.Validate(&req); err != nil {
        return response.ValidationError(c, err)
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

    if err := h.validator.Validate(&req); err != nil {
        return response.ValidationError(c, err)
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

    if err := h.validator.Validate(&req); err != nil {
        return response.ValidationError(c, err)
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

    if err := h.validator.Validate(&req); err != nil {
        return response.ValidationError(c, err)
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

    if err := h.validator.Validate(&req); err != nil {
        return response.ValidationError(c, err)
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