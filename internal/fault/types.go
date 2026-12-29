package fault

import (
	"context"
	"time"
)

type Type string

const (
	TypeCPU     Type = "cpu"
	TypeMemory  Type = "memory"
	TypeNetwork Type = "network"
	TypeDelay   Type = "delay"
	TypeAbort   Type = "abort"
)

type Spec struct {
	ID           string        `json:"id"`
	ExperimentID string        `json:"experiment_id,omitempty"`
	Target       string        `json:"target"`
	Type         Type          `json:"type"`
	Duration     time.Duration `json:"duration"`

	CPUCores   int `json:"cpu_cores,omitempty"`
	MemoryMB   int `json:"memory_mb,omitempty"`
	Latency    int `json:"latency_ms,omitempty"`
	PacketLoss int `json:"packet_loss_percent,omitempty"`
}

type Result struct {
	ID           string        `json:"id"`
	ExperimentID string        `json:"experiment_id"`
	Target       string        `json:"target"`
	Type         Type          `json:"type"`
	Status       string        `json:"status"`
	StartedAt    time.Time     `json:"started_at"`
	EndedAt      time.Time     `json:"ended_at"`
	Duration     time.Duration `json:"duration"`
	Error        string        `json:"error,omitempty"`
}

type Fault interface {
	Execute(ctx context.Context, spec Spec) error
}
