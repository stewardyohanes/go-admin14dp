package routes

import (
	"go-admin14dp/internal/interfaces/http/handlers"
	"go-admin14dp/internal/interfaces/http/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupDashboardRoutes(app *fiber.App, handler *handlers.DashboardHandler, jwtSecret string) {
	dashboard := app.Group("/dashboard")
	dashboard.Use(middleware.NewAuthMiddleware(jwtSecret).Handler())

	dashboard.Get("/", handler.GetDashboardData)
	dashboard.Get("/trainings", handler.GetTodaysTrainings)
	dashboard.Get("/receivables", handler.GetReceivables)
	dashboard.Get("/upcoming", handler.GetUpcoming)
	dashboard.Get("/cfi-payables", handler.GetCFIPayables)
	dashboard.Get("/aircraft-payables", handler.GetAircraftPayables)
	dashboard.Get("/progress", handler.GetProgress)
	dashboard.Get("/student-balance/:id", handler.GetStudentBalance)

	report := app.Group("/report")
	report.Use(middleware.NewAuthMiddleware(jwtSecret).Handler())

	report.Get("/daily", handler.GetDailyReport)
	report.Post("/send-daily", handler.SendDailyReport)
}