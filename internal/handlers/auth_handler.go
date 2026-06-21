package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"security-jwt/internal/auth"
	"security-jwt/internal/service"

	"golang.org/x/time/rate"
)

type AuthHandler struct {
	authService     *service.AuthService
	registerLimiter *rate.Limiter
	loginLimiter    *rate.Limiter
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService:     authService,
		registerLimiter: rate.NewLimiter(rate.Limit(1), 5),
		loginLimiter:    rate.NewLimiter(rate.Limit(2), 10),
	}
}

func validateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email не может быть пустым")
	}

	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("неверный формат email")
	}

	return nil
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	if !h.registerLimiter.Allow() {
		http.Error(w, "слишком много попыток регистрации", http.StatusTooManyRequests)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "метод не подходит", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ошибка декодирования JSON: %v", err)
		http.Error(w, "некорректный формат запроса", http.StatusBadRequest)
		return
	}

	if err := validateEmail(req.Email); err != nil {
		log.Printf("валидация email: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		http.Error(w, "пароль должен содержать минимум 8 символов", http.StatusBadRequest)
		return
	}

	tokenPair, err := h.authService.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		log.Printf("ошибка регистрации для %s: %v", req.Email, err)

		if err.Error() == "пользователь с таким email уже существует" {
			http.Error(w, "пользователь с таким email уже существует", http.StatusConflict)
			return
		}
		http.Error(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(tokenPair); err != nil {
		log.Printf("ошибка кодирования ответа: %v", err)
		return
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	if !h.loginLimiter.Allow() {
		http.Error(w, "слишком много попыток входа", http.StatusTooManyRequests)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "метод не подходит", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ошибка декодирования JSON: %v", err)
		http.Error(w, "некорректный формат запроса", http.StatusBadRequest)
		return
	}

	tokenPair, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if err.Error() == "пользователь не найден" {
			http.Error(w, "пользователь не найден", http.StatusUnauthorized)
			return
		}
		log.Printf("ошибка входа: %v", err)
		http.Error(w, "неверный логин или пароль", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(tokenPair); err != nil {
		log.Printf("ошибка кодирования ответа: %v", err)
		return
	}
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ошибка декодирования JSON: %v", err)
		http.Error(w, "некорректный формат запроса", http.StatusBadRequest)
		return
	}

	if req.RefreshToken == "" {
		log.Printf("Refresh Token пустой")
		http.Error(w, "некорректный формат запроса", http.StatusBadRequest)
		return
	}

	tokenPair, err := h.authService.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		log.Printf("ошибка обновления токена: %v", err)
		switch {
		case errors.Is(err, fmt.Errorf("пользователь не найден")):
			http.Error(w, "невалидный refresh token", http.StatusUnauthorized)
		case errors.Is(err, fmt.Errorf("Refresh Token истёк")):
			http.Error(w, "токен истек", http.StatusUnauthorized)
		case errors.Is(err, fmt.Errorf("Refresh Token уже отменён")):
			http.Error(w, "токен отозван", http.StatusUnauthorized)
		default:
			log.Printf("internal error: %v", err)
			http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(tokenPair); err != nil {
		log.Printf("ошибка кодирования ответа: %v", err)
		return
	}
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ошибка декодирования JSON: %v", err)
		http.Error(w, "некорректный формат запроса", http.StatusBadRequest)
		return
	}

	if req.RefreshToken == "" {
		log.Printf("Refresh Token пустой")
		http.Error(w, "Refresh Token обязателен", http.StatusBadRequest)
		return
	}

	err := h.authService.Logout(r.Context(), req.RefreshToken)
	if err != nil {
		log.Printf("ошибка logout: %v", err)
		http.Error(w, "не удалось выполнить logout", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "не авторизован", http.StatusUnauthorized)
		return
	}

	email, ok := auth.GetUserEmailFromContext(r.Context())
	if !ok {
		http.Error(w, "не авторизован", http.StatusUnauthorized)
		return
	}

	response := map[string]interface{}{
		"id":    userID,
		"email": email,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("ошибка кодирования: %v", err)
		return
	}

}
