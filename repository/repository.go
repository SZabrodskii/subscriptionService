package repository

import (
	"context"
	"errors"
	"fmt"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"subService/model"
)

var ErrNotFound = errors.New("subscription not found")

func Provide() fx.Option {
	return fx.Provide(NewSubscriptionRepository)

}

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *model.Subscription) error
	GetByID(ctx context.Context, id string) (*model.Subscription, error)
	Update(ctx context.Context, sub *model.Subscription) error
	Delete(ctx context.Context, id string) error
	GetAll(ctx context.Context, filter SubscriptionFilter) ([]*model.Subscription, int64, error)
	GetSum(ctx context.Context, filter SumFilter) (int, error)
}

type PostgresSubscriptionRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewSubscriptionRepository(db *gorm.DB, logger *zap.Logger) SubscriptionRepository {
	return &PostgresSubscriptionRepository{
		db:     db,
		logger: logger,
	}
}

func (r *PostgresSubscriptionRepository) Create(ctx context.Context, sub *model.Subscription) error {
	return r.db.WithContext(ctx).Create(sub).Error
}

func (r *PostgresSubscriptionRepository) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	var sub model.Subscription
	err := r.db.WithContext(ctx).First(&sub, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}
	return &sub, nil
}

func (r *PostgresSubscriptionRepository) Update(ctx context.Context, sub *model.Subscription) error {
	tx := r.db.WithContext(ctx).Save(sub)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresSubscriptionRepository) Delete(ctx context.Context, id string) error {
	tx := r.db.WithContext(ctx).Delete(&model.Subscription{}, "id = ?", id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresSubscriptionRepository) GetAll(ctx context.Context, filter SubscriptionFilter) ([]*model.Subscription, int64, error) {
	var subs []*model.Subscription
	query := r.db.WithContext(ctx).Model(&model.Subscription{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.ServiceName != "" {
		query = query.Where("service_name = ?", filter.ServiceName)
	}
	if !filter.From.IsZero() {
		query = query.Where("(end_date IS NULL OR end_date >= date_trunc('month', ?))", filter.From)
	}
	if !filter.To.IsZero() {
		query = query.Where("start_date <= date_trunc('month', ?)", filter.To)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count subscriptions: %w", err)
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	size := filter.PageSize
	if size <= 0 || size > 200 {
		size = 20
	}
	offset := (page - 1) * size

	if err := query.Order("created_at DESC").Limit(size).Offset(offset).Find(&subs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get subscriptions: %w", err)
	}

	return subs, total, nil
}

func (r *PostgresSubscriptionRepository) GetSum(ctx context.Context, filter SumFilter) (int, error) {
	if filter.From.IsZero() || filter.To.IsZero() {
		return 0, fmt.Errorf("from/to are required")
	}

	sql := `
WITH params AS (
  SELECT date_trunc('month', @from::date) AS f, date_trunc('month', @to::date) AS t
),
base AS (
  SELECT s.id, s.user_id, s.service_name, s.price,
         date_trunc('month', s.start_date) AS s,
         date_trunc('month', COALESCE(s.end_date, (SELECT t FROM params))) AS e
  FROM subscriptions s
),
filt AS (
  SELECT b.*
  FROM base b, params p
  WHERE b.s <= p.t
    AND b.e >= p.f
    %s
),
months AS (
  SELECT f.id, f.price,
         COUNT(*)::int AS m
  FROM filt f, params p,
       generate_series(
         GREATEST(f.s, p.f),
         LEAST(f.e, p.t),
         interval '1 month'
       ) AS mon
  GROUP BY f.id, f.price
)
SELECT COALESCE(SUM(price * m), 0) AS sum FROM months;
`
	where := ""
	args := map[string]interface{}{
		"from": filter.From.Format("2006-01-02"),
		"to":   filter.To.Format("2006-01-02"),
	}
	if filter.UserID != "" {
		where += " AND b.user_id = @user_id"
		args["user_id"] = filter.UserID
	}
	if filter.ServiceName != "" {
		where += " AND b.service_name = @service_name"
		args["service_name"] = filter.ServiceName
	}

	raw := fmt.Sprintf(sql, where)
	var sum int
	tx := r.db.WithContext(ctx).Raw(raw, args).Scan(&sum)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to get sum: %w", tx.Error)
	}
	return sum, nil
}
