package worker

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type WorkerPool struct {
	workers    int
	jobChan    chan Job
	resultChan chan Result
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	client     *http.Client
}

type Job struct {
	MonitorID int64
	URL       string
}

type Result struct {
	MonitorID      int64
	Success        bool
	ResponseTimeMS int
	Error          error
	Timestamp      time.Time
}

func NewWorkerPool(numWorkers int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	wp := &WorkerPool{
		workers:    numWorkers,
		jobChan:    make(chan Job),
		resultChan: make(chan Result),
		ctx:        ctx,
		cancel:     cancel,
		client: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}

	wp.Start()
	return wp
}

func (wp *WorkerPool) Start() {
	wp.wg.Add(wp.workers)

	for i := 0; i < wp.workers; i++ {
		go wp.worker(i)
	}
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()

	log.Printf("Worker %d: запущен", id)

	for {
		select {
		case <-wp.ctx.Done():
			log.Printf("Worker %d: получил сигнал остановки", id)
			return
		case job, ok := <-wp.jobChan:
			if !ok {
				log.Printf("Worker %d: канал jobs закрыт", id)
				return
			}

			result := wp.CheckURL(job)

			select {
			case wp.resultChan <- result:
			case <-wp.ctx.Done():
				log.Printf("Worker %d: пропускаю результат из-за остановки", id)
				return
			}
		}
	}
}

func (wp *WorkerPool) CheckURL(job Job) Result {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Worker: PANIC в checkURL: %v", r)
		}
	}()

	reqCtx, cancel := context.WithTimeout(wp.ctx, 10*time.Second)
	defer cancel()

	start := time.Now()

	req, err := http.NewRequestWithContext(reqCtx, "GET", job.URL, nil)
	if err != nil {
		return Result{
			MonitorID:      job.MonitorID,
			Success:        false,
			ResponseTimeMS: 0,
			Error:          err,
			Timestamp:      time.Now(),
		}
	}

	resp, err := wp.client.Do(req)
	responseTime := time.Since(start)

	result := Result{
		MonitorID:      job.MonitorID,
		ResponseTimeMS: int(responseTime.Milliseconds()),
		Timestamp:      time.Now(),
	}

	if err != nil {
		result.Success = false
		result.Error = err
	} else {
		defer func() {
			if err := resp.Body.Close(); err != nil {
				log.Printf("Worker: ошибка закрытия тела ответа: %v", err)
			}
		}()

		result.Success = (resp.StatusCode >= 200 && resp.StatusCode < 300)
		if !result.Success {
			result.Error = fmt.Errorf("HTTP %d", resp.StatusCode)
		}
	}

	return result
}

func (wp *WorkerPool) Submit(job Job) error {
	select {
	case <-wp.ctx.Done():
		return fmt.Errorf("worker pool остановлен")
	case wp.jobChan <- job:
		return nil
	}
}

func (wp *WorkerPool) SubmitMany(jobs []Job) error {
	go func() {
		for _, job := range jobs {
			select {
			case <-wp.ctx.Done():
				return
			case wp.jobChan <- job:
			}
		}
	}()
	return nil
}

func (wp *WorkerPool) Results() <-chan Result {
	return wp.resultChan
}

func (wp *WorkerPool) Stop() {
	log.Println("WorkerPool: начинаю остановку...")

	wp.cancel()

	wp.wg.Wait()

	close(wp.jobChan)
	close(wp.resultChan)

	log.Println("WorkerPool: остановлен")
}

func (wp *WorkerPool) GracefulStop(timeout time.Duration) {
	log.Println("WorkerPool: graceful остановка...")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	wp.cancel()

	done := make(chan struct{})
	go func() {
		wp.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("WorkerPool: graceful остановка завершена")
	case <-ctx.Done():
		log.Println("WorkerPool: graceful остановка по таймауту")
	}
}
