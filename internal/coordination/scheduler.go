package coordination

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/akashverma712/faultline/internal/agent"
)

type Scheduler struct {
	agents  *agent.Store
	mu      sync.Mutex
	running bool
}

func NewScheduler(agents *agent.Store) *Scheduler {
	return &Scheduler{
		agents: agents,
	}
}

func (s *Scheduler) Run(
	ctx context.Context,
	interval time.Duration,
	check func(context.Context) error,
) {
	if interval <= 0 {
		interval = 5 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("FAULTLINE SCHEDULER STARTED")

	for {
		select {
		case <-ctx.Done():
			log.Println("Scheduler shutting down")
			return

		case <-ticker.C:
			s.mu.Lock()

			if s.running {
				s.mu.Unlock()
				continue
			}

			s.running = true
			s.mu.Unlock()

			err := check(ctx)

			s.mu.Lock()
			s.running = false
			s.mu.Unlock()

			if err != nil && ctx.Err() == nil {
				log.Printf("scheduler error: %v", err)
			}
		}
	}
}
