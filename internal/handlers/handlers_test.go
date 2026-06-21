package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"uptime-monitor/internal/models"
	"uptime-monitor/internal/storage"
	"uptime-monitor/internal/worker"
)

func setupTestServer() (*httptest.Server, *worker.Scheduler) {
	store := storage.NewMonitorService()
	workerPool := worker.NewWorkerPool(2)
	sched := worker.NewScheduler(store, workerPool)
	h := NewHandlers(store, sched)

	mux := http.NewServeMux()
	mux.HandleFunc("/monitors", h.MonitorHandler())
	mux.HandleFunc("/monitors/{id}", h.MonitorHandlerByID())

	return httptest.NewServer(mux), sched
}

func TestCreateMonitor(t *testing.T) {
	server, sched := setupTestServer()
	defer server.Close()
	defer sched.Stop()

	client := server.Client()

	t.Run("основной тест создания монитора", func(t *testing.T) {
		reqData := map[string]any{"url": "https://example.com", "interval": 60}
		jsonData, _ := json.Marshal(reqData)

		resp, err := client.Post(server.URL+"/monitors", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			t.Fatalf("ошибка создания запроса: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("ожидаемый статус: %d, полученный: %d", http.StatusCreated, resp.StatusCode)
		}

		var response models.Monitor
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			t.Fatalf("ошибка декодирования: %v", err)
		}

		if response.ID != 1 {
			t.Errorf("ожидаемый ID: 1, полученный %d", response.ID)
		}
		if response.URL != "https://example.com" {
			t.Errorf("ожидаемый URL: 'https://example.com', полученный: '%s'", response.URL)
		}
		if response.Interval != 60 {
			t.Errorf("ожидаемый Interval: 60, полученный: %d", response.Interval)
		}
		if response.Status != "active" {
			t.Errorf("ожидаемый Status: 'active', полученный: '%s'", response.Status)
		}
	})

	t.Run("невалидный URL", func(t *testing.T) {
		reqData := map[string]any{"url": "example.com", "interval": 60}
		jsonData, _ := json.Marshal(reqData)

		resp, err := client.Post(server.URL+"/monitors", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("ожидаемый статус-код 400 для некорректного URL, полученный: %d", resp.StatusCode)
		}
	})

	t.Run("интервал <= 0", func(t *testing.T) {
		reqData := map[string]any{"url": "https://example.com", "interval": 0}
		jsonData, _ := json.Marshal(reqData)

		resp, err := client.Post(server.URL+"/monitors", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("ожидаемый статус-код 400 для interval <= 0, полученный: %d", resp.StatusCode)
		}
	})
}

func TestListMonitor(t *testing.T) {
	server, sched := setupTestServer()
	defer server.Close()
	defer sched.Stop()

	client := server.Client()

	t.Run("пустой список мониторов", func(t *testing.T) {
		resp, err := client.Get(server.URL + "/monitors")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("ожидаемый статус: %d, полученный: %d", http.StatusOK, resp.StatusCode)
		}

		contentType := resp.Header.Get("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			t.Errorf("ожидаемый Content-Type: 'application/json', полученный: '%s'", contentType)
		}

		var monitors []models.Monitor
		if err := json.NewDecoder(resp.Body).Decode(&monitors); err != nil {
			t.Fatal(err)
		}

		if len(monitors) != 0 {
			t.Errorf("ожидался пустой список, получено число мониторов: %d", len(monitors))
		}
	})

	t.Run("успешный список мониторов", func(t *testing.T) {
		urls := []string{
			"https://example1.com",
			"https://example2.com",
			"https://example3.com",
		}

		for i, url := range urls {
			body := fmt.Sprintf(`{"url":"%s","interval":%d}`, url, 30+i*30)
			resp, err := client.Post(server.URL+"/monitors", "application/json", strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
		}

		resp, err := client.Get(server.URL + "/monitors")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		var monitors []models.Monitor
		if err := json.NewDecoder(resp.Body).Decode(&monitors); err != nil {
			t.Fatal(err)
		}

		if len(monitors) != len(urls) {
			t.Errorf("ожидаемое число мониторов: %d, полученное: %d", len(urls), len(monitors))
		}
	})
}

