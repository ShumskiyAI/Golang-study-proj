package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"uptime-monitor/internal/models"
	"uptime-monitor/internal/storage"
	"uptime-monitor/internal/worker"
)

type Handlers struct {
	storage   *storage.MonitorService
	scheduler *worker.Scheduler
}

func NewHandlers(storage *storage.MonitorService, scheduler *worker.Scheduler) *Handlers {
	return &Handlers{
		storage:   storage,
		scheduler: scheduler,
	}
}

// POST /monitors — Создать монитор
func (h *Handlers) CreateMonitor(w http.ResponseWriter, r *http.Request) {
	var input struct {
		URL      string `json:"url"`
		Interval int    `json:"interval"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Println("err decode from JSON")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if strings.Contains(input.URL, " ") {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	// URL обязателен и должен начинаться с http:// или https://
	if !strings.HasPrefix(input.URL, "http://") && !strings.HasPrefix(input.URL, "https://") {
		http.Error(w, "URL is incorrect", http.StatusBadRequest)
		return
	}

	// interval > 0
	if input.Interval <= 0 {
		http.Error(w, "incorrect waiting interval", http.StatusBadRequest)
		return
	}

	createdMonitor := h.storage.CreateMonitor(input.URL, input.Interval)
	h.scheduler.AddMonitor(createdMonitor)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdMonitor); err != nil {
		log.Println("err encode to JSON")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
}

// GET /monitors — Список (без истории)
func (h *Handlers) ListMonitor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	monitors := h.storage.GetAllMonitors()

	monitorSummaries := make([]models.MonitorSummary, len(monitors))
	for i, monitor := range monitors {
		monitorSummaries[i] = models.MonitorSummary{
			ID:             monitor.ID,
			URL:            monitor.URL,
			Interval:       monitor.Interval,
			Status:         monitor.Status,
			LastCheck:      monitor.LastCheck,
			ResponseTimeMS: monitor.ResponseTimeMS,
		}
	}

	if err := json.NewEncoder(w).Encode(monitorSummaries); err != nil {
		log.Println("err encode to JSON")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GET /monitors/{id} — По ID (с историей)
func (h *Handlers) GetMonitorByID(w http.ResponseWriter, r *http.Request, id int64) {
	monitor, found := h.storage.GetMonitorByID(id)
	if !found {
		http.Error(w, "invalid ID or ID isn't exist", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(monitor); err != nil {
		log.Println("err encode to JSON")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// DELETE /monitors/{id} — Удалить
func (h *Handlers) DeleteMonitorByID(w http.ResponseWriter, r *http.Request, id int64) {
	deleted := h.storage.DeleteMonitorByID(id)
	if !deleted {
		http.Error(w, "invalid ID or ID isn't exist", http.StatusNotFound)
		return
	}

	h.scheduler.RemoveMonitor(id)

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) MonitorHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.CreateMonitor(w, r)
		case http.MethodGet:
			h.ListMonitor(w, r)
		default:
			http.Error(w, "status method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (h *Handlers) MonitorHandlerByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, " ") {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}

		path := strings.Trim(r.URL.Path, "/")
		parts := strings.Split(path, "/")

		if len(parts) != 2 || parts[0] != "monitors" {
			http.Error(w, "invalid path", http.StatusNotFound)
			return
		}

		id, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			http.Error(w, "invalid ID", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.GetMonitorByID(w, r, id)
		case http.MethodDelete:
			h.DeleteMonitorByID(w, r, id)
		default:
			http.Error(w, "status method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
