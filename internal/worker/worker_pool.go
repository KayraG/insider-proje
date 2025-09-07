package worker

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
)

type Job interface {
	Process(ctx context.Context) error
	GetID() string
}

type WorkerPool struct {
	workerCount int
	jobQueue    chan Job
	quit        chan bool
	wg          sync.WaitGroup
	logger      zerolog.Logger
	
	// Statistics
	processedJobs int64
	failedJobs    int64
	activeWorkers int64
}

func NewWorkerPool(workerCount int, queueSize int, logger zerolog.Logger) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		jobQueue:    make(chan Job, queueSize),
		quit:        make(chan bool),
		logger:      logger,
	}
}

func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx, i)
	}
}

func (wp *WorkerPool) Stop() {
	close(wp.quit)
	wp.wg.Wait()
	close(wp.jobQueue)
}

func (wp *WorkerPool) Submit(job Job) error {
	select {
	case wp.jobQueue <- job:
		return nil
	default:
		return ErrQueueFull
	}
}

func (wp *WorkerPool) worker(ctx context.Context, id int) {
	defer wp.wg.Done()
	atomic.AddInt64(&wp.activeWorkers, 1)
	defer atomic.AddInt64(&wp.activeWorkers, -1)

	wp.logger.Debug().Int("worker_id", id).Msg("Worker started")

	for {
		select {
		case job := <-wp.jobQueue:
			wp.processJob(ctx, job, id)
		case <-wp.quit:
			wp.logger.Debug().Int("worker_id", id).Msg("Worker stopped")
			return
		case <-ctx.Done():
			wp.logger.Debug().Int("worker_id", id).Msg("Worker stopped due to context cancellation")
			return
		}
	}
}

func (wp *WorkerPool) processJob(ctx context.Context, job Job, workerID int) {
	start := time.Now()
	
	wp.logger.Debug().
		Int("worker_id", workerID).
		Str("job_id", job.GetID()).
		Msg("Processing job")

	err := job.Process(ctx)
	
	duration := time.Since(start)
	
	if err != nil {
		atomic.AddInt64(&wp.failedJobs, 1)
		wp.logger.Error().
			Err(err).
			Int("worker_id", workerID).
			Str("job_id", job.GetID()).
			Dur("duration", duration).
			Msg("Job failed")
	} else {
		atomic.AddInt64(&wp.processedJobs, 1)
		wp.logger.Debug().
			Int("worker_id", workerID).
			Str("job_id", job.GetID()).
			Dur("duration", duration).
			Msg("Job completed")
	}
}

func (wp *WorkerPool) GetStats() WorkerStats {
	return WorkerStats{
		ProcessedJobs: atomic.LoadInt64(&wp.processedJobs),
		FailedJobs:    atomic.LoadInt64(&wp.failedJobs),
		ActiveWorkers: atomic.LoadInt64(&wp.activeWorkers),
		QueueSize:     len(wp.jobQueue),
		QueueCapacity: cap(wp.jobQueue),
	}
}

type WorkerStats struct {
	ProcessedJobs int64
	FailedJobs    int64
	ActiveWorkers int64
	QueueSize     int
	QueueCapacity int
}
