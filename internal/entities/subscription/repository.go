package subscription

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	Create(subscription *Subscription) error
	GetAll() ([]Subscription, error)
	GetByUuid(uuid uuid.UUID) (*Subscription, error)
	Update(subscription *Subscription) error
	Delete(id uuid.UUID) error
	GetTotalCostByUserAndService(req CostRequest) (*[]CostResponse, error)
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(subscription *Subscription) error {
	return r.db.Create(subscription).Error
}

func (r *Repository) GetAll() ([]Subscription, error) {
	var subscriptions []Subscription
	err := r.db.Find(&subscriptions).Error

	return subscriptions, err
}

func (r *Repository) GetByUuid(uuid uuid.UUID) (*Subscription, error) {
	var subscription Subscription
	err := r.db.First(&subscription, "uuid = ?", uuid).Error

	if err != nil {
		return nil, err
	}

	return &subscription, nil
}

func (r *Repository) Update(subscription *Subscription) error {
	return r.db.Model(subscription).
		Select("*").
		Updates(subscription).Error
}

func (r *Repository) Delete(uuid uuid.UUID) error {
	return r.db.Delete(&Subscription{}, "uuid = ?", uuid).Error
}

func (r *Repository) GetTotalCostByUserAndService(
	req CostRequest,
) (*[]CostResponse, error) {
	var result []CostResponse

	req.StartDate = req.StartDate + "-01"
	req.EndDate = req.EndDate + "-01"

	query := `SELECT COALESCE(
               SUM(
                       s.price *
                       (
                           (
                               EXTRACT(YEAR FROM ?::date) * 12 +
                               EXTRACT(MONTH FROM ?::date)
                               )
                               -
                           (
                               EXTRACT(
                                       YEAR FROM GREATEST(s.start_date, ?::date)
                               ) * 12 +
                               EXTRACT(
                                       MONTH FROM GREATEST(s.start_date, ?::date)
                               )
                               )
                               + 1
                           )
               ),
               0
       ) AS amount, user_uuid, service_name
FROM subscriptions s
WHERE s.start_date <= ?::date`

	var whereClauses []string
	var params []interface{}
	params = append(params,
		req.EndDate,
		req.EndDate,
		req.StartDate,
		req.StartDate,
		req.EndDate,
	)

	if req.UserUuid != uuid.Nil {
		whereClauses = append(whereClauses, "s.user_uuid = ?::uuid")
		params = append(params, req.UserUuid)
	}

	if req.ServiceName != "" {
		whereClauses = append(whereClauses, "s.service_name = ?::text")
		params = append(params, req.ServiceName)
	}

	if len(whereClauses) > 0 {
		query += " AND " + strings.Join(whereClauses, " AND ")
	}

	query += " GROUP BY user_uuid, service_name"

	err := r.db.Raw(query, params...,
	).Scan(&result).Error

	if err != nil {
		return nil, err
	}

	return &result, nil
}
