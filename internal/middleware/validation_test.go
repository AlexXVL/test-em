package middleware

import (
	"app/internal/entities/subscription"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
)

func TestMiddleware_UpdateBindSuccess(t *testing.T) {
	app := fiber.New()

	app.Put("/api/subscriptions/:uuid",
		ValidateBody(func() interface{} {
			return &subscription.UpdateRequest{}
		}), func(c fiber.Ctx) error {

			req := c.Locals("validatedBody").(*subscription.UpdateRequest)

			return c.JSON(req)
		})

	req := httptest.NewRequest(
		http.MethodPut,
		"/api/subscriptions/:uuid",
		strings.NewReader(`{"price":100}`),
	)

	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)

	body, _ := io.ReadAll(resp.Body)

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var responseData map[string]interface{}
	err := json.Unmarshal(body, &responseData)
	assert.NoError(t, err)

	assert.Contains(t, responseData, "price")
	assert.Equal(t, float64(100), responseData["price"])

	assert.Len(t, responseData, 1, "Response should contain only price field")
}

func TestMiddleware_UpdateBindFailedWithEmptyBody(t *testing.T) {
	app := fiber.New()

	app.Put("/api/subscriptions/:uuid",
		ValidateBody(func() interface{} {
			return &subscription.UpdateRequest{}
		}), func(c fiber.Ctx) error {

			req := c.Locals("validatedBody").(*subscription.UpdateRequest)

			return c.JSON(req)
		})

	req := httptest.NewRequest(
		http.MethodPut,
		"/api/subscriptions/:uuid",
		nil,
	)

	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestMiddleware_BindFailedWithWrongBody(t *testing.T) {
	app := fiber.New()

	app.Post("/api/subscriptions",
		ValidateBody(func() interface{} {
			return &subscription.CreateRequest{}
		}), func(c fiber.Ctx) error {

			req := c.Locals("validatedBody").(*subscription.CreateRequest)

			return c.JSON(req)
		})

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/subscriptions",
		strings.NewReader(`{"user_uuid":"00000000-0000-0000-0000-000000000000"}`),
	)

	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)
	log.Printf("Response body: %s", string(body))
}
