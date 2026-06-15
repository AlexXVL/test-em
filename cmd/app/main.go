package main

import (
	"app/internal/database"
	"app/internal/routes"
	"log"
	"os"

	"app/internal/config"

	"github.com/gofiber/fiber/v3"
)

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

	//Инициализируем БД
	db, err := database.InitDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Создаём приложение Fiber
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal Server Error",
			})
		},
	})

	// Регистрируем маршруты
	routes.SetupSubscriptionRoutes(app, db)

	// Добавляем базовый маршрут для проверки
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Subscription API is running!")
	})

	// Запускаем сервер
	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
