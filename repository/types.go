package repository

import (
	"time"
)

type Pagination struct {
	Page     int
	PageSize int
}

type SubscriptionFilter struct {
	UserID      string
	ServiceName string
	From        time.Time
	To          time.Time
	Pagination
}

type SumFilter struct {
	UserID      string
	ServiceName string
	From        time.Time
	To          time.Time
}
