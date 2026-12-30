package monitoring

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

type SystemMetrics struct {
	CPUUsagePercent float64 `json:"cpu_usage_percent"`
	MemoryTotalKB   uint64  `json:"memory_total_kb"`
	MemoryUsedKB    uint64  `json:"memory_used_kb"`
	MemoryPercent   float64 `json:"memory_percent"`
	ProcessCount    int     `json:"process_count"`
}

func ReadMetrics(ctx context.Context) (*SystemMetrics, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is required")
	}

	cpuUsage, err := CPUUsage(ctx, time.Second)
	if err != nil {
		return nil, fmt.Errorf("read CPU metrics: %w", err)
	}

	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("read memory metrics: %w", err)
	}

	processes, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("read process count: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return &SystemMetrics{
		CPUUsagePercent: cpuUsage,
		MemoryTotalKB:   memory.Total / 1024,
		MemoryUsedKB:    memory.Used / 1024,
		MemoryPercent:   memory.UsedPercent,
		ProcessCount:    len(processes),
	}, nil
}
