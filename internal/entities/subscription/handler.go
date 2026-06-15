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

// GetAll subscriptions
//
// @Summary Get all subscriptions
// @Description Returns a list of all subscriptions
// @Tags subscriptions
// @Accept json
// @Produce json
// @Success 200 {array} Subscription
// @Failure 500 {object} map[string]string
// @Router /subscriptions [get]
func (h *Handler) GetAll(c fiber.Ctx) error {
	subscriptions, err := h.service.GetAll()

	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(subscriptions)
}

// GetByUuid Get subscription by UUID
//
// @Summary Get subscription by UUID
// @Description Returns a subscription by its UUID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param uuid path string true "Subscription UUID" Format(uuid) example(2eaaafaa-3103-4a84-b354-3525add9e227)
// @Success 200 {object} Subscription
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{uuid} [get]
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

// Create subscription
//
// @Summary Create subscription
// @Description Creates a new subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Subscription data"
// @Success 201 {object} Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [post]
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

// Update subscription
//
// @Summary Update subscription
// @Description Updates an existing subscription by UUID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param uuid path string true "Subscription UUID" Format(uuid) example(2eaaafaa-3103-4a84-b354-3525add9e227)
// @Param request body UpdateRequest true "Subscription data"
// @Success 200 {object} Subscription
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{uuid} [put]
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

// Delete subscription
//
// @Summary Delete subscription
// @Description Deletes a subscription by UUID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param uuid path string true "Subscription UUID" Format(uuid) example(2eaaafaa-3103-4a84-b354-3525add9e227)
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{uuid} [delete]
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

// Cost Calculate subscriptions cost
//
// @Summary Calculate subscriptions cost
// @Description Calculates the total cost of subscriptions for a user within a specified period
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body CostRequest true "data for calculation"
// @Success 200 {object} map[string]int64
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/cost [post]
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
