package domain

import (
	"time"

	"github.com/google/uuid"
)

// основная модель подписки
type Subscription struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ServiceName string     `json:"service_name" db:"service_name"`
	Price       int        `json:"price" db:"price"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	StartDate   time.Time  `json:"start_date" db:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty" db:"end_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// запрос на создание подписки
type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" binding:"required" example:"Yandex Plus"`
	Price       int     `json:"price" binding:"required,min=0" example:"400"`
	UserID      string  `json:"user_id" binding:"required,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string  `json:"start_date" binding:"required" example:"07-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2025"`
}

// запрос на обновление подписки
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" example:"Yandex Plus Updated"`
	Price       *int    `json:"price,omitempty" example:"500"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2026"`
}

// запрос на подсчет стоимости
type TotalCostRequest struct {
	UserID      *string `form:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	ServiceName *string `form:"service_name" example:"Yandex Plus"`
	StartDate   string  `form:"start_date" binding:"required" example:"01-2025"`
	EndDate     string  `form:"end_date" binding:"required" example:"12-2025"`
}

// запрос на получение списка подписок
type ListSubscriptionsRequest struct {
	Limit  int `form:"limit" binding:"omitempty,min=1,max=100" example:"10"`
	Offset int `form:"offset" binding:"omitempty,min=0" example:"0"`
}

// ответ с суммарной стоимостью
type TotalCostResponse struct {
	TotalCost int `json:"total_cost" example:"1200"`
}
