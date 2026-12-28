
package experiment

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type AgentTarget struct {
	AgentID string `json:"agent_id"`
	JobID   string `json:"job_id"`
}

type AgentResult struct {
	AgentID   string    `json:"agent_id"`
	JobID     string    `json:"job_id"`
	Status    Status    `json:"status"`
	Error     string    `json:"error,omitempty"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at"`
}

type ExperimentRun struct {
	ID        string        `json:"id"`
	Status    Status        `json:"status"`
	Targets   []AgentTarget `json:"targets"`
	Results   []AgentResult `json:"results"`
	CreatedAt time.Time     `json:"created_at"`
	StartedAt time.Time     `json:"started_at"`
	EndedAt   time.Time     `json:"ended_at"`
}

type AgentExecutor interface {
	Execute(ctx context.Context, target AgentTarget) error
}

type Orchestrator struct {
	mu        sync.RWMutex
	executors map[string]AgentExecutor
	runs      map[string]*ExperimentRun
	cancel    map[string]context.CancelFunc
	semaphore chan struct{}
}

func NewOrchestrator(maxConcurrent int) *Orchestrator {
	if maxConcurrent <= 0 {
		maxConcurrent = 10
	}

	return &Orchestrator{
		executors: make(map[string]AgentExecutor),
		runs:      make(map[string]*ExperimentRun),
		cancel:    make(map[string]context.CancelFunc),
		semaphore: make(chan struct{}, maxConcurrent),
	}
}

func (o *Orchestrator) RegisterAgent(
	id string,
	executor AgentExecutor,
) error {
	if id == "" || executor == nil {
		return errors.New("agent id and executor are required")
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	o.executors[id] = executor

	return nil
}

func (o *Orchestrator) Create(
	targets []AgentTarget,
) (*ExperimentRun, error) {
	if len(targets) == 0 {
		return nil, errors.New("at least one agent target is required")
	}

	seen := make(map[string]bool)

	for _, target := range targets {
		if target.AgentID == "" || target.JobID == "" {
			return nil, errors.New("agent id and job id are required")
		}

		if seen[target.JobID] {
			return nil, errors.New("duplicate job id")
		}

		seen[target.JobID] = true
	}

	run := &ExperimentRun{
		ID:        uuid.NewString(),
		Status:    StatusPending,
		Targets:   append([]AgentTarget(nil), targets...),
		Results:   make([]AgentResult, 0, len(targets)),
		CreatedAt: time.Now().UTC(),
	}

	o.mu.Lock()
	o.runs[run.ID] = run
	o.mu.Unlock()

	return cloneRun(run), nil
}

func (o *Orchestrator) Start(
	parent context.Context,
	id string,
) error {
	if parent == nil {
		parent = context.Background()
	}

	o.mu.Lock()

	run, exists := o.runs[id]

	if !exists {
		o.mu.Unlock()
		return ErrNotFound
	}

	if run.Status != StatusPending {
		o.mu.Unlock()
		return ErrConflict
	}

	executors := make(map[string]AgentExecutor)

	for _, target := range run.Targets {
		executor := o.executors[target.AgentID]

		if executor == nil {
			o.mu.Unlock()
			return errors.New(
				"executor not registered for agent: " + target.AgentID,
			)
		}

		executors[target.AgentID] = executor
	}

	ctx, cancel := context.WithCancel(parent)

	o.cancel[id] = cancel

	run.Status = StatusRunning
	run.StartedAt = time.Now().UTC()

	o.mu.Unlock()

	go o.execute(ctx, id, executors)

	return nil
}

func (o *Orchestrator) execute(
	ctx context.Context,
	id string,
	executors map[string]AgentExecutor,
) {
	o.mu.RLock()

	run := o.runs[id]

	if run == nil {
		o.mu.RUnlock()
		return
	}

	targets := append([]AgentTarget(nil), run.Targets...)

	o.mu.RUnlock()

	var wg sync.WaitGroup

	for _, target := range targets {
		wg.Add(1)

		go func(target AgentTarget) {
			defer wg.Done()

			now := time.Now().UTC()

			select {
			case o.semaphore <- struct{}{}:
				defer func() {
					<-o.semaphore
				}()

			case <-ctx.Done():
				o.addResult(id, AgentResult{
					AgentID: target.AgentID,
					JobID:   target.JobID,
					Status:  StatusCancelled,
					EndedAt: time.Now().UTC(),
				})
				return
			}

			if err := ctx.Err(); err != nil {
				o.addResult(id, AgentResult{
					AgentID:   target.AgentID,
					JobID:     target.JobID,
					Status:    StatusCancelled,
					StartedAt: now,
					EndedAt:   time.Now().UTC(),
				})
				return
			}

			started := time.Now().UTC()

			executor := executors[target.AgentID]

			err := executor.Execute(ctx, target)

			result := AgentResult{
				AgentID:   target.AgentID,
				JobID:     target.JobID,
				Status:    StatusCompleted,
				StartedAt: started,
				EndedAt:   time.Now().UTC(),
			}

			if err != nil {
				result.Status = StatusFailed
				result.Error = err.Error()
			}

			if ctx.Err() != nil {
				result.Status = StatusCancelled
			}

			o.addResult(id, result)

		}(target)
	}

	wg.Wait()

	o.mu.Lock()
	defer o.mu.Unlock()

	run = o.runs[id]

	if run == nil {
		return
	}

	switch {
	case ctx.Err() != nil:
		run.Status = StatusCancelled

	default:
		run.Status = StatusCompleted

		for _, result := range run.Results {
			if result.Status == StatusFailed {
				run.Status = StatusFailed
				break
			}
		}
	}

	run.EndedAt = time.Now().UTC()

	if cancel := o.cancel[id]; cancel != nil {
		delete(o.cancel, id)
		cancel()
	}
}

func (o *Orchestrator) addResult(
	id string,
	result AgentResult,
) {
	o.mu.Lock()
	defer o.mu.Unlock()

	run := o.runs[id]

	if run == nil {
		return
	}

	run.Results = append(run.Results, result)
}

func (o *Orchestrator) Cancel(id string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	run := o.runs[id]

	if run == nil {
		return ErrNotFound
	}

	cancel := o.cancel[id]

	if run.Status != StatusRunning || cancel == nil {
		return ErrConflict
	}

	cancel()

	return nil
}

func (o *Orchestrator) Get(
	id string,
) (*ExperimentRun, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	run := o.runs[id]

	if run == nil {
		return nil, ErrNotFound
	}

	return cloneRun(run), nil
}

func (o *Orchestrator) List() []ExperimentRun {
	o.mu.RLock()
	defer o.mu.RUnlock()

	runs := make([]ExperimentRun, 0, len(o.runs))

	for _, run := range o.runs {
		runs = append(runs, *cloneRun(run))
	}

	return runs
}

func cloneRun(run *ExperimentRun) *ExperimentRun {
	if run == nil {
		return nil
	}

	copyRun := *run

	copyRun.Targets = append(
		[]AgentTarget(nil),
		run.Targets...,
	)

	copyRun.Results = append(
		[]AgentResult(nil),
		run.Results...,
	)

	return &copyRun
}
