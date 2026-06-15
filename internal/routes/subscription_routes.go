package routes

import (
	"app/internal/entities/subscription"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func SetupSubscriptionRoutes(app *fiber.App, db *gorm.DB) {
	repo := subscription.NewRepository(db)
	service := subscription.NewService(repo)
	handler := subscription.NewHandler(service)

	subscriptionGroup := app.Group("/api/subscriptions")

	subscriptionGroup.Post("/", handler.Create)
	subscriptionGroup.Get("/", handler.GetAll)
	subscriptionGroup.Get("/:uuid", handler.GetByUuid)
	subscriptionGroup.Put("/:uuid", handler.Update)
	subscriptionGroup.Delete("/:uuid", handler.Delete)
	subscriptionGroup.Post("/cost", handler.Cost)
}
