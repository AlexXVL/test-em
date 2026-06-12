package main

import (
	"log"

	"app/internal/config"

	"github.com/gofiber/fiber/v3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Hello Fiber2",
		})
	})

	app.Get("/users1/:id", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"id": c.Params("id"),
		})
	})

	_ = cfg.DatabaseURL

	log.Fatal(app.Listen(":" + cfg.Port))
}
