package handler

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"net/http"
	"strconv"
	"subService/model"
	"subService/repository"
	"subService/service"
	"subService/utils"
)

func Provide() fx.Option {
	return fx.Provide(NewSubscriptionHandler)
}

type SubscriptionHandler struct {
	service service.SubscriptionServiceInterface
	months  utils.MonthParser
	logger  *zap.Logger
}

func NewSubscriptionHandler(service service.SubscriptionServiceInterface, months utils.MonthParser, logger *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{service: service, months: months, logger: logger}
}

func (h *SubscriptionHandler) Register(r *gin.Engine) {
	grp := r.Group("/api/v1/subscriptions")
	grp.POST("", h.Create)
	grp.GET("/:id", h.GetByID)
	grp.PUT("/:id", h.Update)
	grp.DELETE("/:id", h.Delete)
	grp.GET("", h.GetAll)

	r.GET("/api/v1/summary", h.GetSum)
}

// Create
// @Summary Create subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body  service.CreateSubscriptionRequest true "Subscription to create"
// @Success 201 {object} model.SubscriptionResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	var req service.CreateSubscriptionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	sub, err := h.service.Create(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
			return
		}
		h.logger.Error("create_subscription_failed", zap.Error(err), zap.Any("req", req))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, sub.ToResponse())
}

// GetByID
// @Summary Get subscription by ID
// @Tags subscriptions
// @Param id path string true "Subscription ID"
// @Success 200 {object} model.SubscriptionResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	sub, err := h.service.GetByID(ctx, id)
	if err != nil {
		h.logger.Error("get_subscription_failed", zap.Error(err), zap.String("id", id))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}
	if sub == nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "subscription not found"})
		return
	}
	c.JSON(http.StatusOK, sub.ToResponse())
}

// Update
// @Summary Update subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body service.UpdateSubscriptionRequest true "Fields to update"
// @Success 200 {object} model.SubscriptionResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	var req service.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}
	sub, err := h.service.Update(ctx, id, req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "subscription not found"})
			return
		}
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
			return
		}
		h.logger.Error("update_subscription_failed", zap.Error(err), zap.String("id", id), zap.Any("req", req))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, sub.ToResponse())
}

// Delete
// @Summary Delete subscription
// @Tags subscriptions
// @Param id path string true "Subscription ID"
// @Success 204 "No Content"
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	err := h.service.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "subscription not found"})
			return
		}
		h.logger.Error("delete_subscription_failed", zap.Error(err), zap.String("id", id))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// GetAll
// @Summary List subscriptions
// @Tags subscriptions
// @Param user_id query string false "Filter by user ID"
// @Param service_name query string false "Filter by service name"
// @Param from query string false "Filter from YYYY-MM or MM-YYYY (overlap)"
// @Param to query string false "Filter to YYYY-MM or MM-YYYY (overlap)"
// @Param page query int false "Page number (default 1)"
// @Param page_size query int false "Page size (default 20, max 200)"
// @Header 200 {integer} X-Total-Count "Total items"
// @Success 200 {array} model.SubscriptionResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /subscriptions [get]
func (h *SubscriptionHandler) GetAll(c *gin.Context) {
	ctx := c.Request.Context()
	var filter repository.SubscriptionFilter
	filter.UserID = c.Query("user_id")
	filter.ServiceName = c.Query("service_name")

	if v := c.Query("from"); v != "" {
		t, err := h.months.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid 'from' format (use YYYY-MM, MM-YYYY or YYYY-MM-DD)"})
			return
		}
		filter.From = t
	}
	if v := c.Query("to"); v != "" {
		t, err := h.months.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid 'to' format (use YYYY-MM, MM-YYYY or YYYY-MM-DD)"})
			return
		}
		filter.To = t
	}
	if !filter.From.IsZero() && !filter.To.IsZero() && filter.From.After(filter.To) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "'from' must be <= 'to'"})
		return
	}

	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			filter.Page = v
		}
	}
	if s := c.Query("page_size"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			filter.PageSize = v
		}
	}

	subs, total, err := h.service.GetAll(ctx, filter)
	if err != nil {
		h.logger.Error("get_subscriptions_failed", zap.Error(err), zap.Any("filter", filter))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.Header("X-Total-Count", fmt.Sprintf("%d", total))

	resp := make([]model.SubscriptionResponse, len(subs))
	for i, sub := range subs {
		resp[i] = sub.ToResponse()
	}
	c.JSON(http.StatusOK, resp)
}

// GetSum
// @Summary Summary of subscriptions
// @Tags subscriptions
// @Param user_id query string false "Filter by user ID"
// @Param service_name query string false "Filter by service name"
// @Param from query string true "Start period YYYY-MM or MM-YYYY"
// @Param to query string true "End period YYYY-MM or MM-YYYY"
// @Success 200 {object} map[string]int
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /summary [get]
func (h *SubscriptionHandler) GetSum(c *gin.Context) {
	ctx := c.Request.Context()
	var filter repository.SumFilter
	filter.UserID = c.Query("user_id")
	filter.ServiceName = c.Query("service_name")

	var err error
	fromStr := c.Query("from")
	toStr := c.Query("to")
	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "from and to are required"})
		return
	}
	filter.From, err = h.months.Parse(fromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid 'from' format"})
		return
	}
	filter.To, err = h.months.Parse(toStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid 'to' format"})
		return
	}

	if filter.From.After(filter.To) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "'from' must be <= 'to'"})
		return
	}

	sum, err := h.service.GetSum(ctx, filter)
	if err != nil {
		h.logger.Error("get_sum_failed", zap.Error(err), zap.Any("filter", filter))
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sum": sum})
}
