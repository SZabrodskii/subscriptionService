package service

import (
	"context"
	"errors"
	"fmt"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"subService/model"
	"subService/repository"
	"subService/utils"
	"time"
)

var ErrValidation = errors.New("validation error")

func Provide() fx.Option {
	return fx.Provide(NewSubscriptionService)
}

type subscriptionService struct {
	repo   repository.SubscriptionRepository
	logger *zap.Logger
	months utils.MonthParser
}

type SubscriptionServiceInterface interface {
	Create(ctx context.Context, req CreateSubscriptionRequest) (*model.Subscription, error)
	GetByID(ctx context.Context, id string) (*model.Subscription, error)
	Update(ctx context.Context, id string, req UpdateSubscriptionRequest) (*model.Subscription, error)
	Delete(ctx context.Context, id string) error
	GetAll(ctx context.Context, filter repository.SubscriptionFilter) ([]*model.Subscription, int64, error)
	GetSum(ctx context.Context, filter repository.SumFilter) (int, error)
}

func NewSubscriptionService(repo repository.SubscriptionRepository, logger *zap.Logger, months utils.MonthParser) SubscriptionServiceInterface {
	return &subscriptionService{repo: repo, logger: logger, months: months}
}

func (s *subscriptionService) Create(ctx context.Context, req CreateSubscriptionRequest) (*model.Subscription, error) {
	startDate, err := s.months.Parse(req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid start_date format (use YYYY-MM, MM-YYYY or YYYY-MM-DD)", ErrValidation)
	}

	var endDate *time.Time
	if req.EndDate != nil && *req.EndDate != "" {
		ed, err := s.months.Parse(*req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid end_date format (use YYYY-MM, MM-YYYY or YYYY-MM-DD)", ErrValidation)
		}
		if ed.Before(startDate) {
			return nil, fmt.Errorf("%w: end_date must be >= start_date (month precision)", ErrValidation)
		}
		endDate = &ed
	}

	sub := &model.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}
	s.logger.Info("subscription_created",
		zap.String("id", sub.ID),
		zap.String("user_id", sub.UserID),
		zap.String("service_name", sub.ServiceName),
		zap.Int("price", sub.Price),
	)
	return sub, nil

}

func (s *subscriptionService) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) Update(ctx context.Context, id string, req UpdateSubscriptionRequest) (*model.Subscription, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}
	if existing == nil {
		return nil, repository.ErrNotFound
	}

	newStart := existing.StartDate
	var newEnd *time.Time = existing.EndDate

	if req.ServiceName != nil {
		existing.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.StartDate != nil {
		if *req.StartDate == "" {
			return nil, fmt.Errorf("%w: start_date cannot be empty", ErrValidation)
		}
		sd, err := s.months.Parse(*req.StartDate)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid start_date format (use YYYY-MM, MM-YYYY or YYYY-MM-DD)", ErrValidation)
		}
		newStart = sd
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			newEnd = nil
		} else {
			ed, err := s.months.Parse(*req.EndDate)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid end_date format (use YYYY-MM, MM-YYYY or YYYY-MM-DD)", ErrValidation)
			}
			newEnd = &ed
		}
	}

	if newEnd != nil && newEnd.Before(newStart) {
		return nil, fmt.Errorf("%w: end_date must be >= start_date (month precision)", ErrValidation)
	}

	existing.StartDate = newStart
	existing.EndDate = newEnd

	if err := s.repo.Update(ctx, existing); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("failed to update subscription: %w", err)
	}
	s.logger.Info("subscription_updated", zap.String("id", id))
	return existing, nil
}

func (s *subscriptionService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return repository.ErrNotFound
		}
		return fmt.Errorf("failed to delete subscription: %w", err)
	}
	s.logger.Info("subscription_deleted", zap.String("id", id))
	return nil
}

func (s *subscriptionService) GetAll(ctx context.Context, filter repository.SubscriptionFilter) ([]*model.Subscription, int64, error) {
	return s.repo.GetAll(ctx, filter)
}

func (s *subscriptionService) GetSum(ctx context.Context, filter repository.SumFilter) (int, error) {
	return s.repo.GetSum(ctx, filter)
}
