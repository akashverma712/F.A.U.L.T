
package fault

import (
	"context"
	"errors"
	"time"
)

const (
	TypeDelay Type = "delay"
	TypeAbort Type = "abort"
)

type DelayFault struct{}

func (f *DelayFault) Execute(
	ctx context.Context,
	spec Spec,
) error {
	if spec.Duration <= 0 {
		return errors.New("delay duration must be positive")
	}

	timer := time.NewTimer(spec.Duration)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type AbortFault struct{}

func (f *AbortFault) Execute(
	ctx context.Context,
	spec Spec,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	return errors.New("fault execution aborted by configured fault")
}

func RegisterBuiltInFaults(engine *Engine) {
	if engine == nil {
		return
	}

	engine.Register(TypeDelay, &DelayFault{})
	engine.Register(TypeAbort, &AbortFault{})
}
