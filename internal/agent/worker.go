package agent

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"
)

type Worker struct {
	client   *Client
	executor *Executor
	agentID  string
	interval time.Duration
}

func NewWorker(
	client *Client,
	executor *Executor,
	agentID string,
) *Worker {
	return &Worker{
		client:   client,
		executor: executor,
		agentID:  agentID,
		interval: 3 * time.Second,
	}
}

func (w *Worker) Run(ctx context.Context) {
	log.Println("FAULTLINE WORKER STARTED")

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()
		w.reportMetrics(ctx)
	}()

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Worker shutting down")
			wg.Wait()
			log.Println("All worker routines stopped")
			return

		case <-ticker.C:
			if ctx.Err() != nil {
				continue
			}

			w.processNextJob(ctx)
		}
	}
}

func (w *Worker) reportMetrics(ctx context.Context) {
	log.Println("Agent metrics reporting started")

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Metrics reporting stopped")
			return

		case <-ticker.C:
			metrics, err := CollectMetrics(ctx)
			if err != nil {
				if ctx.Err() == nil {
					log.Println("Metrics collection failed:", err)
				}
				continue
			}

			if metrics == nil {
				log.Println("Metrics collection returned nil")
				continue
			}

			if err := w.client.ReportMetrics(
				ctx,
				w.agentID,
				*metrics,
			); err != nil {
				if ctx.Err() == nil {
					log.Println("Metrics reporting failed:", err)
				}
				continue
			}

			log.Println("Agent metrics reported successfully")
		}
	}
}

func (w *Worker) processNextJob(ctx context.Context) {
	j, err := w.client.ClaimJob(ctx, w.agentID)
	if err != nil {
		if ctx.Err() == nil {
			log.Println("Job polling failed:", err)
		}
		return
	}

	if j == nil {
		return
	}

	jobID := j.ID.String()

	log.Printf(
		"Job received: %s | Type: %s",
		jobID,
		j.JobType,
	)

	if err := w.client.StartJob(
		ctx,
		jobID,
		w.agentID,
	); err != nil {
		log.Println("Failed to start job:", err)
		return
	}

	log.Printf("Job started: %s", jobID)

	result, err := w.executor.Execute(ctx, *j)

	if err != nil {
		log.Println("Job execution failed:", err)

		failureResult, marshalErr := json.Marshal(
			map[string]string{
				"error": err.Error(),
			},
		)

		if marshalErr != nil {
			log.Println("Failed to encode failure result:", marshalErr)
			return
		}

		if reportErr := w.reportFailure(
			jobID,
			failureResult,
		); reportErr != nil {
			log.Println("Failed to report job failure:", reportErr)
		}

		return
	}

	if err := w.client.CompleteJob(
		ctx,
		jobID,
		w.agentID,
		result,
	); err != nil {
		log.Println("Failed to report job completion:", err)
		return
	}

	log.Printf("Job completed successfully: %s", jobID)
}

func (w *Worker) reportFailure(
	jobID string,
	result json.RawMessage,
) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	return w.client.FailJob(
		ctx,
		jobID,
		w.agentID,
		result,
	)
}
