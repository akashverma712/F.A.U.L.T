package experiment

import "time"

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

type Experiment struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Target      string    `json:"target"`
	FaultType   string    `json:"fault_type"`
	Duration    int       `json:"duration_seconds"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateExperimentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Target      string `json:"target"`
	FaultType   string `json:"fault_type"`
	Duration    int    `json:"duration_seconds"`
}

type UpdateStatusRequest struct {
	Status Status `json:"status"`
}
