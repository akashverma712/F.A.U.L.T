package monitoring

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

func CPUUsage(
	ctx context.Context,
	interval time.Duration,
) (float64, error) {

	if interval <= 0 {
		return 0, fmt.Errorf("CPU sampling interval must be positive")
	}

	first, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return 0, fmt.Errorf("read initial CPU times: %w", err)
	}

	if len(first) == 0 {
		return 0, fmt.Errorf("no CPU statistics available")
	}

	timer := time.NewTimer(interval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return 0, ctx.Err()

	case <-timer.C:
	}

	second, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return 0, fmt.Errorf("read final CPU times: %w", err)
	}

	if len(second) == 0 {
		return 0, fmt.Errorf("no CPU statistics available")
	}

	total1 := totalCPUTime(first[0])
	total2 := totalCPUTime(second[0])

	idle1 := first[0].Idle + first[0].Iowait
	idle2 := second[0].Idle + second[0].Iowait

	totalDelta := total2 - total1
	idleDelta := idle2 - idle1

	if totalDelta <= 0 || idleDelta < 0 || idleDelta > totalDelta {
		return 0, fmt.Errorf("invalid CPU time delta")
	}

	usage := (totalDelta - idleDelta) / totalDelta * 100

	return usage, nil
}

func totalCPUTime(t cpu.TimesStat) float64 {
	return t.User +
		t.System +
		t.Idle +
		t.Nice +
		t.Iowait +
		t.Irq +
		t.Softirq +
		t.Steal
}
