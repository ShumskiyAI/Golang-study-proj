package storage

import (
	"sync"
	"testing"
	"time"
	"uptime-monitor/internal/models"
)

func TestCreateMonitor(t *testing.T) {
	service := NewMonitorService()

	monitor := service.CreateMonitor("https://example.com", 60)

	if monitor.ID != 1 {
		t.Errorf("ожидался ID: 1, получен: %d", monitor.ID)
	}
	if monitor.URL != "https://example.com" {
		t.Errorf("ожидался URL: 'https://example.com', получен: '%s'", monitor.URL)
	}
	if monitor.Interval != 60 {
		t.Errorf("ожидался Interval: 60, получен: %d", monitor.Interval)
	}
	if monitor.Status != "active" {
		t.Errorf("ожидался Status: 'active', получен: '%s'", monitor.Status)
	}

}

func TestGetMonitorByID(t *testing.T) {
	service := NewMonitorService()

	t.Run("получение существующего монитора", func(t *testing.T) {
		created := service.CreateMonitor("https://example.com", 60)

		retrieved, found := service.GetMonitorByID(created.ID)
		if !found {
			t.Fatal("монитор не найден")
		}

		if retrieved.ID != created.ID {
			t.Errorf("ID не совпадают: ожидался %d, получен %d", created.ID, retrieved.ID)
		}
	})

	t.Run("получение несуществующего монитора", func(t *testing.T) {
		_, found := service.GetMonitorByID(999)
		if found {
			t.Error("не должен был найти несуществующий монитор")
		}
	})

	t.Run("получение с нулевым ID", func(t *testing.T) {
		_, found := service.GetMonitorByID(0)
		if found {
			t.Error("не должен был найти монитор с ID 0")
		}
	})
}

func TestGetAllMonitors(t *testing.T) {
	service := NewMonitorService()

	t.Run("пустой список мониторов", func(t *testing.T) {
		monitors := service.GetAllMonitors()
		if len(monitors) != 0 {
			t.Errorf("ожидался пустой список, получено %d элементов", len(monitors))
		}
	})

	t.Run("список с элементами", func(t *testing.T) {
		service := NewMonitorService()

		for i := 0; i < 5; i++ {
			service.CreateMonitor("https://example.com", 60)
		}

		monitors := service.GetAllMonitors()
		if len(monitors) != 5 {
			t.Errorf("ожидалось 5 элементов, получено %d", len(monitors))
		}
	})

	t.Run("проверка порядка", func(t *testing.T) {
		service := NewMonitorService()
		urls := []string{
			"https://first.com",
			"https://second.com",
			"https://third.com",
		}

		for _, url := range urls {
			service.CreateMonitor(url, 60)
		}

		monitors := service.GetAllMonitors()
		for i, monitor := range monitors {
			if monitor.URL != urls[i] {
				t.Errorf("элемент %d, ожидался URL: '%s', получен: '%s'", i, urls[i], monitor.URL)
			}
		}
	})
}

func TestUpdateMonitor(t *testing.T) {
	service := NewMonitorService()

	t.Run("успешное обновление монитора", func(t *testing.T) {
		created := service.CreateMonitor("https://old.com", 60)

		updated := models.Monitor{
			ID:       created.ID,
			URL:      "https://new.com",
			Interval: 120,
			Status:   "inactive",
			History: []models.Check{
				{
					TimeStamp:      time.Now(),
					Status:         "up",
					ResponseTimeMS: 100,
				},
			},
		}

		success := service.UpdateMonitor(updated)
		if !success {
			t.Fatal("не удалось обновить монитор")
		}

		retrieved, found := service.GetMonitorByID(created.ID)
		if !found {
			t.Fatal("монитор не найден после обновления")
		}

		if retrieved.URL != "https://new.com" {
			t.Errorf("URL не обновился, ожидался: 'https://new.com', получен: '%s'", retrieved.URL)
		}
		if retrieved.Interval != 120 {
			t.Errorf("Interval не обновился, ожидался: 120, получен: %d", retrieved.Interval)
		}
		if retrieved.Status != "inactive" {
			t.Errorf("Status не обновился, ожидался: 'inactive', получен: '%s'", retrieved.Status)
		}
		if len(retrieved.History) != 1 {
			t.Errorf("History не обновилась, ожидалось: 1 запись, получено: %d", len(retrieved.History))
		}
	})

	t.Run("обновление несуществующего монитора", func(t *testing.T) {
		monitor := models.Monitor{
			ID:       999,
			URL:      "https://example.com",
			Interval: 60,
			Status:   "active",
		}

		success := service.UpdateMonitor(monitor)
		if success {
			t.Error("не должен был обновить несуществующий монитор")
		}
	})

	t.Run("частичное обновление", func(t *testing.T) {
		created := service.CreateMonitor("https://example.com", 60)

		updated := models.Monitor{
			ID:     created.ID,
			Status: "inactive",
		}

		success := service.UpdateMonitor(updated)
		if !success {
			t.Fatal("не удалось обновить монитор")
		}

		retrieved, _ := service.GetMonitorByID(created.ID)

		if retrieved.URL != "https://example.com" {
			t.Errorf("URL не должен был измениться, ожидался: 'https://example.com', получен: '%s'", retrieved.URL)
		}
		if retrieved.Interval != 60 {
			t.Errorf("Interval не должен был измениться, ожидался: 60, получен: %d", retrieved.Interval)
		}
		if retrieved.Status != "inactive" {
			t.Errorf("Status должен был обновиться, ожидался: 'inactive', получен: '%s'", retrieved.Status)
		}
	})
}

