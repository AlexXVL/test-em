package subscription

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	ServiceName string    `json:"service_name"`
	Price       uint32    `json:"price"`
	UserUuid    uuid.UUID `json:"user_uuid"  gorm:"type:uuid"`
	StartDate   YearMonth `json:"start_date" gorm:"type:date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateRequest — структура для создания подписки
type CreateRequest struct {
	ServiceName  string    `json:"service_name" validate:"required"`
	Price        uint32    `json:"price" validate:"required,gt=0"`
	UserUuid     uuid.UUID `json:"user_uuid"`
	StartDateRaw string    `json:"start_date" validate:"required,yearmonth"`
	StartDate    time.Time
}

// UpdateRequest — структура для обновления подписки
type UpdateRequest struct {
	ServiceName  *string    `json:"service_name,omitempty"`
	Price        *uint32    `json:"price,omitempty" validate:"omitempty,gt=0"`
	UserUuid     *uuid.UUID `json:"user_uuid,omitempty" validate:"omitempty,uuid"`
	StartDateRaw *string    `json:"start_date,omitempty" validate:"omitempty,yearmonth"`
	StartDate    *time.Time
}

type CostRequest struct {
	ServiceName *string    `json:"service_name" validate:"required"`
	UserUuid    *uuid.UUID `json:"user_uuid" validate:"required,uuid"`
	StartDate   *string    `json:"start_date" validate:"required,yearmonth"`
	EndDate     *string    `json:"end_date" validate:"required,yearmonth"`
}
