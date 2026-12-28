package fault

import (
	"context"
	"runtime"
	"sync"
)

type CPUFault struct{}

func (f *CPUFault) Execute(
	ctx context.Context,
	spec Spec,
) error {
	cores := spec.CPUCores

	if cores <= 0 {
		cores = 1
	}

	maxCores := runtime.NumCPU()
	if cores > maxCores {
		cores = maxCores
	}

	var wg sync.WaitGroup

	for i := 0; i < cores; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			var value uint64

			for {
				select {
				case <-ctx.Done():
					return
				default:
					value++
					value *= 3
					value ^= value >> 2
				}
			}
		}()
	}

	wg.Wait()
	return ctx.Err()
}
