package subscription

import (
	"app/internal/middleware"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) Create(req *CreateRequest) (*Subscription, error) {
	args := m.Called(req)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*Subscription), args.Error(1)
}

func (m *MockService) GetAll() ([]Subscription, error) {
	args := m.Called()

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]Subscription), args.Error(1)
}

func (m *MockService) GetByUuid(uuid uuid.UUID) (*Subscription, error) {
	args := m.Called(uuid)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*Subscription), args.Error(1)
}

func (m *MockService) Update(uuid uuid.UUID, req *UpdateRequest) (*Subscription, error) {
	args := m.Called(uuid, req)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*Subscription), args.Error(1)
}

func (m *MockService) Delete(uuid uuid.UUID) error {
	args := m.Called(uuid)

	return args.Error(0)
}

func (m *MockService) Cost(req CostRequest) (*[]CostResponse, error) {
	args := m.Called(req)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*[]CostResponse), args.Error(1)
}

func TestHandler_GetAllSuccess(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Get("/api/subscriptions", handler.GetAll)

	// Подготавливаем тестовые данные
	testSubscriptions := []Subscription{
		{
			Uuid:        uuid.New(),
			ServiceName: "YD",
			Price:       100,
			UserUuid:    uuid.New(),
			StartDate:   YearMonth{Time: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Uuid:        uuid.New(),
			ServiceName: "Netflix",
			Price:       500,
			UserUuid:    uuid.New(),
			StartDate:   YearMonth{Time: time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)},
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	mockService.On("GetAll").Return(testSubscriptions, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/subscriptions",
		nil,
	)

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Проверяем тело ответа
	var responseBody []Subscription
	log.Print(responseBody)
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)

	assert.Len(t, responseBody, 2)
	assert.Equal(t, testSubscriptions[0].ServiceName, responseBody[0].ServiceName)
	assert.Equal(t, testSubscriptions[1].ServiceName, responseBody[1].ServiceName)

	mockService.AssertExpectations(t)
}

func TestHandler_GetAllEmpty(t *testing.T) {
	app := fiber.New()
	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Get("/api/subscriptions", handler.GetAll)
	var emptySubscriptions []Subscription

	mockService.On("GetAll").Return(emptySubscriptions, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/subscriptions", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var responseBody []Subscription
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)
	assert.Empty(t, responseBody)

	mockService.AssertExpectations(t)
}

func TestHandler_GetByUuidSuccess(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Get("/api/subscriptions/:uuid", handler.GetByUuid)

	testUUID := uuid.New()
	expectedSubscription := &Subscription{
		Uuid:        testUUID,
		ServiceName: "YD",
		Price:       100,
		UserUuid:    uuid.New(),
		StartDate:   YearMonth{Time: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Настраиваем мок: ожидаем вызов с конкретным UUID, возвращаем подписку и nil (успех)
	mockService.On("GetByUuid", testUUID).Return(expectedSubscription, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/api/subscriptions/%s", testUUID.String()),
		nil,
	)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var responseBody Subscription
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)

	assert.Equal(t, expectedSubscription.Uuid, responseBody.Uuid)
	assert.Equal(t, expectedSubscription.ServiceName, responseBody.ServiceName)
	assert.Equal(t, expectedSubscription.Price, responseBody.Price)

	expectedDate := expectedSubscription.StartDate.Time.Format("2006-01")
	actualDate := responseBody.StartDate.Time.Format("2006-01")
	assert.Equal(t, expectedDate, actualDate)

	mockService.AssertExpectations(t)
}

func TestHandler_GetByUuidNotFound(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Get("/api/subscriptions/:uuid", handler.GetByUuid)

	testUUID := uuid.New()

	mockService.On("GetByUuid", testUUID).Return(nil, ErrNotFound)

	req := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/api/subscriptions/%s", testUUID.String()),
		nil,
	)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var responseBody fiber.Map
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)
	assert.Contains(t, responseBody["error"], "subscription not found")

	mockService.AssertExpectations(t)
}

