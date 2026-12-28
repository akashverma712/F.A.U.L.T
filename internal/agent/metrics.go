package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/akashverma712/faultline/internal/monitoring"
)

type AgentMetrics struct {
	CPUUsagePercent float64   `json:"cpu_usage_percent"`
	MemoryTotalKB   uint64    `json:"memory_total_kb"`
	MemoryUsedKB    uint64    `json:"memory_used_kb"`
	MemoryPercent   float64   `json:"memory_percent"`
	ProcessCount    int       `json:"process_count"`
	CollectedAt     time.Time `json:"collected_at"`
}

func CollectMetrics(ctx context.Context) (*AgentMetrics, error) {

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	systemMetrics, err := monitoring.ReadMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read system metrics: %w", err)
	}

	cpu, err := monitoring.CPUUsage(ctx, time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to collect CPU usage: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return &AgentMetrics{
		CPUUsagePercent: cpu,
		MemoryTotalKB:   systemMetrics.MemoryTotalKB,
		MemoryUsedKB:    systemMetrics.MemoryUsedKB,
		MemoryPercent:   systemMetrics.MemoryPercent,
		ProcessCount:    systemMetrics.ProcessCount,
		CollectedAt:     time.Now().UTC(),
	}, nil
}
