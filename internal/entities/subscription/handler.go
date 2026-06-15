package subscription

import (
	"errors"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

var ErrNotFound = errors.New("subscription not found")

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAll(c fiber.Ctx) error {
	subscriptions, err := h.service.GetAll()

	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(subscriptions)
}

func (h *Handler) GetByUuid(c fiber.Ctx) error {
	subscriptionUuid, err := uuid.Parse(c.Params("uuid"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid UUID",
		})
	}

	subscription, err := h.service.GetByUuid(subscriptionUuid)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(subscription)
}

func (h *Handler) Create(c fiber.Ctx) error {
	req := c.Locals("validatedBody").(*CreateRequest)

	req.UserUuid = uuid.New()

	d, err := time.Parse("2006-01", req.StartDateRaw)
	req.StartDate = d

	subscription, err := h.service.Create(req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(subscription)
}

func (h *Handler) Update(c fiber.Ctx) error {
	input := c.Params("uuid")

	subscriptionUuid, err := uuid.Parse(input)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid uuid",
		})
	}

	req := c.Locals("validatedBody").(*UpdateRequest)

	if req.StartDateRaw != nil {
		d, _ := time.Parse("2006-01", *req.StartDateRaw)
		req.StartDate = &d
	}

	subscription, err := h.service.Update(subscriptionUuid, req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(subscription)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	input := c.Params("uuid")

	subscriptionUuid, err := uuid.Parse(input)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid uuid",
		})
	}

	err = h.service.Delete(subscriptionUuid)
	if err != nil {
		// Разделяем типы ошибок
		if errors.Is(err, ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "subscription not found",
			})
		}
		// Любая другая ошибка → 500
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) Cost(c fiber.Ctx) error {
	req := c.Locals("validatedBody").(*CostRequest)

	var startDate time.Time
	if req.StartDate != nil {
		d, _ := time.Parse("2006-01", *req.StartDate)
		startDate = d
	}

	var endDate time.Time
	if req.EndDate != nil {
		d, _ := time.Parse("2006-01", *req.EndDate)
		endDate = d
	}

	if !startDate.Before(endDate) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "start_date must be before end_date",
		})
	}

	cost, err := h.service.Cost(req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"user_uuid":    &req.UserUuid,
		"service_name": &req.ServiceName,
		"amount":       *cost,
	})
}
