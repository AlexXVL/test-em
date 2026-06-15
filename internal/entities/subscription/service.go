package subscription

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req *CreateRequest, startDate time.Time) (*Subscription, error) {
	subscription := &Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserUuid:    req.UserUuid,
		StartDate: YearMonth{
			Time: time.Date(
				startDate.Year(),
				startDate.Month(),
				1,
				0,
				0,
				0,
				0,
				time.UTC),
		},
	}

	if err := s.repo.Create(subscription); err != nil {
		return nil, err
	}

	return subscription, nil
}

func (s *Service) GetAll() ([]Subscription, error) {
	return s.repo.GetAll()
}

func (s *Service) GetByUuid(uuid uuid.UUID) (*Subscription, error) {
	subscription, err := s.repo.GetByUuid(uuid)

	if err != nil {
		return nil, errors.New("subscription not found")
	}

	return subscription, nil
}

func (s *Service) Update(uuid uuid.UUID, req *UpdateRequest, startDate *time.Time) (*Subscription, error) {
	subscription, err := s.repo.GetByUuid(uuid)
	if err != nil {
		return nil, errors.New("subscription not found")
	}

	if req.ServiceName != nil {
		subscription.ServiceName = *req.ServiceName
	}

	if req.Price != nil {
		subscription.Price = *req.Price
	}

	if startDate != nil {
		subscription.StartDate = YearMonth{
			Time: time.Date(
				startDate.Year(),
				startDate.Month(),
				1,
				0,
				0,
				0,
				0,
				time.UTC),
		}
	}

	if req.UserUuid != nil {
		subscription.UserUuid = *req.UserUuid
	}

	if err := s.repo.Update(subscription); err != nil {
		return nil, err
	}

	return subscription, nil
}

func (s *Service) Delete(uuid uuid.UUID) error {
	return s.repo.Delete(uuid)
}

func (s *Service) Cost(req CostRequest) (*int64, error) {
	cost, err := s.repo.GetTotalCostByUserAndService(req)
	if err != nil {
		return nil, errors.New("subscription not found")
	}

	return &cost, nil
}
