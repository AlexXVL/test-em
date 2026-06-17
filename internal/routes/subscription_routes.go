package routes

import (
	"app/internal/entities/subscription"
	"app/internal/middleware"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func SetupSubscriptionRoutes(app *fiber.App, db *gorm.DB) {
	repo := subscription.NewRepository(db)
	service := subscription.NewService(repo)
	handler := subscription.NewHandler(service)

	subscriptionGroup := app.Group("/api/subscriptions")

	subscriptionGroup.Get("/", handler.GetAll)
	subscriptionGroup.Get("/:uuid", handler.GetByUuid)
	subscriptionGroup.Post("/",
		middleware.ValidateBody(func() interface{} {
			return &subscription.CreateRequest{}
		}),
		handler.Create)
	subscriptionGroup.Put("/:uuid",
		middleware.ValidateBody(func() interface{} {
			return &subscription.UpdateRequest{}
		}), handler.Update)
	subscriptionGroup.Delete("/:uuid", handler.Delete)
	subscriptionGroup.Post("/cost",
		middleware.ValidateBody(func() interface{} {
			return &subscription.CostRequest{}
		}),
		handler.Cost)
}
