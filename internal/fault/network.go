package fault

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

type NetworkFault struct{}

func (f *NetworkFault) Execute(
	ctx context.Context,
	spec Spec,
) error {
	if spec.Latency < 0 || spec.Latency > 5000 {
		return fmt.Errorf("latency must be between 0 and 5000 ms")
	}

	if spec.PacketLoss < 0 || spec.PacketLoss > 100 {
		return fmt.Errorf("packet loss must be between 0 and 100 percent")
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			if spec.PacketLoss > 0 {
				lost := rand.Intn(100) < spec.PacketLoss
				_ = lost
			}

			if spec.Latency > 0 {
				delay := time.Duration(spec.Latency) * time.Millisecond
				timer := time.NewTimer(delay)

				select {
				case <-ctx.Done():
					timer.Stop()
					return ctx.Err()
				case <-timer.C:
				}
			}
		}
	}
}
