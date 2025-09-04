package repository

import (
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
	Create(sub *model.Subscription) error
	GetByID(id string) (*model.Subscription, error)
	Update(sub *model.Subscription) error
	Delete(id string) error
	GetAll(filter SubscriptionFilter) ([]*model.Subscription, int64, error)
	GetSum(filter SumFilter) (int, error)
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

func (r *PostgresSubscriptionRepository) Create(sub *model.Subscription) error {
	return r.db.Create(sub).Error
}

func (r *PostgresSubscriptionRepository) GetByID(id string) (*model.Subscription, error) {
	var sub model.Subscription
	err := r.db.First(&sub, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}
	return &sub, nil
}

func (r *PostgresSubscriptionRepository) Update(sub *model.Subscription) error {
	tx := r.db.Save(sub)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresSubscriptionRepository) Delete(id string) error {
	tx := r.db.Delete(&model.Subscription{}, "id = ?", id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresSubscriptionRepository) GetAll(filter SubscriptionFilter) ([]*model.Subscription, int64, error) {
	var subs []*model.Subscription
	query := r.db.Model(&model.Subscription{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.ServiceName != "" {
		query = query.Where("service_name = ?", filter.ServiceName)
	}
	if !filter.From.IsZero() && !filter.To.IsZero() {
		query = query.Where(`
			start_date <= date_trunc('month', ?) AND
			(end_date IS NULL OR end_date >= date_trunc('month', ?))`,
			filter.To, filter.From)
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

func (r *PostgresSubscriptionRepository) GetSum(filter SumFilter) (int, error) {
	if filter.From.IsZero() || filter.To.IsZero() {
		return 0, fmt.Errorf("from/to are required")
	}

	sql := `
WITH params AS (
  SELECT date_trunc('month', @from::date) AS f, date_trunc('month', @to::date) AS t
),
base AS (
  SELECT s.id, s.price,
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
	where := "1=1"
	args := map[string]interface{}{
		"from": filter.From.Format("2006-01-02"),
		"to":   filter.To.Format("2006-01-02"),
	}
	if filter.UserID != "" {
		where += " AND user_id = @user_id"
		args["user_id"] = filter.UserID
	}
	if filter.ServiceName != "" {
		where += " AND service_name = @service_name"
		args["service_name"] = filter.ServiceName
	}

	raw := fmt.Sprintf(sql, where)
	var sum int
	tx := r.db.Raw(raw, args).Scan(&sum)
	if tx.Error != nil {
		return 0, fmt.Errorf("failed to get sum: %w", tx.Error)
	}
	return sum, nil
}
