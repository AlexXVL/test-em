package subscription

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type ServiceInterface interface {
	Create(req *CreateRequest) (*Subscription, error)
	GetAll() ([]Subscription, error)
	GetByUuid(uuid uuid.UUID) (*Subscription, error)
	Update(uuid uuid.UUID, req *UpdateRequest) (*Subscription, error)
	Delete(uuid uuid.UUID) error
	Cost(req CostRequest) (*[]CostResponse, error)
}

type Service struct {
	repo RepositoryInterface
}

func NewService(repo RepositoryInterface) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req *CreateRequest) (*Subscription, error) {
	subscription := &Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserUuid:    req.UserUuid,
		StartDate: YearMonth{
			Time: time.Date(
				req.StartDate.Year(),
				req.StartDate.Month(),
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

func (s *Service) Update(uuid uuid.UUID, req *UpdateRequest) (*Subscription, error) {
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

	if req.StartDate != nil {
		subscription.StartDate = YearMonth{
			Time: time.Date(
				req.StartDate.Year(),
				req.StartDate.Month(),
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

func (s *Service) Cost(req CostRequest) (*[]CostResponse, error) {
	cost, err := s.repo.GetTotalCostByUserAndService(req)
	if err != nil {
		return nil, errors.New("subscription not found")
	}

	return cost, nil
}
