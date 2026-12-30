package fault

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrRecoveryNotFound = errors.New("recovery operation not found")

type RecoveryStatus string

const (
	RecoveryPending   RecoveryStatus = "pending"
	RecoveryRunning   RecoveryStatus = "running"
	RecoveryCompleted RecoveryStatus = "completed"
	RecoveryFailed    RecoveryStatus = "failed"
	RecoveryCancelled RecoveryStatus = "cancelled"
)

type Recovery struct {
	ID           uuid.UUID      `json:"id"`
	ExperimentID uuid.UUID      `json:"experiment_id"`
	Target       string         `json:"target"`
	Status       RecoveryStatus `json:"status"`
	Error        string         `json:"error,omitempty"`
	StartedAt    time.Time      `json:"started_at,omitempty"`
	CompletedAt  time.Time      `json:"completed_at,omitempty"`
}

type RecoveryFunc func(context.Context, Recovery) error

type RecoveryRepository interface {
	Create(context.Context, Recovery) error
	Update(context.Context, Recovery) error
	Get(context.Context, uuid.UUID) (Recovery, error)
	ListByExperiment(context.Context, uuid.UUID) ([]Recovery, error)
}

type RecoveryManager struct {
	mu         sync.RWMutex
	operations map[uuid.UUID]Recovery
	cancel     map[uuid.UUID]context.CancelFunc
	store      RecoveryRepository
}

func NewRecoveryManager(stores ...RecoveryRepository) *RecoveryManager {
	manager := &RecoveryManager{
		operations: make(map[uuid.UUID]Recovery),
		cancel:     make(map[uuid.UUID]context.CancelFunc),
	}

	if len(stores) > 0 {
		manager.store = stores[0]
	}

	return manager
}

func (m *RecoveryManager) Start(
	ctx context.Context,
	experimentID uuid.UUID,
	target string,
	recover RecoveryFunc,
) (Recovery, error) {
	if ctx == nil {
		return Recovery{}, errors.New("context is required")
	}

	if err := ctx.Err(); err != nil {
		return Recovery{}, err
	}

	if experimentID == uuid.Nil {
		return Recovery{}, errors.New("experiment ID is required")
	}

	target = strings.TrimSpace(target)

	if target == "" {
		return Recovery{}, errors.New("recovery target is required")
	}

	if recover == nil {
		return Recovery{}, errors.New("recovery function is required")
	}

	recovery := Recovery{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		Target:       target,
		Status:       RecoveryPending,
	}

	if m.store != nil {
		persistCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := m.store.Create(persistCtx, recovery)
		cancel()

		if err != nil {
			return Recovery{}, fmt.Errorf(
				"create recovery record: %w",
				err,
			)
		}
	}

	operationCtx, operationCancel := context.WithCancel(
		context.WithoutCancel(ctx),
	)

	m.mu.Lock()
	m.operations[recovery.ID] = recovery
	m.cancel[recovery.ID] = operationCancel
	m.mu.Unlock()

	go m.execute(operationCtx, recovery, recover)

	return recovery, nil
}

func (m *RecoveryManager) execute(
	ctx context.Context,
	recovery Recovery,
	recover RecoveryFunc,
) {
	defer func() {
		m.mu.Lock()

		cancel := m.cancel[recovery.ID]
		delete(m.cancel, recovery.ID)

		m.mu.Unlock()

		if cancel != nil {
			cancel()
		}
	}()

	m.mu.Lock()

	current, exists := m.operations[recovery.ID]

	if !exists {
		m.mu.Unlock()
		return
	}

	if ctx.Err() != nil {
		m.mu.Unlock()
		m.finish(recovery.ID, ctx.Err())
		return
	}

	current.Status = RecoveryRunning
	current.StartedAt = time.Now().UTC()

	m.operations[recovery.ID] = current
	recovery = current

	m.mu.Unlock()

	if err := m.persist(recovery); err != nil {
		m.finish(
			recovery.ID,
			fmt.Errorf("persist running recovery: %w", err),
		)
		return
	}

	if err := ctx.Err(); err != nil {
		m.finish(recovery.ID, err)
		return
	}

	executionErr := recover(ctx, recovery)

	m.finish(recovery.ID, executionErr)
}

func (m *RecoveryManager) finish(
	id uuid.UUID,
	executionErr error,
) {
	m.mu.Lock()

	recovery, exists := m.operations[id]

	if !exists {
		m.mu.Unlock()
		return
	}

	switch {
	case errors.Is(executionErr, context.Canceled):
		recovery.Status = RecoveryFailed
		recovery.Error = executionErr.Error()

	case errors.Is(executionErr, context.DeadlineExceeded):
		recovery.Status = RecoveryFailed
		recovery.Error = executionErr.Error()

	case executionErr != nil:
		recovery.Status = RecoveryFailed
		recovery.Error = executionErr.Error()

	default:
		recovery.Status = RecoveryCompleted
		recovery.Error = ""
	}

	recovery.CompletedAt = time.Now().UTC()

	m.operations[id] = recovery

	m.mu.Unlock()

	if err := m.persist(recovery); err != nil {
		m.mu.Lock()

		if current, ok := m.operations[id]; ok {
			current.Status = RecoveryFailed
			current.Error = fmt.Sprintf(
				"recovery result persistence failed: %v",
				err,
			)

			m.operations[id] = current
		}

		m.mu.Unlock()
	}
}

func (m *RecoveryManager) persist(recovery Recovery) error {
	if m.store == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	return m.store.Update(ctx, recovery)
}

func (m *RecoveryManager) Get(id uuid.UUID) (Recovery, error) {
	m.mu.RLock()
	recovery, exists := m.operations[id]
	m.mu.RUnlock()

	if exists {
		return recovery, nil
	}

	if m.store != nil {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		return m.store.Get(ctx, id)
	}

	return Recovery{}, ErrRecoveryNotFound
}

func (m *RecoveryManager) Cancel(id uuid.UUID) error {
	m.mu.Lock()

	cancel, exists := m.cancel[id]

	if !exists {
		m.mu.Unlock()
		return ErrRecoveryNotFound
	}

	recovery, exists := m.operations[id]

	if !exists {
		m.mu.Unlock()
		return ErrRecoveryNotFound
	}

	if recovery.Status != RecoveryPending &&
		recovery.Status != RecoveryRunning {
		m.mu.Unlock()
		return ErrRecoveryNotFound
	}

	m.mu.Unlock()

	cancel()

	return nil
}

func (m *RecoveryManager) List() []Recovery {
	m.mu.RLock()
	defer m.mu.RUnlock()

	recoveries := make([]Recovery, 0, len(m.operations))

	for _, recovery := range m.operations {
		recoveries = append(recoveries, recovery)
	}

	sort.Slice(recoveries, func(i, j int) bool {
		return recoveries[i].StartedAt.Before(
			recoveries[j].StartedAt,
		)
	})

	return recoveries
}

func (m *RecoveryManager) ListByExperiment(
	experimentID uuid.UUID,
) ([]Recovery, error) {
	if m.store != nil {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		return m.store.ListByExperiment(ctx, experimentID)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	var recoveries []Recovery

	for _, recovery := range m.operations {
		if recovery.ExperimentID == experimentID {
			recoveries = append(recoveries, recovery)
		}
	}

	sort.Slice(recoveries, func(i, j int) bool {
		return recoveries[i].StartedAt.Before(
			recoveries[j].StartedAt,
		)
	})

	return recoveries, nil
}
