package usecase

import (
	"context"
	"fmt"
	"time"

	"subscription-service/internal/domain"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]domain.Subscription, error)
	TotalCost(ctx context.Context, userID, serviceName *string, startDate, endDate time.Time) (int, error)
}

type SubscriptionUseCase struct {
	repo   SubscriptionRepository
	logger *zap.Logger
}

func NewSubscriptionUseCase(repo SubscriptionRepository, logger *zap.Logger) *SubscriptionUseCase {
	return &SubscriptionUseCase{
		repo:   repo,
		logger: logger,
	}
}

// создает новую подписку
func (uc *SubscriptionUseCase) Create(ctx context.Context, req domain.CreateSubscriptionRequest) (*domain.Subscription, error) {
	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		uc.logger.Error("Неверный формат даты начала",
			zap.Error(err),
			zap.String("start_date", req.StartDate))
		return nil, fmt.Errorf("неверный формат даты начала. Ожидается формат MM-YYYY, получено: %s", req.StartDate)
	}

	var endDate *time.Time
	if req.EndDate != nil && *req.EndDate != "" {
		parsed, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			uc.logger.Error("Неверный формат даты окончания",
				zap.Error(err),
				zap.String("end_date", *req.EndDate))
			return nil, fmt.Errorf("неверный формат даты окончания. Ожидается формат MM-YYYY, получено: %s", *req.EndDate)
		}
		endDate = &parsed

		if endDate.Before(startDate) {
			return nil, fmt.Errorf("дата окончания не может быть раньше даты начала")
		}
	}

	userUUID, err := uuid.Parse(req.UserID)
	if err != nil {
		uc.logger.Error("Неверный формат UUID пользователя",
			zap.Error(err),
			zap.String("user_id", req.UserID))
		return nil, fmt.Errorf("неверный формат UUID пользователя: %s", req.UserID)
	}

	now := time.Now()
	sub := &domain.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userUUID,
		StartDate:   startDate,
		EndDate:     endDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.repo.Create(ctx, sub); err != nil {
		return nil, err
	}

	uc.logger.Info("Создана новая подписка",
		zap.String("subscription_id", sub.ID.String()),
		zap.String("service_name", sub.ServiceName),
		zap.Int("price", sub.Price),
		zap.String("user_id", sub.UserID.String()))

	return sub, nil
}

// получает подписку по ID
func (uc *SubscriptionUseCase) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	subscriptionUUID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("неверный формат UUID подписки: %s", id)
	}

	sub, err := uc.repo.GetByID(ctx, subscriptionUUID)
	if err != nil {
		return nil, err
	}

	return sub, nil
}

// обновляет подписку
func (uc *SubscriptionUseCase) Update(ctx context.Context, id string, req domain.UpdateSubscriptionRequest) (*domain.Subscription, error) {
	subscriptionUUID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("неверный формат UUID подписки: %s", id)
	}

	existing, err := uc.repo.GetByID(ctx, subscriptionUUID)
	if err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})

	if req.ServiceName != nil {
		updates["service_name"] = *req.ServiceName
	}

	if req.Price != nil {
		if *req.Price < 0 {
			return nil, fmt.Errorf("стоимость подписки не может быть отрицательной")
		}
		updates["price"] = *req.Price
	}

	if req.EndDate != nil {
		var endDate *time.Time
		if *req.EndDate != "" {
			parsed, err := time.Parse("01-2006", *req.EndDate)
			if err != nil {
				return nil, fmt.Errorf("неверный формат даты окончания. Ожидается формат MM-YYYY, получено: %s", *req.EndDate)
			}
			endDate = &parsed

			if endDate.Before(existing.StartDate) {
				return nil, fmt.Errorf("дата окончания не может быть раньше даты начала")
			}
		}
		updates["end_date"] = endDate
	}

	if err := uc.repo.Update(ctx, subscriptionUUID, updates); err != nil {
		return nil, err
	}

	updated, err := uc.repo.GetByID(ctx, subscriptionUUID)
	if err != nil {
		return nil, err
	}

	uc.logger.Info("Подписка обновлена",
		zap.String("subscription_id", id),
		zap.Any("updates", updates))

	return updated, nil
}

// удаляет подписку
func (uc *SubscriptionUseCase) Delete(ctx context.Context, id string) error {
	subscriptionUUID, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("неверный формат UUID подписки: %s", id)
	}

	if err := uc.repo.Delete(ctx, subscriptionUUID); err != nil {
		return err
	}

	uc.logger.Info("Подписка удалена",
		zap.String("subscription_id", id))

	return nil
}

// возвращает список подписок
func (uc *SubscriptionUseCase) List(ctx context.Context, limit, offset int) ([]domain.Subscription, error) {
	if limit == 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	subscriptions, err := uc.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	uc.logger.Debug("Получен список подписок",
		zap.Int("count", len(subscriptions)),
		zap.Int("limit", limit),
		zap.Int("offset", offset))

	return subscriptions, nil
}

// вычисляет суммарную стоимость подписок за период
func (uc *SubscriptionUseCase) TotalCost(ctx context.Context, req domain.TotalCostRequest) (int, error) {
	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		uc.logger.Error("Неверный формат даты начала периода",
			zap.Error(err),
			zap.String("start_date", req.StartDate))
		return 0, fmt.Errorf("неверный формат даты начала периода. Ожидается формат MM-YYYY, получено: %s", req.StartDate)
	}

	endDate, err := time.Parse("01-2006", req.EndDate)
	if err != nil {
		uc.logger.Error("Неверный формат даты окончания периода",
			zap.Error(err),
			zap.String("end_date", req.EndDate))
		return 0, fmt.Errorf("неверный формат даты окончания периода. Ожидается формат MM-YYYY, получено: %s", req.EndDate)
	}

	if endDate.Before(startDate) {
		return 0, fmt.Errorf("дата окончания периода не может быть раньше даты начала")
	}

	var userIDPtr *string
	if req.UserID != nil && *req.UserID != "" {
		_, err := uuid.Parse(*req.UserID)
		if err != nil {
			return 0, fmt.Errorf("неверный формат UUID пользователя: %s", *req.UserID)
		}
		userIDPtr = req.UserID
	}

	total, err := uc.repo.TotalCost(ctx, userIDPtr, req.ServiceName, startDate, endDate)
	if err != nil {
		return 0, err
	}

	uc.logger.Info("Вычислена суммарная стоимость подписок",
		zap.Int("total_cost", total),
		zap.String("start_date", req.StartDate),
		zap.String("end_date", req.EndDate),
		zap.Any("user_id", req.UserID),
		zap.Any("service_name", req.ServiceName))

	return total, nil
}
