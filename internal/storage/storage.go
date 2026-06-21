package storage

import (
	"sync"
	"uptime-monitor/internal/models"
)

type MonitorService struct {
	Monitors []models.Monitor
	nextId   int64
	mu       sync.RWMutex
}

func NewMonitorService() *MonitorService {
	return &MonitorService{
		Monitors: make([]models.Monitor, 0),
		nextId:   1,
	}
}

// POST /monitors — Создать монитор
func (ms *MonitorService) CreateMonitor(url string, interval int) models.Monitor {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	monitor := models.Monitor{
		ID:       ms.nextId,
		URL:      url,
		Interval: interval,
		Status:   "active",
	}

	ms.nextId++
	ms.Monitors = append(ms.Monitors, monitor)

	return monitor
}

// GET /monitors — Список
func (ms *MonitorService) GetAllMonitors() []models.Monitor {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	if ms.Monitors == nil {
		return []models.Monitor{}
	}

	monitors := make([]models.Monitor, len(ms.Monitors))
	copy(monitors, ms.Monitors)
	return monitors
}

// GET /monitors/{id} — По ID
func (ms *MonitorService) GetMonitorByID(id int64) (models.Monitor, bool) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	for _, monitor := range ms.Monitors {
		if monitor.ID == id {
			return monitor, true
		}
	}
	return models.Monitor{}, false
}

// DELETE /monitors/{id} — Удалить
func (ms *MonitorService) DeleteMonitorByID(id int64) bool {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	for index, monitor := range ms.Monitors {
		if monitor.ID == id {
			ms.Monitors = append(ms.Monitors[:index], ms.Monitors[index+1:]...)
			if len(ms.Monitors) == 0 {
				ms.Monitors = nil
			}
			return true
		}
	}
	return false
}

func (ms *MonitorService) UpdateMonitor(updated models.Monitor) bool {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	for i, existing := range ms.Monitors {
		if existing.ID == updated.ID {
			merged := existing

			if updated.URL != "" {
				merged.URL = updated.URL
			}
			if updated.Interval != 0 {
				merged.Interval = updated.Interval
			}
			if updated.Status != "" {
				merged.Status = updated.Status
			}
			if !updated.LastCheck.IsZero() {
				merged.LastCheck = updated.LastCheck
			}
			if updated.ResponseTimeMS != 0 {
				merged.ResponseTimeMS = updated.ResponseTimeMS
			}
			if updated.History != nil {
				merged.History = updated.History
			}

			ms.Monitors[i] = merged
			return true
		}
	}
	return false
}
