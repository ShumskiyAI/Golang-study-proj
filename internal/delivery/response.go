package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// структура для ответа с ошибкой
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// структура для успешного ответа
type SuccessResponse struct {
	Data interface{} `json:"data,omitempty"`
}

// отправляет ошибку клиенту
func NewErrorResponse(c *gin.Context, statusCode int, message string, details ...string) {
	resp := ErrorResponse{
		Error: message,
	}
	if len(details) > 0 {
		resp.Details = details[0]
	}
	c.JSON(statusCode, resp)
}

// отправляет успешный ответ
func NewSuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, SuccessResponse{
		Data: data,
	})
}

// отправляет ответ при создании ресурса
func NewCreatedResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, data)
}
