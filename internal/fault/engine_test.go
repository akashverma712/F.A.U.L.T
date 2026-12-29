package fault

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockFault struct {
	err error
}

func (m *mockFault) Execute(
	ctx context.Context,
	spec Spec,
) error {
	if m.err != nil {
		return m.err
	}

	<-ctx.Done()
	return ctx.Err()
}

func TestEngineExpectedTimeout(t *testing.T) {
	engine := NewEngine()
	engine.Register(TypeCPU, &mockFault{})

	result := engine.Execute(
		context.Background(),
		Spec{
			ID:       "test-1",
			Target:   "localhost",
			Type:     TypeCPU,
			Duration: 20 * time.Millisecond,
		},
	)

	if result.Status != "completed" {
		t.Fatalf("expected completed, got %s: %s", result.Status, result.Error)
	}
}

func TestEngineExecutionFailure(t *testing.T) {
	engine := NewEngine()

	engine.Register(TypeCPU, &mockFault{
		err: errors.New("execution failed"),
	})

	result := engine.Execute(
		context.Background(),
		Spec{
			ID:       "test-2",
			Target:   "localhost",
			Type:     TypeCPU,
			Duration: time.Second,
		},
	)

	if result.Status != "failed" {
		t.Fatalf("expected failed, got %s", result.Status)
	}
}

func TestEngineCancellation(t *testing.T) {
	engine := NewEngine()
	engine.Register(TypeCPU, &mockFault{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result := engine.Execute(
		ctx,
		Spec{
			ID:       "test-3",
			Target:   "localhost",
			Type:     TypeCPU,
			Duration: time.Second,
		},
	)

	if result.Status != "cancelled" {
		t.Fatalf("expected cancelled, got %s", result.Status)
	}
}