func TestDeleteMonitorByID(t *testing.T) {
	service := NewMonitorService()

	t.Run("успешное удаление монитора", func(t *testing.T) {
		created := service.CreateMonitor("https://example.com", 60)

		deleted := service.DeleteMonitorByID(created.ID)
		if !deleted {
			t.Fatal("не удалось удалить монитор")
		}

		_, found := service.GetMonitorByID(created.ID)
		if found {
			t.Error("монитор не был удален")
		}

		monitors := service.GetAllMonitors()
		if len(monitors) != 0 {
			t.Errorf("список должен быть пустым, содержит %d элементов", len(monitors))
		}
	})

	t.Run("удаление несуществующего монитора", func(t *testing.T) {
		deleted := service.DeleteMonitorByID(999)
		if deleted {
			t.Error("не должен был удалить несуществующий монитор")
		}
	})

	t.Run("повторное удаление", func(t *testing.T) {
		created := service.CreateMonitor("https://example.com", 60)

		deleted := service.DeleteMonitorByID(created.ID)
		if !deleted {
			t.Fatal("не удалось удалить монитор")
		}

		deletedAgain := service.DeleteMonitorByID(created.ID)
		if deletedAgain {
			t.Error("не должен был удалить уже удаленный монитор")
		}
	})

	t.Run("удаление из середины списка", func(t *testing.T) {
		service := NewMonitorService()

		mon1 := service.CreateMonitor("https://first.com", 60)
		mon2 := service.CreateMonitor("https://second.com", 60)
		mon3 := service.CreateMonitor("https://third.com", 60)

		deleted := service.DeleteMonitorByID(mon2.ID)
		if !deleted {
			t.Fatal("не удалось удалить монитор")
		}

		monitors := service.GetAllMonitors()
		if len(monitors) != 2 {
			t.Errorf("ожидалось: 2 монитора, получено: %d", len(monitors))
		}

		// Проверяем, что остались правильные мониторы
		foundFirst := false
		foundThird := false
		for _, m := range monitors {
			if m.ID == mon1.ID && m.URL == "https://first.com" {
				foundFirst = true
			}
			if m.ID == mon3.ID && m.URL == "https://third.com" {
				foundThird = true
			}
		}

		if !foundFirst || !foundThird {
			t.Error("неправильные мониторы остались в списке")
		}
	})
}

func TestConcurrentAccess(t *testing.T) {
	service := NewMonitorService()
	const numGoroutines = 50
	const numOperations = 20

	var wg sync.WaitGroup
	errorChan := make(chan error, numGoroutines*numOperations)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < numOperations; j++ {
				switch j % 3 {
				case 0:
					service.CreateMonitor(
						"https://concurrent.com",
						30+(j%30),
					)
				case 1:
					service.GetAllMonitors()
				case 2:
					if id%2 == 0 && j > 0 {
						service.GetMonitorByID(int64((id + j) % 10))
					}
				}
			}
		}(i)
	}

	wg.Wait()
	close(errorChan)

	for err := range errorChan {
		t.Errorf("ошибка при конкурентном доступе: %v", err)
	}

	monitors := service.GetAllMonitors()

	idSet := make(map[int64]bool)
	for _, monitor := range monitors {
		if idSet[monitor.ID] {
			t.Errorf("дубликат ID: %d", monitor.ID)
		}
		idSet[monitor.ID] = true

		if monitor.URL == "" {
			t.Errorf("монитор %d, пустой URL", monitor.ID)
		}
		if monitor.Interval <= 0 {
			t.Errorf("монитор %d, некорректный интервал: %d", monitor.ID, monitor.Interval)
		}
	}

	t.Logf("Создано мониторов: %d", len(monitors))
}
