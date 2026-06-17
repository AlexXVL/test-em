package subscription

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Subscription struct {
	Uuid        uuid.UUID      `json:"uuid" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	ServiceName string         `json:"service_name"`
	Price       uint32         `json:"price"`
	UserUuid    uuid.UUID      `json:"user_uuid"  gorm:"type:uuid"`
	StartDate   YearMonth      `json:"start_date" gorm:"type:date"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

// CreateRequest — структура для создания подписки
type CreateRequest struct {
	ServiceName  string    `json:"service_name" validate:"required" example:"YD"`
	Price        uint32    `json:"price" validate:"required,gt=0" example:"999"`
	UserUuid     uuid.UUID `json:"user_uuid" validate:"required" example:"db81e221-37e0-40fc-bf97-9ca175c3fac"`
	StartDateRaw string    `json:"start_date" validate:"required,yearmonth" example:"2026-01"`
	StartDate    time.Time `json:"-" swaggerignore:"true"`
}

// UpdateRequest — структура для обновления подписки
type UpdateRequest struct {
	ServiceName  *string    `json:"service_name,omitempty"`
	Price        *uint32    `json:"price,omitempty" validate:"omitempty,gt=0"`
	UserUuid     *uuid.UUID `json:"user_uuid,omitempty" validate:"omitempty,uuid"`
	StartDateRaw *string    `json:"start_date,omitempty" validate:"omitempty,yearmonth"`
	StartDate    *time.Time `json:"-" swaggerignore:"true"`
}

type CostRequest struct {
	ServiceName string    `json:"service_name" gorm:"column:service_name"`
	UserUuid    uuid.UUID `json:"user_uuid" validate:"uuid" gorm:"column:user_uuid"`
	StartDate   string    `json:"start_date" validate:"required,yearmonth" gorm:"column:start_date"`
	EndDate     string    `json:"end_date" validate:"required,yearmonth" gorm:"column:end_date"`
}

type CostResponse struct {
	Amount      int32     `json:"amount"`
	ServiceName string    `json:"service_name"`
	UserUuid    uuid.UUID `json:"user_uuid"`
}
