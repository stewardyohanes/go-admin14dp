package handlers

import (
	"fmt"
	"go-admin14dp/config"
	"go-admin14dp/models"
	"go-admin14dp/services"
	"go-admin14dp/utils"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type DashboardHandler struct {
    dashboardService *services.DashboardService
}

func NewDashboardHandler() *DashboardHandler {
    return &DashboardHandler{
        dashboardService: services.NewDashboardService(),
    }
}

// Welcome handles the welcome route (equivalent to Laravel's welcome method)
func (h *DashboardHandler) Welcome(c *fiber.Ctx) error {
    // In Laravel this just returns inertia('Welcome')
    // Here we can return a success response or redirect to dashboard
    return c.JSON(utils.SuccessResponse("Welcome to Dashboard API", map[string]interface{}{
        "message": "Dashboard API is running successfully",
        "version": "1.0.0",
    }))
}

// Index handles GET /dashboard (equivalent to Laravel's index method)
func (h *DashboardHandler) Index(c *fiber.Ctx) error {
    var trainings []models.Training
    config.DB.Where("NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = trainings.id AND is_deleted.key = 'training')").
        Find(&trainings)

    return c.JSON(utils.SuccessResponse("Get dashboard data success", map[string]interface{}{
        "trainings": trainings,
    }))
}

// Trainings handles GET /dashboard/trainings
func (h *DashboardHandler) Trainings(c *fiber.Ctx) error {
    // Get query parameters
    // filter := c.Query("filter", "")
    // offset, _ := strconv.Atoi(c.Query("offset", "1"))

    trainings := h.dashboardService.GetTrainings()

    return c.JSON(utils.SuccessResponse("Get trainings success", trainings))
}

// Receivable handles GET /dashboard/receivable
func (h *DashboardHandler) Receivable(c *fiber.Ctx) error {
    // Get query parameters
    // filter := c.Query("filter", "")
    offset, _ := strconv.Atoi(c.Query("offset", "1"))
    refresh := c.Query("refresh") == "true"

    data := h.dashboardService.GetReceivables(offset, refresh)

    return c.JSON(utils.SuccessResponse("Get receivable success", data))
}

// Upcoming handles GET /dashboard/upcoming
func (h *DashboardHandler) Upcoming(c *fiber.Ctx) error {
    // Get query parameters
    // filter := c.Query("filter", "")
    offset, _ := strconv.Atoi(c.Query("offset", "1"))
    upcomingType := c.Query("type", "")

    data := h.dashboardService.GetUpcoming(upcomingType, offset)

    return c.JSON(utils.SuccessResponse("Get upcoming success", data))
}

// CFIPayables handles GET /dashboard/cfipayables
func (h *DashboardHandler) CFIPayables(c *fiber.Ctx) error {
    // Get query parameters
    // filter := c.Query("filter", "")
    offset, _ := strconv.Atoi(c.Query("offset", "1"))
    instructorType := c.Query("type", "CFI")
    if instructorType != "CFI" {
        instructorType = "CGI"
    }
    refresh := c.Query("refresh") == "true"

    data := h.dashboardService.GetCFIPayables(instructorType, offset, refresh)

    return c.JSON(utils.SuccessResponse("Get cfi payables success", data))
}

// AircraftPayables handles GET /dashboard/aircraftpayables
func (h *DashboardHandler) AircraftPayables(c *fiber.Ctx) error {
    // Get query parameters
    // filter := c.Query("filter", "")
    offset, _ := strconv.Atoi(c.Query("offset", "1"))

    data := h.dashboardService.GetAircraftPayables(offset)

    return c.JSON(utils.SuccessResponse("Get aircraft payables success", data))
}

// Progress handles GET /dashboard/progress
func (h *DashboardHandler) Progress(c *fiber.Ctx) error {
    // Get query parameters
    // filter := c.Query("filter", "")
    offset, _ := strconv.Atoi(c.Query("offset", "1"))
    search := c.Query("search", "")
    refresh := c.Query("refresh") == "true"

    data := h.dashboardService.GetProgress(offset, search, refresh)

    return c.JSON(utils.SuccessResponse("Get progress success", data))
}

// Counter handles GET /counter
func (h *DashboardHandler) Counter(c *fiber.Ctx) error {
    data := h.dashboardService.GetCounter()
    return c.JSON(data)
}

// Daily handles GET /report/daily
func (h *DashboardHandler) Daily(c *fiber.Ctx) error {
    start := c.Query("start")
    end := c.Query("end")

    if start == "" || end == "" {
        return c.Status(400).JSON(utils.ErrorResponse("Start and end date are required", nil))
    }

    data := h.dashboardService.GetDailyReport(start, end)
    return c.JSON(data)
}

// SendDailyReport handles POST /report/daily/send
func (h *DashboardHandler) SendDailyReport(c *fiber.Ctx) error {
    // Get file from multipart form
    file, err := c.FormFile("file")
    if err != nil {
        return c.Status(400).JSON(utils.ErrorResponse("File not found", nil))
    }

    start := c.FormValue("start")
    end := c.FormValue("end")

    if start == "" || end == "" {
        return c.Status(400).JSON(utils.ErrorResponse("Start and end date are required", nil))
    }

    // Save file logic
    filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
    savePath := fmt.Sprintf("./storage/reports/%s", filename)

    if err := c.SaveFile(file, savePath); err != nil {
        return c.Status(500).JSON(utils.ErrorResponse("Failed to save file", nil))
    }

    // Email service would be called here
    // emailService := services.NewEmailService()
    // emailService.SendDailyReport(start, end, filename)

    return c.JSON(utils.SuccessResponse("Send daily report success", nil))
}

// Balance handles GET /report/student/balance/{member_id}
func (h *DashboardHandler) Balance(c *fiber.Ctx) error {
    memberIDStr := c.Params("member_id")
    memberID, err := strconv.ParseUint(memberIDStr, 10, 32)
    if err != nil {
        return c.Status(400).JSON(utils.ErrorResponse("Invalid member ID", nil))
    }

    data := h.dashboardService.GetStudentBalance(uint(memberID))

    return c.JSON(utils.SuccessResponse("Get balance success", data))
}

// Preview handles GET /reports/{id}/preview - PDF generation
func (h *DashboardHandler) Preview(c *fiber.Ctx) error {
    memberIDStr := c.Params("id")
    memberID, err := strconv.ParseUint(memberIDStr, 10, 32)
    if err != nil {
        return c.Status(400).JSON(utils.ErrorResponse("Invalid member ID", nil))
    }

    data := h.dashboardService.GetStudentBalance(uint(memberID))

    // PDF generation would be handled by PDF service
    // pdfService := services.NewPDFService()
    // pdfBytes, err := pdfService.GenerateStudentReport(data, memberID)

    // For now, return JSON data
    return c.JSON(utils.SuccessResponse("Get student report data success", data))
}

// Report handles GET /reports/daily (Laravel's report method)
func (h *DashboardHandler) Report(c *fiber.Ctx) error {
    // This would return Inertia response in Laravel
    // Here we return structured data for the frontend
    return c.JSON(utils.SuccessResponse("Get report page data success", map[string]interface{}{
        "show": 6,
        "title": "Daily Reports",
    }))
}

// Student handles GET /reports/students (Laravel's student method)
func (h *DashboardHandler) Student(c *fiber.Ctx) error {
    var members []models.Member
    config.DB.Raw(`
        SELECT members.* FROM members
        JOIN model_has_roles ON model_has_roles.model_id = members.id
        JOIN roles ON roles.id = model_has_roles.role_id AND roles.name = 'STUDENT'
        WHERE NOT EXISTS (SELECT 1 FROM is_deleted WHERE is_deleted.data_id = members.id AND is_deleted.key = 'member')
        ORDER BY members.first_name ASC
    `).Find(&members)

    return c.JSON(utils.SuccessResponse("Get students success", map[string]interface{}{
        "show":    6,
        "members": members,
    }))
}