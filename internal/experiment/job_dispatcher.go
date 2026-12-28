package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/akashverma712/faultline/internal/job"
	"github.com/google/uuid"
)

var ErrInvalidExperimentID = errors.New("invalid experiment ID")

type JobCreator interface {
	Create(ctx context.Context, req job.CreateRequest) (*job.Job, error)
}

type JobDispatcher struct {
	store JobCreator
}

func NewJobDispatcher(store JobCreator) *JobDispatcher {
	return &JobDispatcher{
		store: store,
	}
}

type FaultJobPayload struct {
	ExperimentID string `json:"experiment_id"`
	Name         string `json:"name"`
	Target       string `json:"target"`
	FaultType    string `json:"fault_type"`
	Duration     int    `json:"duration_seconds"`
}

func (d *JobDispatcher) Dispatch(
	ctx context.Context,
	exp Experiment,
) (*job.Job, error) {
	if d.store == nil {
		return nil, errors.New("job store is required")
	}

	if exp.ID == "" {
		return nil, ErrInvalidExperimentID
	}

	experimentID, err := uuid.Parse(exp.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidExperimentID, err)
	}

	if exp.Status != StatusPending {
		return nil, fmt.Errorf(
			"experiment must be pending, got %s",
			exp.Status,
		)
	}

	if exp.Target == "" || exp.FaultType == "" {
		return nil, errors.New("experiment target and fault type are required")
	}

	if exp.Duration <= 0 || exp.Duration > 300 {
		return nil, errors.New("experiment duration must be between 1 and 300 seconds")
	}

	payload := FaultJobPayload{
		ExperimentID: exp.ID,
		Name:         exp.Name,
		Target:       exp.Target,
		FaultType:    exp.FaultType,
		Duration:     exp.Duration,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal fault payload: %w", err)
	}

	createdJob, err := d.store.Create(ctx, job.CreateRequest{
		ExperimentID: &experimentID,
		JobType:      "fault_injection",
		Payload:      data,
	})

	if err != nil {
		return nil, fmt.Errorf("dispatch experiment job: %w", err)
	}

	return createdJob, nil
}
