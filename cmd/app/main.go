package main

import (
	_ "app/docs"
	"app/internal/config"
	"app/internal/database"
	"app/internal/routes"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/contrib/v3/swagger"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// @title Subscription API
// @version 0.1
// @description REST API for subscriptions
// @host localhost:8080
// @BasePath /api
func main() {
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := file.Close(); err != nil {
			log.Printf("Ошибка при закрытии файла логов: %v", err)
		}
	}()

	// Перенаправляем логи в файл
	log.SetOutput(file)

	cfg, err := config.Load()
	if err != nil {

		log.Fatal(err)
	}

	db, err := database.InitDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal Server Error",
			})
		},
	})

	routes.SetupSubscriptionRoutes(app, db)

	setupGracefulShutdown(app, db)

	app.Use(swagger.New(swagger.Config{
		BasePath: "/",
		FilePath: "./docs/swagger.json",
		Path:     "swagger",
		Title:    "Subscription API",
	}))

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}

func setupGracefulShutdown(app *fiber.App, db *gorm.DB) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Starting graceful shutdown...")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := app.ShutdownWithContext(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		} else {
			log.Println("Server stopped gracefully")
		}

		sqlDB, _ := db.DB()
		if err := sqlDB.Close(); err != nil {
			log.Printf("Database connection close error: %v", err)
		} else {
			log.Println("Database connection closed")
		}

		os.Exit(0)
	}()
}
