package job

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type JobStatus string

const (
	StatusQueued    JobStatus = "queued"
	StatusAssigned  JobStatus = "assigned"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
)

type Job struct {
	ID           uuid.UUID       `json:"id"`
	ExperimentID *uuid.UUID      `json:"experiment_id,omitempty"`
	AgentID      *uuid.UUID      `json:"agent_id,omitempty"`
	JobType      string          `json:"job_type"`
	Payload      json.RawMessage `json:"payload"`
	Status       JobStatus       `json:"status"`
	Result       json.RawMessage `json:"result,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	AssignedAt   *time.Time      `json:"assigned_at,omitempty"`
	StartedAt    *time.Time      `json:"started_at,omitempty"`
	CompletedAt  *time.Time      `json:"completed_at,omitempty"`
}

type CreateRequest struct {
	ExperimentID *uuid.UUID      `json:"experiment_id"`
	JobType      string          `json:"job_type"`
	Payload      json.RawMessage `json:"payload"`
}

type ResultRequest struct {
	Result json.RawMessage `json:"result"`
}