func TestHandler_GetByUuidInvalidUuid(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Get("/api/subscriptions/:uuid", handler.GetByUuid)

	invalidUUID := "wrong-uuid-format"

	req := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/api/subscriptions/%s", invalidUUID),
		nil,
	)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var responseBody fiber.Map
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)
	assert.Contains(t, responseBody["error"], "Invalid UUID")

	mockService.AssertNotCalled(t, "GetByUuid")
}

func TestHandler_CreateSuccess(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Post("/api/subscriptions",
		middleware.ValidateBody(func() interface{} {
			return &CreateRequest{}
		}),
		handler.Create)

	testReq := &CreateRequest{
		ServiceName:  "YD",
		Price:        100,
		StartDateRaw: "2025-01",
		UserUuid:     uuid.New(),
	}

	jsonData, _ := json.Marshal(testReq)

	expectedDate := YearMonth{
		Time: time.Date(
			2025,
			1,
			1,
			0,
			0,
			0,
			0,
			time.UTC),
	}

	expectedSubscription := &Subscription{
		Uuid:        uuid.New(),
		ServiceName: "YD",
		Price:       100,
		UserUuid:    uuid.New(),
		StartDate:   expectedDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		DeletedAt:   gorm.DeletedAt{},
	}

	mockService.On("Create", mock.MatchedBy(func(req *CreateRequest) bool {
		return true
	})).Return(expectedSubscription, nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/subscriptions",
		bytes.NewReader(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.NoError(t, err)
	//body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)
	//log.Printf("Response body: %s", string(body))
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestHandler_UpdateSuccess(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Put("/api/subscriptions/:uuid",
		middleware.ValidateBody(func() interface{} {
			return &UpdateRequest{}
		}),
		handler.Update)

	testUUID := uuid.New()
	testReq := &UpdateRequest{
		ServiceName:  new("YD"),
		Price:        new(uint32(100)),
		StartDateRaw: new("2025-01"),
	}

	jsonData, _ := json.Marshal(testReq)

	//Ожидаемый результат после парсинга даты
	expectedDate := YearMonth{
		Time: time.Date(
			2025,
			1,
			1,
			0,
			0,
			0,
			0,
			time.UTC),
	}

	expectedSubscription := &Subscription{
		Uuid:        uuid.New(),
		ServiceName: "YD",
		Price:       100,
		UserUuid:    uuid.New(), // UserUuid будет установлен в обработчике
		StartDate:   expectedDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.On("Update", testUUID, mock.MatchedBy(func(req *UpdateRequest) bool {
		if req.ServiceName == nil || *req.ServiceName != "YD" {
			return false
		}

		if req.Price == nil || *req.Price != 100 {
			return false
		}

		if req.StartDateRaw == nil || *req.StartDateRaw != "2025-01" {
			return false
		}

		return true
	})).Return(expectedSubscription, nil)

	req := httptest.NewRequest(
		http.MethodPut,
		fmt.Sprintf("/api/subscriptions/%s", testUUID.String()),
		bytes.NewReader(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")

	// Выполняем запрос через Fiber
	resp, err := app.Test(req)

	// Проверяем результаты
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestHandler_UpdateFailedWithWrongUuid(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	// Регистрируем маршрут с middleware валидации
	app.Put("/api/subscriptions/:uuid",
		middleware.ValidateBody(func() interface{} {
			return &UpdateRequest{}
		}),
		handler.Update)

	// Неверный UUID в URL (некорректный формат)
	invalidUUID := "wrong-uuid-format"

	// Корректные данные для тела запроса (чтобы исключить ошибки валидации тела)
	testReq := &UpdateRequest{
		ServiceName:  new("YD"),
		Price:        new(uint32(100)),
		StartDateRaw: new("2025-01"),
	}

	jsonData, err := json.Marshal(testReq)
	assert.NoError(t, err)

	req := httptest.NewRequest(
		http.MethodPut,
		fmt.Sprintf("/api/subscriptions/%s", invalidUUID),
		bytes.NewReader(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")

	// Выполняем запрос через Fiber
	resp, err := app.Test(req)

	// Проверяем результаты
	assert.NoError(t, err)
	// Ожидаем 400 Bad Request из‑за некорректного UUID в URL
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Проверяем тело ответа
	var responseBody fiber.Map
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)

	assert.Contains(t, responseBody["error"], "invalid uuid")
	// Убеждаемся, что сервис НЕ был вызван (запрос не дошёл до бизнес‑логики)
	mockService.AssertNotCalled(t, "Update")
}

func TestHandler_DeleteSuccess(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Delete("/api/subscriptions/:uuid", handler.Delete)

	testUUID := uuid.New()

	mockService.On("Delete", testUUID).Return(nil)

	req := httptest.NewRequest(
		http.MethodDelete,
		fmt.Sprintf("/api/subscriptions/%s", testUUID.String()),
		nil,
	)

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	assert.Empty(t, resp.Body)

	mockService.AssertExpectations(t)
}

func TestHandler_DeleteFailedWithWrongUuid(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Delete("/api/subscriptions/:uuid", handler.Delete)

	invalidUUID := "wrong-uuid-format" // Некорректный формат UUID

	req := httptest.NewRequest(
		http.MethodDelete,
		fmt.Sprintf("/api/subscriptions/%s", invalidUUID),
		nil,
	)

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var responseBody fiber.Map
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)

	assert.Contains(t, responseBody["error"], "invalid uuid")

	mockService.AssertNotCalled(t, "Delete")
}

func TestHandler_DeleteInternalError(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Delete("/api/subscriptions/:uuid", handler.Delete)

	testUUID := uuid.New()

	// Мок возвращает общую ошибку сервиса
	mockService.On("Delete", testUUID).Return(errors.New("internal server error"))

	req := httptest.NewRequest(
		http.MethodDelete,
		fmt.Sprintf("/api/subscriptions/%s", testUUID.String()),
		nil,
	)

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	var responseBody fiber.Map
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	assert.NoError(t, err)
	assert.Contains(t, responseBody["error"], "internal server error")
}

func TestHandler_CostSuccess(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Post("/api/subscriptions/cost",
		middleware.ValidateBody(func() interface{} {
			return &CostRequest{}
		}),
		handler.Cost)

	testReq := &CostRequest{
		ServiceName: "YD",
		UserUuid:    uuid.New(),
		StartDate:   "2025-01",
		EndDate:     "2026-01",
	}

	testResponse := []CostResponse{
		{
			Amount:      100,
			ServiceName: testReq.ServiceName,
			UserUuid:    testReq.UserUuid,
		},
	}

	jsonData, _ := json.Marshal(testReq)

	mockService.On("Cost", mock.MatchedBy(func(req CostRequest) bool {
		if req.ServiceName != "YD" {
			return false
		}

		if req.StartDate != "2025-01" {
			return false
		}

		return true
	})).Return(&testResponse, nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/subscriptions/cost",
		bytes.NewReader(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")

	// Выполняем запрос через Fiber
	resp, err := app.Test(req)

	// Проверяем результаты
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestHandler_CostFailedWithEndDateBeforeStartDate(t *testing.T) {
	app := fiber.New()

	mockService := new(MockService)
	handler := NewHandler(mockService)

	app.Post("/api/subscriptions/cost",
		middleware.ValidateBody(func() interface{} {
			return &CostRequest{}
		}),
		handler.Cost)

	testReq := &CostRequest{
		ServiceName: "YD",
		UserUuid:    uuid.New(),
		StartDate:   "2025-01",
		EndDate:     "2022-01",
	}

	jsonData, _ := json.Marshal(testReq)

	mockService.On("Cost", mock.MatchedBy(func(req *CostRequest) bool {
		if req.ServiceName != "YD" {
			return false
		}

		if req.StartDate != "2025-01" {
			return false
		}

		return true
	})).Return(new(int64(100)), nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/subscriptions/cost",
		bytes.NewReader(jsonData),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	// Проверяем результаты
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockService.AssertNotCalled(t, "Cost")
}
