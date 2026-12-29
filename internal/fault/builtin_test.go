package fault

import (
	"context"
	"testing"
	"time"
)

func TestRegisterBuiltInFaults(t *testing.T) {
	engine := NewEngine()
	RegisterBuiltInFaults(engine)

	result := engine.Execute(context.Background(), Spec{
		ID:       "test-delay",
		Target:   "localhost",
		Type:     TypeDelay,
		Duration: 20 * time.Millisecond,
	})

	if result.Status != "completed" {
		t.Fatalf("expected completed, got %s: %s", result.Status, result.Error)
	}
}

func TestDelayFaultCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fault := &DelayFault{}

	err := fault.Execute(ctx, Spec{
		ID:       "cancel-test",
		Target:   "localhost",
		Type:     TypeDelay,
		Duration: time.Second,
	})

	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestAbortFault(t *testing.T) {
	fault := &AbortFault{}

	err := fault.Execute(context.Background(), Spec{
		ID:       "abort-test",
		Target:   "localhost",
		Type:     TypeAbort,
		Duration: time.Second,
	})

	if err == nil {
		t.Fatal("expected abort fault to return an error")
	}
}
