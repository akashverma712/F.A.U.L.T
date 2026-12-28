package experiment

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type mockExecutor struct {
	err     error
	delay   time.Duration
	started chan struct{}
}

func (m mockExecutor) Execute(
	ctx context.Context,
	target AgentTarget,
) error {
	if m.started != nil {
		select {
		case m.started <- struct{}{}:
		default:
		}
	}

	if m.delay > 0 {
		timer := time.NewTimer(m.delay)
		defer timer.Stop()

		select {
		case <-timer.C:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return m.err
}

func waitForStatus(
	t *testing.T,
	o *Orchestrator,
	id string,
	expected Status,
) *ExperimentRun {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		run, err := o.Get(id)

		if err != nil {
			t.Fatal(err)
		}

		if run.Status == expected {
			return run
		}

		time.Sleep(10 * time.Millisecond)
	}

	run, _ := o.Get(id)

	t.Fatalf(
		"expected status %s, got %s",
		expected,
		run.Status,
	)

	return nil
}

func TestOrchestratorExecution(t *testing.T) {
	o := NewOrchestrator(2)

	if err := o.RegisterAgent("agent-1", mockExecutor{}); err != nil {
		t.Fatal(err)
	}

	run, err := o.Create([]AgentTarget{
		{AgentID: "agent-1", JobID: "job-1"},
	})

	if err != nil {
		t.Fatal(err)
	}

	if err := o.Start(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}

	current := waitForStatus(
		t,
		o,
		run.ID,
		StatusCompleted,
	)

	if len(current.Results) != 1 {
		t.Fatalf(
			"expected 1 result, got %d",
			len(current.Results),
		)
	}

	if current.Results[0].Status != StatusCompleted {
		t.Fatalf("expected completed result")
	}
}

func TestOrchestratorFailure(t *testing.T) {
	o := NewOrchestrator(1)

	_ = o.RegisterAgent("agent-1", mockExecutor{
		err: errors.New("injected failure"),
	})

	run, err := o.Create([]AgentTarget{
		{AgentID: "agent-1", JobID: "job-1"},
	})

	if err != nil {
		t.Fatal(err)
	}

	if err := o.Start(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}

	current := waitForStatus(
		t,
		o,
		run.ID,
		StatusFailed,
	)

	if current.Results[0].Error != "injected failure" {
		t.Fatalf("unexpected error: %s", current.Results[0].Error)
	}
}

func TestOrchestratorCancellation(t *testing.T) {
	o := NewOrchestrator(2)

	started := make(chan struct{}, 1)

	_ = o.RegisterAgent("agent-1", mockExecutor{
		delay:   5 * time.Second,
		started: started,
	})

	run, err := o.Create([]AgentTarget{
		{AgentID: "agent-1", JobID: "job-1"},
	})

	if err != nil {
		t.Fatal(err)
	}

	if err := o.Start(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("executor did not start")
	}

	if err := o.Cancel(run.ID); err != nil {
		t.Fatal(err)
	}

	current := waitForStatus(
		t,
		o,
		run.ID,
		StatusCancelled,
	)

	if len(current.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(current.Results))
	}

	if current.Results[0].Status != StatusCancelled {
		t.Fatalf("expected cancelled result")
	}
}

func TestOrchestratorDuplicateJob(t *testing.T) {
	o := NewOrchestrator(2)

	_, err := o.Create([]AgentTarget{
		{AgentID: "agent-1", JobID: "job-1"},
		{AgentID: "agent-2", JobID: "job-1"},
	})

	if err == nil {
		t.Fatal("expected duplicate job error")
	}
}

func TestOrchestratorMissingExecutor(t *testing.T) {
	o := NewOrchestrator(2)

	run, err := o.Create([]AgentTarget{
		{AgentID: "agent-1", JobID: "job-1"},
	})

	if err != nil {
		t.Fatal(err)
	}

	if err := o.Start(context.Background(), run.ID); err == nil {
		t.Fatal("expected missing executor error")
	}
}

func TestOrchestratorConcurrentExecution(t *testing.T) {
	const total = 10

	var active atomic.Int32
	var maximum atomic.Int32

	executor := concurrentMockExecutor{
		active:  &active,
		maximum: &maximum,
	}

	o := NewOrchestrator(3)

	for i := 0; i < total; i++ {
		agentID := "agent-" + string(rune('A'+i))

		if err := o.RegisterAgent(agentID, executor); err != nil {
			t.Fatal(err)
		}
	}

	targets := make([]AgentTarget, 0, total)

	for i := 0; i < total; i++ {
		targets = append(targets, AgentTarget{
			AgentID: "agent-" + string(rune('A'+i)),
			JobID:   "job-" + string(rune('A'+i)),
		})
	}

	run, err := o.Create(targets)

	if err != nil {
		t.Fatal(err)
	}

	if err := o.Start(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}

	current := waitForStatus(
		t,
		o,
		run.ID,
		StatusCompleted,
	)

	if len(current.Results) != total {
		t.Fatalf(
			"expected %d results, got %d",
			total,
			len(current.Results),
		)
	}

	if maximum.Load() > 3 {
		t.Fatalf(
			"concurrency limit exceeded: %d",
			maximum.Load(),
		)
	}
}

type concurrentMockExecutor struct {
	active  *atomic.Int32
	maximum *atomic.Int32
}

func (m concurrentMockExecutor) Execute(
	ctx context.Context,
	target AgentTarget,
) error {
	current := m.active.Add(1)
	defer m.active.Add(-1)

	for {
		old := m.maximum.Load()

		if current <= old {
			break
		}

		if m.maximum.CompareAndSwap(old, current) {
			break
		}
	}

	timer := time.NewTimer(50 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestOrchestratorGetReturnsCopy(t *testing.T) {
	o := NewOrchestrator(2)

	run, err := o.Create([]AgentTarget{
		{AgentID: "agent-1", JobID: "job-1"},
	})

	if err != nil {
		t.Fatal(err)
	}

	run.Targets[0].JobID = "modified"

	current, err := o.Get(run.ID)

	if err != nil {
		t.Fatal(err)
	}

	if current.Targets[0].JobID != "job-1" {
		t.Fatal("internal run was modified through returned pointer")
	}
}
