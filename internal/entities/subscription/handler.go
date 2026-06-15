package subscription

import (
	"log"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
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

	log.Println(subscription)
	return c.JSON(subscription)
}

func (h *Handler) Create(c fiber.Ctx) error {
	var req CreateRequest

	if err := c.Bind().Body(&req); err != nil {
		log.Printf("bind error: %v", err)

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	req.UserUuid = uuid.New()

	d, err := time.Parse(time.DateOnly, req.StartDateRaw)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid start_date format, expected YYYY-MM-DD",
		})
	}
	req.StartDate = d

	subscription, err := h.service.Create(&req)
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

	var req UpdateRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if req.StartDateRaw != nil {
		d, err := time.Parse("2006-01", *req.StartDateRaw)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid start_date format, expected YYYY-MM-DD",
			})
		}

		req.StartDate = &d
	}

	subscription, err := h.service.Update(subscriptionUuid, &req)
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

	if err := h.service.Delete(subscriptionUuid); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) Cost(c fiber.Ctx) error {
	var req CostRequest

	if err := c.Bind().Body(&req); err != nil {
		log.Printf("bind error: %v", err)

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	var startDate time.Time
	if req.StartDate != nil {
		d, err := time.Parse("2006-01", *req.StartDate)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid start_date format, expected YYYY-MM-DD",
			})
		}

		startDate = d
	}

	var endDate time.Time
	if req.EndDate != nil {
		d, err := time.Parse("2006-01", *req.EndDate)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid end_date format, expected YYYY-MM-DD",
			})
		}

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
