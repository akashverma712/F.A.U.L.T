package fault

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Engine struct {
	faults map[Type]Fault
}

func NewEngine() *Engine {
	return &Engine{
		faults: make(map[Type]Fault),
	}
}

func (e *Engine) Register(t Type, f Fault) {
	if f == nil {
		return
	}

	e.faults[t] = f
}

func (e *Engine) Execute(
	ctx context.Context,
	spec Spec,
) Result {
	result := Result{
		ID:        spec.ID,
		Type:      spec.Type,
		StartedAt: time.Now(),
		Status:    "running",
	}

	finish := func(status, message string) Result {
		result.Status = status
		result.Error = message
		result.EndedAt = time.Now()
		result.Duration = result.EndedAt.Sub(result.StartedAt)
		return result
	}

	if ctx.Err() != nil {
		return finish("cancelled", ctx.Err().Error())
	}

	if spec.ID == "" || spec.Duration <= 0 {
		return finish("failed", "invalid fault ID or duration")
	}

	if spec.Duration > 5*time.Minute {
		return finish("failed", "fault duration exceeds maximum")
	}

	f, exists := e.faults[spec.Type]
	if !exists {
		return finish(
			"failed",
			fmt.Sprintf("unsupported fault type: %s", spec.Type),
		)
	}

	faultCtx, cancel := context.WithTimeout(
		ctx,
		spec.Duration,
	)
	defer cancel()

	err := f.Execute(faultCtx, spec)

	if ctx.Err() != nil {
		return finish("cancelled", ctx.Err().Error())
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return finish("completed", "")
	}

	if err != nil {
		return finish("failed", err.Error())
	}

	return finish("completed", "")
}
