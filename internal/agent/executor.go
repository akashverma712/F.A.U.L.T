package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/akashverma712/faultline/internal/job"
)

type ExecutionResult struct {
	JobID        string        `json:"job_id"`
	JobType      string        `json:"job_type"`
	Status       string        `json:"status"`
	Hostname     string        `json:"hostname"`
	OS           string        `json:"os"`
	Architecture string        `json:"architecture"`
	CPUs         int           `json:"cpus"`
	MemoryMB     uint64        `json:"memory_mb"`
	Metrics      *AgentMetrics `json:"metrics,omitempty"`
	DurationMS   int64         `json:"duration_ms"`
}

type Executor struct{}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) Execute(
	ctx context.Context,
	j job.Job,
) (json.RawMessage, error) {

	start := time.Now()

	result := ExecutionResult{
		JobID:        j.ID.String(),
		JobType:      j.JobType,
		Hostname:     hostname(),
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		CPUs:         runtime.NumCPU(),
	}

	var err error

	switch j.JobType {

	case "health_check":
		err = e.healthCheck(ctx, &result)

	case "cpu_stress":
		err = e.cpuStress(ctx, j.Payload)

	case "memory_stress":
		err = e.memoryStress(ctx, j.Payload, &result)

	default:
		err = fmt.Errorf("unsupported job type: %s", j.JobType)
	}

	if err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result.Status = "completed"
	result.DurationMS = time.Since(start).Milliseconds()

	output, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshal execution result: %w", err)
	}

	return output, nil
}

func hostname() string {
	name, err := os.Hostname()
	if err != nil {
		return "unknown"
	}

	return name
}

func (e *Executor) healthCheck(
	ctx context.Context,
	result *ExecutionResult,
) error {

	metrics, err := CollectMetrics(ctx)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	result.Metrics = metrics

	return nil
}

func (e *Executor) cpuStress(
	ctx context.Context,
	payload json.RawMessage,
) error {

	var config struct {
		DurationSeconds int `json:"duration_seconds"`
	}

	if err := json.Unmarshal(payload, &config); err != nil {
		return fmt.Errorf("invalid CPU stress payload: %w", err)
	}

	if config.DurationSeconds < 1 || config.DurationSeconds > 10 {
		return fmt.Errorf("duration must be between 1 and 10 seconds")
	}

	workerCtx, cancel := context.WithCancel(ctx)

	var wg sync.WaitGroup

	workers := runtime.NumCPU()
	if workers > 4 {
		workers = 4
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			var value uint64

			for {
				select {
				case <-workerCtx.Done():
					return

				default:
					value++
					value *= 3
					value ^= 17
				}
			}
		}()
	}

	timer := time.NewTimer(
		time.Duration(config.DurationSeconds) * time.Second,
	)

	select {
	case <-timer.C:
	case <-ctx.Done():
	}

	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}

	cancel()
	wg.Wait()

	return ctx.Err()
}

func (e *Executor) memoryStress(
	ctx context.Context,
	payload json.RawMessage,
	result *ExecutionResult,
) error {

	var config struct {
		MemoryMB int `json:"memory_mb"`
	}

	if err := json.Unmarshal(payload, &config); err != nil {
		return fmt.Errorf("invalid memory stress payload: %w", err)
	}

	if config.MemoryMB < 1 || config.MemoryMB > 64 {
		return fmt.Errorf("memory must be between 1 and 64 MB")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	memory := make([]byte, config.MemoryMB*1024*1024)

	for i := 0; i < len(memory); i += 4096 {
		select {
		case <-ctx.Done():
			return ctx.Err()

		default:
			memory[i] = 1
		}
	}

	result.MemoryMB = uint64(config.MemoryMB)

	runtime.KeepAlive(memory)

	return nil
}
