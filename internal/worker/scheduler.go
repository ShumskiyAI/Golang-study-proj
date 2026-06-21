package worker

import (
	"context"
	"log"
	"sync"
	"time"
	"uptime-monitor/internal/models"
	"uptime-monitor/internal/storage"
)

type Scheduler struct {
	storage    *storage.MonitorService
	workerPool *WorkerPool
	timers     map[int64]*time.Timer
	ctx        context.Context
	cancel     context.CancelFunc
	mu         sync.RWMutex
	wg         sync.WaitGroup
}

func NewScheduler(storage *storage.MonitorService, workerPool *WorkerPool) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())

	s := &Scheduler{
		storage:    storage,
		workerPool: workerPool,
		timers:     make(map[int64]*time.Timer),
		ctx:        ctx,
		cancel:     cancel,
	}
	s.Start()
	return s
}

func (s *Scheduler) Start() {
	monitors := s.storage.GetAllMonitors()

	for _, monitor := range monitors {
		s.scheduleMonitor(monitor)
	}

	s.wg.Add(1)
	go s.processResults()

	log.Printf("Scheduler: запущен для %d мониторов", len(monitors))
}

func calculateInterval(interval int) time.Duration {
	if interval < 30 {
		return 30 * time.Second
	}
	return time.Duration(interval) * time.Second
}

func (s *Scheduler) scheduleMonitor(monitor models.Monitor) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if oldTimer, exists := s.timers[monitor.ID]; exists {
		if !oldTimer.Stop() {
			select {
			case <-oldTimer.C:
			default:
			}
		}
		delete(s.timers, monitor.ID)
	}

	interval := calculateInterval(monitor.Interval)

	timer := time.AfterFunc(interval, func() {
		select {
		case <-s.ctx.Done():
			log.Printf("Scheduler: пропускаю задание для монитора %d, шедулер остановлен", monitor.ID)
			return
		default:
		}

		job := Job{
			MonitorID: monitor.ID,
			URL:       monitor.URL,
		}

		if err := s.workerPool.Submit(job); err != nil {
			log.Printf("Scheduler: не удалось отправить задание для монитора %d: %v", monitor.ID, err)
		}

		select {
		case <-s.ctx.Done():
			log.Printf("Scheduler: не перепланирую монитор %d, шедулер остановлен", monitor.ID)
			return
		default:
			s.rescheduleMonitor(monitor.ID)
		}
	})

	s.timers[monitor.ID] = timer

	log.Printf("Scheduler: монитор %d запланирован на %v",
		monitor.ID, interval)
}

func (s *Scheduler) rescheduleMonitor(monitorID int64) {
	select {
	case <-s.ctx.Done():
		return
	default:
	}

	monitor, found := s.storage.GetMonitorByID(monitorID)
	if !found {
		log.Printf("Scheduler: монитор %d не найден для перезапуска", monitorID)
		return
	}

	s.scheduleMonitor(monitor)
}

func (s *Scheduler) processResults() {
	defer s.wg.Done()

	for {
		select {
		case <-s.ctx.Done():
			log.Println("Scheduler: обработка результатов остановлена")
			return
		case result, ok := <-s.workerPool.Results():
			if !ok {
				log.Println("Scheduler: канал результатов закрыт")
				return
			}
			s.updateMonitorFromResult(result)
		}
	}
}

func (s *Scheduler) updateMonitorFromResult(result Result) {
	monitor, found := s.storage.GetMonitorByID(result.MonitorID)
	if !found {
		log.Printf("Scheduler: монитор %d не найден", result.MonitorID)
		return
	}

	updated := monitor

	status := "down"
	if result.Success {
		status = "up"
	}

	check := models.Check{
		TimeStamp:      result.Timestamp,
		Status:         status,
		ResponseTimeMS: result.ResponseTimeMS,
	}

	updated.Status = status
	updated.LastCheck = result.Timestamp
	updated.ResponseTimeMS = result.ResponseTimeMS
	updated.History = append(updated.History, check)
	if len(updated.History) > 3 {
		updated.History = updated.History[1:]
	}

	if !s.storage.UpdateMonitor(updated) {
		log.Printf("Scheduler: не удалось обновить монитор %d", result.MonitorID)
	}
}

func (s *Scheduler) AddMonitor(monitor models.Monitor) {
	select {
	case <-s.ctx.Done():
		log.Println("Scheduler: не могу добавить монитор, шедулер остановлен")
		return
	default:
		s.scheduleMonitor(monitor)
	}
}

func (s *Scheduler) RemoveMonitor(monitorID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if timer, exists := s.timers[monitorID]; exists {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		delete(s.timers, monitorID)
		log.Printf("Scheduler: монитор %d удалён", monitorID)
	}
}

func (s *Scheduler) Stop() {
	log.Println("Scheduler: начинаю остановку...")

	s.cancel()

	s.mu.Lock()
	log.Printf("Scheduler: останавливаю %d таймеров...", len(s.timers))
	for monitorID, timer := range s.timers {
		timer.Stop()
		delete(s.timers, monitorID)
		log.Printf("Scheduler: таймер монитора %d остановлен", monitorID)
	}
	s.mu.Unlock()

	s.wg.Wait()

	log.Println("Scheduler: остановлен")
}

func (s *Scheduler) GracefulStop() {
	log.Println("Scheduler: graceful остановка...")
	s.Stop()
}
