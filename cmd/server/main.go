package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-admin14dp/internal/application/container"
	"go-admin14dp/internal/infrastructure/config"
	"go-admin14dp/internal/interfaces/http/middleware"
	"go-admin14dp/internal/interfaces/http/routes"
	"go-admin14dp/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Initialize logger
	logger := logger.New()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize container with dependency injection
	cont, err := container.NewContainer(cfg)
	if err != nil {
		log.Fatalf("Failed to create container: %v", err)
	}
	defer cont.Close()

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			logger.Error("Request error", "error", err, "path", c.Path())
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal server error",
			})
		},
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(middleware.CorsMiddleware())
	app.Use(middleware.RateLimitMiddleware())

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"time":   time.Now().UTC(),
		})
	})

	// Setup routes
	routes.SetupDashboardRoutes(app, cont.GetDashboardHandler(), cont.GetJWTSecret())

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		logger.Info("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		app.ShutdownWithContext(ctx)
	}()

	// Start server
	logger.Info("Starting server", "address", cont.GetServerAddress())
	if err := app.Listen(cont.GetServerAddress()); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}