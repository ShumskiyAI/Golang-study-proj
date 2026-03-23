package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"subscription-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

type SubscriptionRepository struct {
	db     *sqlx.DB
	logger *zap.Logger
}

func NewSubscriptionRepository(db *sqlx.DB, logger *zap.Logger) *SubscriptionRepository {
	return &SubscriptionRepository{
		db:     db,
		logger: logger,
	}
}

// создает новую подписку
func (r *SubscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(ctx, query,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate,
		sub.CreatedAt, sub.UpdatedAt)

	if err != nil {
		r.logger.Error("Ошибка создания подписки в БД",
			zap.Error(err),
			zap.String("user_id", sub.UserID.String()))
		return fmt.Errorf("ошибка создания подписки: %w", err)
	}

	r.logger.Debug("Подписка создана в БД",
		zap.String("subscription_id", sub.ID.String()),
		zap.String("service_name", sub.ServiceName))

	return nil
}

// получает подписку по ID
func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	query := `SELECT * FROM subscriptions WHERE id = $1`

	var sub domain.Subscription
	err := r.db.GetContext(ctx, &sub, query, id)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("подписка с ID %s не найдена", id)
		}
		r.logger.Error("Ошибка получения подписки из БД",
			zap.Error(err),
			zap.String("subscription_id", id.String()))
		return nil, fmt.Errorf("ошибка получения подписки: %w", err)
	}

	return &sub, nil
}

// обновляет подписку
func (r *SubscriptionRepository) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("нет полей для обновления")
	}

	updates["updated_at"] = time.Now()

	setValues := make([]string, 0, len(updates))
	args := make([]interface{}, 0, len(updates)+1)
	argIndex := 1

	for field, value := range updates {
		setValues = append(setValues, fmt.Sprintf("%s = $%d", field, argIndex))
		args = append(args, value)
		argIndex++
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE subscriptions SET %s WHERE id = $%d",
		strings.Join(setValues, ", "), argIndex)

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		r.logger.Error("Ошибка обновления подписки",
			zap.Error(err),
			zap.String("subscription_id", id.String()))
		return fmt.Errorf("ошибка обновления подписки: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества обновленных записей: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("подписка с ID %s не найдена", id)
	}

	r.logger.Debug("Подписка обновлена",
		zap.String("subscription_id", id.String()),
		zap.Any("updates", updates))

	return nil
}

// удаляет подписку
func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Error("Ошибка удаления подписки",
			zap.Error(err),
			zap.String("subscription_id", id.String()))
		return fmt.Errorf("ошибка удаления подписки: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества удаленных записей: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("подписка с ID %s не найдена", id)
	}

	r.logger.Debug("Подписка удалена",
		zap.String("subscription_id", id.String()))

	return nil
}

// возвращает список подписок
func (r *SubscriptionRepository) List(ctx context.Context, limit, offset int) ([]domain.Subscription, error) {
	query := `SELECT * FROM subscriptions ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	var subscriptions []domain.Subscription
	err := r.db.SelectContext(ctx, &subscriptions, query, limit, offset)
	if err != nil {
		r.logger.Error("Ошибка получения списка подписок",
			zap.Error(err))
		return nil, fmt.Errorf("ошибка получения списка подписок: %w", err)
	}

	return subscriptions, nil
}

// вычисляет суммарную стоимость подписок за период
func (r *SubscriptionRepository) TotalCost(ctx context.Context, userID, serviceName *string, startDate, endDate time.Time) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE start_date <= $2 
        AND (end_date IS NULL OR end_date >= $1)
	`
	args := []interface{}{endDate, startDate}
	argIndex := 3

	if userID != nil && *userID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *userID)
		argIndex++
	}

	if serviceName != nil && *serviceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argIndex)
		args = append(args, *serviceName)
	}

	var total int
	err := r.db.GetContext(ctx, &total, query, args...)
	if err != nil {
		r.logger.Error("Ошибка вычисления суммарной стоимости",
			zap.Error(err))
		return 0, fmt.Errorf("ошибка вычисления суммарной стоимости: %w", err)
	}

	r.logger.Debug("Вычислена суммарная стоимость",
		zap.Int("total_cost", total),
		zap.Any("user_id", userID),
		zap.Any("service_name", serviceName),
		zap.Time("start_date", startDate),
		zap.Time("end_date", endDate))

	return total, nil
}