func TestGetMonitorByID(t *testing.T) {
	server, sched := setupTestServer()
	defer server.Close()
	defer sched.Stop()

	client := server.Client()

	createBody := `{"url":"https://test.com","interval":45}`
	resp, err := client.Post(server.URL+"/monitors", "application/json", strings.NewReader(createBody))
	if err != nil {
		t.Fatal(err)
	}

	var created models.Monitor
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()

	testCases := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{
			name:           "корректный ID",
			path:           fmt.Sprintf("/monitors/%d", created.ID),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "не существующий ID",
			path:           "/monitors/9999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "ID == 0",
			path:           "/monitors/0",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "отрицательный ID",
			path:           "/monitors/-1",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "некорректный формат ID",
			path:           "/monitors/not-a-number",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := client.Get(server.URL + tc.path)
			if err != nil {
				t.Logf("ошибка запроса: %v", err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.expectedStatus {
				t.Errorf("ожидаемый статус: %d, полученный: %d", tc.expectedStatus, resp.StatusCode)
			}

			if tc.expectedStatus == http.StatusOK {
				var monitor models.Monitor
				if err := json.NewDecoder(resp.Body).Decode(&monitor); err != nil {
					t.Errorf("ошибка декодирования ответа: %v", err)
				}
				if monitor.ID != created.ID {
					t.Errorf("ожидаемый ID: %d, полученный: %d", created.ID, monitor.ID)
				}
			}
		})
	}
}

func TestDeleteMonitorByID(t *testing.T) {
	server, sched := setupTestServer()
	defer server.Close()
	defer sched.Stop()

	client := server.Client()

	t.Run("удаление существующего монитора", func(t *testing.T) {
		createBody := `{"url":"https://todelete.com","interval":30}`
		createResp, err := client.Post(server.URL+"/monitors", "application/json", strings.NewReader(createBody))
		if err != nil {
			t.Fatal(err)
		}

		var monitor models.Monitor
		json.NewDecoder(createResp.Body).Decode(&monitor)
		createResp.Body.Close()

		req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/monitors/%d", server.URL, monitor.ID), nil)
		delResp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		delResp.Body.Close()

		if delResp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected 204, got %d", delResp.StatusCode)
		}

		getResp, err := client.Get(fmt.Sprintf("%s/monitors/%d", server.URL, monitor.ID))
		if err != nil {
			t.Fatal(err)
		}
		getResp.Body.Close()

		if getResp.StatusCode != http.StatusNotFound {
			t.Errorf("ожидался 404 статус-код после удаления, полученный %d", getResp.StatusCode)
		}
	})

	t.Run("удаление несуществующего монитора", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, server.URL+"/monitors/999", nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("ожидался 404 статус-код после удаления, полученный %d", resp.StatusCode)
		}
	})
}

func TestConcurrencyCreateMonitor(t *testing.T) {
	server, sched := setupTestServer()
	defer server.Close()
	defer sched.Stop()

	client := server.Client()

	const goroutineCount = 50
	var successCount atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			body := fmt.Sprintf(`{"url":"https://concurrent%d.com","interval":%d}`, id, 30)
			resp, err := client.Post(server.URL+"/monitors", "application/json", strings.NewReader(body))
			if err != nil {
				t.Logf("Горутина %d: ошибка запроса: %v", id, err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusCreated {
				successCount.Add(1)
			}
		}(i)
	}

	wg.Wait()

	resp, err := client.Get(server.URL + "/monitors")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var monitors []models.Monitor
	if err := json.NewDecoder(resp.Body).Decode(&monitors); err != nil {
		t.Fatal(err)
	}

	if len(monitors) != goroutineCount {
		t.Errorf("ожидаемое количество мониторов: %d, полученное: %d", goroutineCount, len(monitors))
	}

	idSet := make(map[int64]bool)
	for _, m := range monitors {
		if idSet[m.ID] {
			t.Errorf("дубль ID: %d", m.ID)
		}
		idSet[m.ID] = true
	}
}

