package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib"
	
	"subscriptions/internal/model"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(connStr string) (*Repository, error) {
	db, err := sqlx.Connect("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to DB: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	return &Repository{db: db}, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

// CreateSubscription создаёт новую подписку
func (r *Repository) CreateSubscription(ctx context.Context, sub *model.Subscription) error {
	query := `INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date) 
	          VALUES ($1, $2, $3, $4, $5) 
	          RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate,
	).Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt)
}

// GetSubscription возвращает подписку по ID
func (r *Repository) GetSubscription(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	sub := &model.Subscription{}
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at 
	          FROM subscriptions WHERE id = $1`
	err := r.db.GetContext(ctx, sub, query, id)
	return sub, err
}

// ListSubscriptions возвращает список подписок с фильтрацией и пагинацией
func (r *Repository) ListSubscriptions(ctx context.Context, filter SubscriptionFilter) ([]model.Subscription, int, error) {
	where := "WHERE TRUE"
	args := []interface{}{}
	argIdx := 1

	if filter.UserID != nil {
		where += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *filter.UserID)
		argIdx++
	}
	if filter.ServiceName != "" {
		where += fmt.Sprintf(" AND service_name ILIKE $%d", argIdx)
		args = append(args, "%"+filter.ServiceName+"%")
		argIdx++
	}

	// подсчёт общего числа
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM subscriptions %s", where)
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	// выборка с пагинацией
	dataQuery := fmt.Sprintf(`SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at 
	                         FROM subscriptions %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1)
	limit := filter.Limit
	offset := filter.Offset
	args = append(args, limit, offset)

	var subs []model.Subscription
	err := r.db.SelectContext(ctx, &subs, dataQuery, args...)
	return subs, total, err
}

// UpdateSubscription обновляет поля подписки
func (r *Repository) UpdateSubscription(ctx context.Context, sub *model.Subscription) error {
	query := `UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5, updated_at=NOW() 
	          WHERE id=$6 RETURNING updated_at`
	return r.db.QueryRowContext(ctx, query,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.ID,
	).Scan(&sub.UpdatedAt)
}

// DeleteSubscription удаляет подписку по ID
func (r *Repository) DeleteSubscription(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("subscription not found")
	}
	return nil
}

// SubscriptionsForCost возвращает подписки для расчёта стоимости за период
func (r *Repository) SubscriptionsForCost(ctx context.Context, filter CostFilter) ([]model.Subscription, error) {
	// выбираем все подписки, которые пересекаются с периодом
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at 
	          FROM subscriptions 
	          WHERE start_date <= $1 
	            AND (end_date IS NULL OR end_date >= $2)`
	args := []interface{}{filter.PeriodEnd, filter.PeriodStart}
	argIdx := 3

	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *filter.UserID)
		argIdx++
	}
	if filter.ServiceName != "" {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIdx)
		args = append(args, "%"+filter.ServiceName+"%")
		argIdx++
	}
	query += " ORDER BY created_at"

	var subs []model.Subscription
	err := r.db.SelectContext(ctx, &subs, query, args...)
	return subs, err
}

// Вспомогательные типы фильтров
type SubscriptionFilter struct {
	UserID      *uuid.UUID
	ServiceName string
	Limit, Offset int
}

type CostFilter struct {
	UserID      *uuid.UUID
	ServiceName string
	PeriodStart time.Time
	PeriodEnd   time.Time
}