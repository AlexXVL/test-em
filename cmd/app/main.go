package main

import (
	_ "app/docs"
	"app/internal/database"
	"app/internal/routes"
	"log"
	"os"

	"app/internal/config"

	"github.com/gofiber/contrib/v3/swagger"
	"github.com/gofiber/fiber/v3"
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

	app.Use(swagger.New(swagger.Config{
		BasePath: "/",
		FilePath: "./docs/swagger.json",
		Path:     "swagger",
		Title:    "Subscription API",
	}))

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