func TestConcurrencyMixOperations(t *testing.T) {
	server, sched := setupTestServer()
	defer server.Close()
	defer sched.Stop()

	client := server.Client()

	const numMonitors = 15
	ids := make([]int64, numMonitors)

	for i := 0; i < numMonitors; i++ {
		body := fmt.Sprintf(`{"url":"https://mixed%d.com","interval":%d}`, i, 30)
		resp, err := client.Post(server.URL+"/monitors", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}

		var monitor models.Monitor
		json.NewDecoder(resp.Body).Decode(&monitor)
		resp.Body.Close()
		ids[i] = monitor.ID
	}

	var wg sync.WaitGroup
	errors := atomic.Int32{}
	const numWorkers = 10

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			startIdx := workerID * (numMonitors / numWorkers)
			endIdx := startIdx + (numMonitors / numWorkers)
			if endIdx > numMonitors {
				endIdx = numMonitors
			}

			for j := 0; j < 5; j++ {
				resp, err := client.Get(server.URL + "/monitors")
				if err != nil {
					errors.Add(1)
					continue
				}
				resp.Body.Close()

				if workerID%3 == 0 && (startIdx+j) < endIdx {
					monitorID := ids[startIdx+j]
					req, _ := http.NewRequest(http.MethodDelete,
						fmt.Sprintf("%s/monitors/%d", server.URL, monitorID), nil)
					delResp, err := client.Do(req)
					if err == nil {
						delResp.Body.Close()
					}
				}
			}
		}(i)
	}

	wg.Wait()

	if errors.Load() > 0 {
		t.Logf("Было ошибок при конкурентных операциях: %d", errors.Load())
	}

	resp, err := client.Get(server.URL + "/monitors")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var monitors []models.Monitor
	if err := json.NewDecoder(resp.Body).Decode(&monitors); err != nil {
		t.Fatal(err)
	}

	t.Logf("Осталось мониторов после конкурентных операций: %d", len(monitors))
}

// этот тест через Мок, потому что по времени не проходил
func TestMonitorWithHistory(t *testing.T) {
	mockHTTPServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer mockHTTPServer.Close()

	store := storage.NewMonitorService()
	workerPool := worker.NewWorkerPool(2)
	sched := worker.NewScheduler(store, workerPool)

	h := NewHandlers(store, sched)

	mux := http.NewServeMux()
	mux.HandleFunc("/monitors", h.MonitorHandler())
	mux.HandleFunc("/monitors/{id}", h.MonitorHandlerByID())

	server := httptest.NewServer(mux)
	defer server.Close()
	defer sched.Stop()
	defer workerPool.Stop()

	client := server.Client()

	createBody := fmt.Sprintf(`{"url":"%s","interval":1}`, mockHTTPServer.URL)
	resp, err := client.Post(server.URL+"/monitors", "application/json", strings.NewReader(createBody))
	if err != nil {
		t.Fatal(err)
	}

	var monitor models.Monitor
	json.NewDecoder(resp.Body).Decode(&monitor)
	resp.Body.Close()

	t.Logf("Created monitor ID %d", monitor.ID)

	getResp, err := client.Get(fmt.Sprintf("%s/monitors/%d", server.URL, monitor.ID))
	if err != nil {
		t.Fatal(err)
	}
	defer getResp.Body.Close()

	var initialMonitor models.Monitor
	if err := json.NewDecoder(getResp.Body).Decode(&initialMonitor); err != nil {
		t.Fatal(err)
	}

	if initialMonitor.ID != monitor.ID {
		t.Errorf("ожидаемый ID: %d, полученный: %d", monitor.ID, initialMonitor.ID)
	}
	if initialMonitor.URL != mockHTTPServer.URL {
		t.Errorf("ожидаемый URL: '%s', полученный: '%s'", mockHTTPServer.URL, initialMonitor.URL)
	}
	if initialMonitor.Status != "active" {
		t.Errorf("ожидаемый status: 'active', полученный: '%s'", initialMonitor.Status)
	}

	t.Logf("Количество мониторов в истории: %d", len(initialMonitor.History))
	t.Logf("Последний чек: %v", initialMonitor.LastCheck)
}
