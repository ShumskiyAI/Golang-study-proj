package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"uptime-monitor/internal/handlers"
	"uptime-monitor/internal/storage"
	"uptime-monitor/internal/worker"
)

func main() {
	store := storage.NewMonitorService()
	workerPool := worker.NewWorkerPool(5)
	sched := worker.NewScheduler(store, workerPool)
	h := handlers.NewHandlers(store, sched)

	mux := http.NewServeMux()
	mux.HandleFunc("/monitors", h.MonitorHandler())
	mux.HandleFunc("/monitors/{id}", h.MonitorHandlerByID())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Сервер запущен на %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}()

	<-stop
	log.Println("Получен сигнал остановки. Начинаю graceful shutdown")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	done := make(chan struct{})

	go func() {
		log.Println("1. Останавливаю HTTP сервер (прекращаю принимать новые соединения)...")
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Ошибка остановки сервера: %v", err)
		} else {
			log.Println("HTTP сервер остановлен")
		}

		log.Println("2. Останавливаю Scheduler")
		sched.Stop()
		log.Println("Scheduler остановлен")

		log.Println("3. Ожидаю завершения текущих проверок и останавливаю Worker Pool")

		select {
		case <-time.After(5 * time.Second):
			log.Println("Предоставлено дополнительное время для завершения текущих проверок")
		case <-shutdownCtx.Done():
			log.Println("Таймаут graceful shutdown, принудительная остановка")
		}

		workerCtx, workerCancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer workerCancel()

		workerDone := make(chan struct{})
		go func() {
			workerPool.Stop()
			close(workerDone)
		}()

		select {
		case <-workerDone:
			log.Println("Worker Pool остановлен")
		case <-workerCtx.Done():
			log.Println("Worker Pool: таймаут, принудительная остановка")
		}

		close(done)
	}()

	select {
	case <-done:
		log.Println("Graceful shutdown завершён успешно")
		log.Println("Программа завершена корректно")
	case <-shutdownCtx.Done():
		log.Println("Graceful shutdown превысил таймаут, принудительное завершение")
		log.Println("Программа завершена с таймаутом")
	}
}
