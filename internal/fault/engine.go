package fault

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Engine struct {
	mu     sync.RWMutex
	faults map[Type]Fault
}

func NewEngine() *Engine {
	return &Engine{
		faults: make(map[Type]Fault),
	}
}

func (e *Engine) Register(t Type, f Fault) {
	if f == nil || t == "" {
		return
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	e.faults[t] = f
}

func (e *Engine) Execute(ctx context.Context, spec Spec) Result {
	start := time.Now().UTC()

	result := Result{
		ID:        spec.ID,
		Target:    spec.Target,
		Type:      spec.Type,
		Status:    "running",
		StartedAt: start,
	}

	finish := func(status, message string) Result {
		result.Status = status
		result.Error = message
		result.EndedAt = time.Now().UTC()
		result.Duration = result.EndedAt.Sub(start)
		return result
	}

	if ctx == nil {
		return finish("failed", "execution context is required")
	}

	if err := ctx.Err(); err != nil {
		return finish("cancelled", err.Error())
	}

	if spec.ID == "" {
		return finish("failed", "fault ID is required")
	}

	if spec.Target == "" {
		return finish("failed", "fault target is required")
	}

	if spec.Type == "" {
		return finish("failed", "fault type is required")
	}

	if spec.Duration <= 0 || spec.Duration > 5*time.Minute {
		return finish("failed", "fault duration must be between 1ns and 5 minutes")
	}

	e.mu.RLock()
	f, exists := e.faults[spec.Type]
	e.mu.RUnlock()

	if !exists {
		return finish(
			"failed",
			fmt.Sprintf("unsupported fault type: %s", spec.Type),
		)
	}

	faultCtx, cancel := context.WithTimeout(ctx, spec.Duration)
	defer cancel()

	err := f.Execute(faultCtx, spec)

	if ctx.Err() != nil {
		return finish("cancelled", ctx.Err().Error())
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return finish("completed", "")
	}

	if errors.Is(err, context.Canceled) {
		return finish("cancelled", err.Error())
	}

	if err != nil {
		return finish("failed", err.Error())
	}

	return finish("completed", "")
}
