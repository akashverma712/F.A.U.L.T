package coordination

import (
	"context"
	"log"
	"time"

	"github.com/akashverma712/faultline/internal/agent"
	"github.com/akashverma712/faultline/internal/job"
)

type Scheduler struct {
	agents *agent.Store
	jobs   *job.Store
}

func NewScheduler(agents *agent.Store, jobs *job.Store) *Scheduler {
	return &Scheduler{
		agents: agents,
		jobs:   jobs,
	}
}

func (s *Scheduler) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 10 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	s.runCycle(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.runCycle(ctx)
		}
	}
}

func (s *Scheduler) runCycle(ctx context.Context) {
	if s.agents == nil || s.jobs == nil {
		return
	}

	cycleCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	if _, err := s.agents.MarkOffline(cycleCtx, 30*time.Second); err != nil {
		log.Printf("scheduler: mark offline agents: %v", err)
		return
	}

	count, err := s.jobs.RequeueStale(cycleCtx, 30*time.Second)
	if err != nil {
		log.Printf("scheduler: requeue stale jobs: %v", err)
		return
	}

	if count > 0 {
		log.Printf("scheduler: requeued %d stale jobs", count)
	}
}
