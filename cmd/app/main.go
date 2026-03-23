package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"subscription-service/internal/config"
	"subscription-service/internal/delivery"
	"subscription-service/internal/logger"
	"subscription-service/internal/repository"
	"subscription-service/internal/usecase"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// @title Subscription Service API
// @version 1.0
// @description REST сервис для управления онлайн подписками пользователей
// @host localhost:8080
// @BasePath /api/v1
func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	logger, err := logger.InitLogger(cfg.Logger.Level, cfg.Logger.Format)
	if err != nil {
		log.Fatalf("Ошибка инициализации логгера: %v", err)
	}
	defer logger.Sync()

	logger.Info("Запуск сервиса управления подписками")

	db, err := repository.NewPostgresDB(cfg.Database, logger)
	if err != nil {
		logger.Fatal("Ошибка подключения к базе данных",
			zap.Error(err))
	}
	defer db.Close()

	logger.Info("Успешное подключение к базе данных")

	if err := repository.RunMigrations(cfg.Database, logger); err != nil {
		logger.Fatal("Ошибка выполнения миграций",
			zap.Error(err))
	}

	logger.Info("Миграции выполнены успешно")

	subscriptionRepo := repository.NewSubscriptionRepository(db, logger)

	subscriptionUsecase := usecase.NewSubscriptionUseCase(subscriptionRepo, logger)

	subscriptionHandler := delivery.NewSubscriptionHandler(subscriptionUsecase, logger)

	router := delivery.SetupRouter(subscriptionHandler, logger)

	srv := &http.Server{
		Addr:         cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		logger.Info("Запуск HTTP сервера",
			zap.String("address", cfg.Server.Port))

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Ошибка запуска сервера",
				zap.Error(err))
		}
	}()

	time.Sleep(1 * time.Second)

	logger.Info("Сервер успешно запущен и принимает запросы",
		zap.String("url", "http://localhost"+cfg.Server.Port))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Получен сигнал завершения, graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Ошибка при завершении сервера",
			zap.Error(err))
	}

	logger.Info("Сервис остановлен")
}
