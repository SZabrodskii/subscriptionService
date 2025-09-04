package service

type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" binding:"required,max=100"`
	Price       int     `json:"price" binding:"required,min=0"`
	UserID      string  `json:"user_id" binding:"required,uuid"`
	StartDate   string  `json:"start_date" binding:"required"`
	EndDate     *string `json:"end_date,omitempty"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" binding:"omitempty,max=100"`
	Price       *int    `json:"price,omitempty" binding:"omitempty,min=0"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
}
