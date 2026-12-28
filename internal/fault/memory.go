package fault

import (
	"context"
	"fmt"
	"time"
)

type MemoryFault struct{}

func (f *MemoryFault) Execute(
	ctx context.Context,
	spec Spec,
) error {
	if spec.MemoryMB <= 0 || spec.MemoryMB > 256 {
		return fmt.Errorf(
			"memory limit must be between 1 and 256 MB",
		)
	}

	size := spec.MemoryMB * 1024 * 1024

	data := make([]byte, size)

	for i := range data {
		data[i] = byte(i % 256)
	}

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			// Keep the allocation alive until cancellation.
			_ = data[0]
		}
	}
}
