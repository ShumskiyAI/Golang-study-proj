package delivery

import (
	"net/http"

	"subscription-service/internal/domain"
	"subscription-service/internal/usecase"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SubscriptionHandler struct {
	uc     *usecase.SubscriptionUseCase
	logger *zap.Logger
}

func NewSubscriptionHandler(uc *usecase.SubscriptionUseCase, logger *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		uc:     uc,
		logger: logger,
	}
}

// Create создает новую подписку
// @Summary Создание подписки
// @Description Создает новую запись о подписке
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body domain.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} domain.Subscription
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req domain.CreateSubscriptionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Ошибка валидации запроса на создание подписки",
			zap.Error(err))
		NewErrorResponse(c, http.StatusBadRequest, "Неверный формат запроса", err.Error())
		return
	}

	sub, err := h.uc.Create(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Ошибка создания подписки",
			zap.Error(err))
		NewErrorResponse(c, http.StatusInternalServerError, "Ошибка создания подписки", err.Error())
		return
	}

	NewCreatedResponse(c, sub)
}

// GetByID получает подписку по ID
// @Summary Получение подписки
// @Description Возвращает подписку по её идентификатору
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	sub, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("Ошибка получения подписки",
			zap.Error(err),
			zap.String("subscription_id", id))

		if err.Error() == "неверный формат UUID подписки: "+id {
			NewErrorResponse(c, http.StatusBadRequest, "Неверный формат UUID", err.Error())
			return
		}

		NewErrorResponse(c, http.StatusNotFound, "Подписка не найдена", err.Error())
		return
	}

	NewSuccessResponse(c, sub)
}

// Update обновляет подписку
// @Summary Обновление подписки
// @Description Обновляет существующую подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID подписки"
// @Param request body domain.UpdateSubscriptionRequest true "Данные для обновления"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req domain.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Ошибка валидации запроса на обновление",
			zap.Error(err),
			zap.String("subscription_id", id))
		NewErrorResponse(c, http.StatusBadRequest, "Неверный формат запроса", err.Error())
		return
	}

	sub, err := h.uc.Update(c.Request.Context(), id, req)
	if err != nil {
		h.logger.Error("Ошибка обновления подписки",
			zap.Error(err),
			zap.String("subscription_id", id))

		if err.Error() == "неверный формат UUID подписки: "+id {
			NewErrorResponse(c, http.StatusBadRequest, "Неверный формат UUID", err.Error())
			return
		}

		NewErrorResponse(c, http.StatusInternalServerError, "Ошибка обновления подписки", err.Error())
		return
	}

	NewSuccessResponse(c, sub)
}

// Delete удаляет подписку
// @Summary Удаление подписки
// @Description Удаляет подписку по идентификатору
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		h.logger.Error("Ошибка удаления подписки",
			zap.Error(err),
			zap.String("subscription_id", id))

		if err.Error() == "неверный формат UUID подписки: "+id {
			NewErrorResponse(c, http.StatusBadRequest, "Неверный формат UUID", err.Error())
			return
		}

		NewErrorResponse(c, http.StatusInternalServerError, "Ошибка удаления подписки", err.Error())
		return
	}

	NewSuccessResponse(c, gin.H{"message": "Подписка успешно удалена"})
}

// List возвращает список подписок
// @Summary Список подписок
// @Description Возвращает список подписок с пагинацией
// @Tags subscriptions
// @Produce json
// @Param limit query int false "Количество записей (по умолчанию 10, максимум 100)"
// @Param offset query int false "Смещение"
// @Success 200 {object} SuccessResponse
// @Failure 500 {object} ErrorResponse
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(c *gin.Context) {
	var req domain.ListSubscriptionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn("Ошибка валидации параметров запроса",
			zap.Error(err))
		NewErrorResponse(c, http.StatusBadRequest, "Неверные параметры запроса", err.Error())
		return
	}

	subscriptions, err := h.uc.List(c.Request.Context(), req.Limit, req.Offset)
	if err != nil {
		h.logger.Error("Ошибка получения списка подписок",
			zap.Error(err))
		NewErrorResponse(c, http.StatusInternalServerError, "Ошибка получения списка подписок", err.Error())
		return
	}

	NewSuccessResponse(c, subscriptions)
}

// TotalCost вычисляет суммарную стоимость подписок за период
// @Summary Суммарная стоимость
// @Description Вычисляет суммарную стоимость всех подписок за выбранный период
// @Tags reports
// @Produce json
// @Param user_id query string false "UUID пользователя (опционально)"
// @Param service_name query string false "Название сервиса (опционально)"
// @Param start_date query string true "Дата начала периода (MM-YYYY)"
// @Param end_date query string true "Дата окончания периода (MM-YYYY)"
// @Success 200 {object} domain.TotalCostResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /subscriptions/total-cost [get]
func (h *SubscriptionHandler) TotalCost(c *gin.Context) {
	var req domain.TotalCostRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn("Ошибка валидации параметров запроса для расчета стоимости",
			zap.Error(err))
		NewErrorResponse(c, http.StatusBadRequest, "Неверные параметры запроса", err.Error())
		return
	}

	total, err := h.uc.TotalCost(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Ошибка расчета суммарной стоимости",
			zap.Error(err))
		NewErrorResponse(c, http.StatusInternalServerError, "Ошибка расчета суммарной стоимости", err.Error())
		return
	}

	c.JSON(http.StatusOK, domain.TotalCostResponse{
		TotalCost: total,
	})
}
