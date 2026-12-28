package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/akashverma712/faultline/internal/job"
)

type mockJobCreator struct {
	request job.CreateRequest
	result  *job.Job
	err     error
	calls   int
}

func (m *mockJobCreator) Create(
	ctx context.Context,
	req job.CreateRequest,
) (*job.Job, error) {
	m.calls++
	m.request = req

	if m.err != nil {
		return nil, m.err
	}

	return m.result, nil
}

func TestJobDispatcherDispatch(t *testing.T) {
	store := &mockJobCreator{
		result: &job.Job{
			JobType: "fault_injection",
			Status:  job.StatusQueued,
		},
	}

	dispatcher := NewJobDispatcher(store)

	exp := Experiment{
		ID:        "550e8400-e29b-41d4-a716-446655440000",
		Name:      "CPU experiment",
		Target:    "agent-group-1",
		FaultType: "cpu",
		Duration:  30,
		Status:    StatusPending,
	}

	created, err := dispatcher.Dispatch(context.Background(), exp)
	if err != nil {
		t.Fatal(err)
	}

	if created == nil {
		t.Fatal("expected created job")
	}

	if store.calls != 1 {
		t.Fatalf("expected 1 create call, got %d", store.calls)
	}

	if store.request.JobType != "fault_injection" {
		t.Fatalf("unexpected job type: %s", store.request.JobType)
	}

	if store.request.ExperimentID == nil {
		t.Fatal("expected experiment ID")
	}

	var payload FaultJobPayload

	if err := json.Unmarshal(store.request.Payload, &payload); err != nil {
		t.Fatal(err)
	}

	if payload.FaultType != "cpu" {
		t.Fatalf("unexpected fault type: %s", payload.FaultType)
	}

	if payload.Duration != 30 {
		t.Fatalf("unexpected duration: %d", payload.Duration)
	}
}

func TestJobDispatcherInvalidExperiment(t *testing.T) {
	store := &mockJobCreator{}
	dispatcher := NewJobDispatcher(store)

	_, err := dispatcher.Dispatch(
		context.Background(),
		Experiment{
			ID: "invalid-id",
		},
	)

	if !errors.Is(err, ErrInvalidExperimentID) {
		t.Fatalf("expected invalid experiment ID, got %v", err)
	}

	if store.calls != 0 {
		t.Fatal("job should not be created")
	}
}

func TestJobDispatcherStoreFailure(t *testing.T) {
	store := &mockJobCreator{
		err: errors.New("database unavailable"),
	}

	dispatcher := NewJobDispatcher(store)

	_, err := dispatcher.Dispatch(
		context.Background(),
		Experiment{
			ID:        "550e8400-e29b-41d4-a716-446655440000",
			Name:      "CPU experiment",
			Target:    "agent-group-1",
			FaultType: "cpu",
			Duration:  30,
			Status:    StatusPending,
		},
	)

	if err == nil {
		t.Fatal("expected database error")
	}
}
