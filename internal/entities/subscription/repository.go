package subscription

import (
	"fmt"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	Create(subscription *Subscription) error
	GetAll() ([]Subscription, error)
	GetByUuid(uuid uuid.UUID) (*Subscription, error)
	Update(subscription *Subscription) error
	Delete(id uuid.UUID) error
	GetTotalCostByUserAndService(req *CostRequest) (int64, error)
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
	req *CostRequest,
) (int64, error) {
	var totalCost int64

	sd := *req.StartDate + "-01"
	ed := *req.EndDate + "-01"

	log.Printf("userUUid: %s", *req.UserUuid)
	err := r.db.Model(&Subscription{}).
		Where("user_uuid = ? AND service_name = ? AND start_date BETWEEN ? AND ?",
			*req.UserUuid, *req.ServiceName, sd, ed).
		Select("COALESCE(SUM(price), 0)").
		Scan(&totalCost).Error

	if err != nil {
		return 0, fmt.Errorf("failed to calculate total cost: %w", err)
	}

	return totalCost, nil
}
