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
	Price        uint32    `json:"price" validate:"required"`
	UserUuid     uuid.UUID `json:"user_uuid" validate:"required"`
	StartDateRaw string    `json:"start_date" validate:"required"`
	StartDate    time.Time
}

// UpdateRequest — структура для обновления подписки
type UpdateRequest struct {
	ServiceName  *string    `json:"plan,omitempty"`
	Price        *uint32    `json:"price,omitempty"`
	UserUuid     *uuid.UUID `json:"user_uuid,omitempty"`
	StartDateRaw *string    `json:"start_date,omitempty"`
	StartDate    *time.Time
}

type CostRequest struct {
	ServiceName *string    `json:"service_name" validate:"required"`
	UserUuid    *uuid.UUID `json:"user_uuid" validate:"required"`
	StartDate   *string    `json:"start_date" validate:"required"`
	EndDate     *string    `json:"end_date" validate:"required"`
}
