package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"

	"subscriptions/internal/model"
	"subscriptions/internal/repository"
)

type SubscriptionHandler struct {
	repo *repository.Repository
}

func NewSubscriptionHandler(repo *repository.Repository) *SubscriptionHandler {
	return &SubscriptionHandler{repo: repo}
}

// Вспомогательные DTO
type createSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required"`
	Price       int    `json:"price" binding:"required,min=1"`
	UserID      string `json:"user_id" binding:"required,uuid"`
	StartDate   string `json:"start_date" binding:"required"` // "MM-YYYY"
	EndDate     string `json:"end_date,omitempty"`            // "MM-YYYY", optional
}

type updateSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required"`
	Price       int    `json:"price" binding:"required,min=1"`
	UserID      string `json:"user_id" binding:"required,uuid"`
	StartDate   string `json:"start_date" binding:"required"`
	EndDate     string `json:"end_date,omitempty"`
}

type costQuery struct {
	UserID      string `form:"user_id" binding:"omitempty,uuid"`
	ServiceName string `form:"service_name"`
	PeriodStart string `form:"period_start" binding:"required"` // "MM-YYYY"
	PeriodEnd   string `form:"period_end" binding:"required"`   // "MM-YYYY"
}

type listQuery struct {
	UserID      string `form:"user_id" binding:"omitempty,uuid"`
	ServiceName string `form:"service_name"`
	Limit       int    `form:"limit,default=20" binding:"min=1,max=100"`
	Offset      int    `form:"offset,default=0" binding:"min=0"`
}

func parseMonthYear(s string) (time.Time, error) {
	return model.ParseMonthYear(s)
}

// @Summary     Создание подписки
// @Tags        subscriptions
// @Accept      json
// @Produce     json
// @Param       subscription body createSubscriptionRequest true "Данные подписки"
// @Success     201 {object} model.Subscription
// @Failure     400,500 {object} map[string]string
// @Router      /subscriptions [post]
func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req createSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithError(err).Warn("invalid create request")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uid, err := uuid.Parse(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format, use MM-YYYY"})
		return
	}

	var endDate *time.Time
	if req.EndDate != "" {
		ed, err := parseMonthYear(req.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date format"})
			return
		}
		endDate = &ed
	}

	sub := &model.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      uid,
		StartDate:   startDate,
		EndDate:     endDate,
	}
	if err := h.repo.CreateSubscription(c.Request.Context(), sub); err != nil {
		log.WithError(err).Error("failed to create subscription")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
		return
	}
	log.WithField("id", sub.ID).Info("subscription created")
	c.JSON(http.StatusCreated, sub)
}

// @Summary     Получить подписку по ID
// @Tags        subscriptions
// @Produce     json
// @Param       id path string true "UUID подписки"
// @Success     200 {object} model.Subscription
// @Failure     400,404 {object} map[string]string
// @Router      /subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	sub, err := h.repo.GetSubscription(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}
	c.JSON(http.StatusOK, sub)
}

// @Summary     Список подписок (с фильтрацией)
// @Tags        subscriptions
// @Produce     json
// @Param       user_id query string false "UUID пользователя"
// @Param       service_name query string false "Название сервиса (поиск по подстроке)"
// @Param       limit query int false "Лимит записей" default(20)
// @Param       offset query int false "Смещение" default(0)
// @Success     200 {object} map[string]interface{}
// @Failure     400,500 {object} map[string]string
// @Router      /subscriptions [get]
func (h *SubscriptionHandler) List(c *gin.Context) {
	var q listQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	filter := repository.SubscriptionFilter{
		ServiceName: q.ServiceName,
		Limit:       q.Limit,
		Offset:      q.Offset,
	}
	if q.UserID != "" {
		uid, _ := uuid.Parse(q.UserID)
		filter.UserID = &uid
	}

	subs, total, err := h.repo.ListSubscriptions(c.Request.Context(), filter)
	if err != nil {
		log.WithError(err).Error("failed to list subscriptions")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":  subs,
		"total": total,
		"limit": q.Limit,
		"offset": q.Offset,
	})
}

// @Summary     Обновить подписку
// @Tags        subscriptions
// @Accept      json
// @Produce     json
// @Param       id path string true "UUID подписки"
// @Param       subscription body updateSubscriptionRequest true "Новые данные"
// @Success     200 {object} model.Subscription
// @Failure     400,404,500 {object} map[string]string
// @Router      /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req updateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uid, _ := uuid.Parse(req.UserID)
	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date"})
		return
	}
	var endDate *time.Time
	if req.EndDate != "" {
		ed, err := parseMonthYear(req.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date"})
			return
		}
		endDate = &ed
	}

	sub := &model.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      uid,
		StartDate:   startDate,
		EndDate:     endDate,
	}
	if err := h.repo.UpdateSubscription(c.Request.Context(), sub); err != nil {
		log.WithError(err).Error("update failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update failed"})
		return
	}
	c.JSON(http.StatusOK, sub)
}

// @Summary     Удалить подписку
// @Tags        subscriptions
// @Produce     json
// @Param       id path string true "UUID подписки"
// @Success     204
// @Failure     400,404 {object} map[string]string
// @Router      /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.repo.DeleteSubscription(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary     Суммарная стоимость подписок за период
// @Tags        subscriptions
// @Produce     json
// @Param       user_id query string false "UUID пользователя"
// @Param       service_name query string false "Название сервиса"
// @Param       period_start query string true "Начало периода (MM-YYYY)"
// @Param       period_end query string true "Конец периода (MM-YYYY)"
// @Success     200 {object} map[string]interface{}
// @Failure     400,500 {object} map[string]string
// @Router      /subscriptions/cost [get]
func (h *SubscriptionHandler) Cost(c *gin.Context) {
	var q costQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	periodStart, err := parseMonthYear(q.PeriodStart)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid period_start"})
		return
	}
	periodEnd, err := parseMonthYear(q.PeriodEnd)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid period_end"})
		return
	}
	// Приводим к началу месяца: start - первое число, end - последний день месяца
	periodStart = time.Date(periodStart.Year(), periodStart.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd = time.Date(periodEnd.Year(), periodEnd.Month()+1, 0, 0, 0, 0, 0, time.UTC) // последний день месяца

	filter := repository.CostFilter{
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
		ServiceName: q.ServiceName,
	}
	if q.UserID != "" {
		uid, _ := uuid.Parse(q.UserID)
		filter.UserID = &uid
	}

	subs, err := h.repo.SubscriptionsForCost(c.Request.Context(), filter)
	if err != nil {
		log.WithError(err).Error("cost query failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	totalCost := 0
	for _, sub := range subs {
		// Определяем пересечение месяцев
		start := sub.StartDate
		if start.Before(periodStart) {
			start = periodStart
		}
		end := periodEnd
		if sub.EndDate != nil && sub.EndDate.Before(periodEnd) {
			end = *sub.EndDate
		}
		// количество полных месяцев в пересечении
		months := 0
		if !start.After(end) {
			months = int(end.Year()*12+int(end.Month())) - int(start.Year()*12+int(start.Month())) + 1
		}
		totalCost += months * sub.Price
	}

	log.WithFields(log.Fields{
		"user_id":      q.UserID,
		"service_name": q.ServiceName,
		"period":       q.PeriodStart + " - " + q.PeriodEnd,
		"total":        totalCost,
	}).Info("cost calculated")

	c.JSON(http.StatusOK, gin.H{
		"total_cost": totalCost,
		"currency":   "RUB",
	})
}