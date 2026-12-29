package agent

import (
	"time"

	"github.com/google/uuid"
)

type AgentStatus string

const (
	StatusOnline  AgentStatus = "online"
	StatusOffline AgentStatus = "offline"
)

type Agent struct {
	ID            uuid.UUID   `json:"id"`
	Name          string      `json:"name"`
	Hostname      string      `json:"hostname"`
	IPAddress     string      `json:"ip_address"`
	Status        AgentStatus `json:"status"`
	LastHeartbeat time.Time   `json:"last_heartbeat"`
	CreatedAt     time.Time   `json:"created_at"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Hostname string `json:"hostname"`
}
