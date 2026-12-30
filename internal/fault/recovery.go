package fault

import (
	"context"
	"errors"
	"fmt"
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
		return Recovery{}, errors.New("recovery context is required")
	}

	if experimentID == uuid.Nil {
		return Recovery{}, errors.New("experiment ID is required")
	}

	if target == "" {
		return Recovery{}, errors.New("recovery target is required")
	}

	if recover == nil {
		return Recovery{}, errors.New("recovery function is required")
	}

	if err := ctx.Err(); err != nil {
		return Recovery{}, err
	}

	recovery := Recovery{
		ID:           uuid.New(),
		ExperimentID: experimentID,
		Target:       target,
		Status:       RecoveryPending,
	}

	if m.store != nil {
		if err := m.store.Create(ctx, recovery); err != nil {
			return Recovery{}, fmt.Errorf("persist recovery operation: %w", err)
		}
	}

	m.mu.Lock()
	m.operations[recovery.ID] = recovery
	m.mu.Unlock()

	go m.execute(ctx, recovery, recover)

	return recovery, nil
}

func (m *RecoveryManager) execute(
	parent context.Context,
	recovery Recovery,
	recover RecoveryFunc,
) {
	ctx, cancel := context.WithCancel(parent)

	m.mu.Lock()
	recovery.Status = RecoveryRunning
	recovery.StartedAt = time.Now().UTC()
	m.cancel[recovery.ID] = cancel
	m.operations[recovery.ID] = recovery
	m.mu.Unlock()

	var executionErr error

	if m.store != nil {
		executionErr = m.store.Update(context.Background(), recovery)
	}

	if executionErr == nil {
		executionErr = recover(ctx, recovery)
	}

	cancel()

	m.mu.Lock()
	delete(m.cancel, recovery.ID)

	recovery.CompletedAt = time.Now().UTC()

	if executionErr != nil {
		recovery.Status = RecoveryFailed
		recovery.Error = executionErr.Error()
	} else {
		recovery.Status = RecoveryCompleted
	}

	m.operations[recovery.ID] = recovery
	m.mu.Unlock()

	if m.store != nil {
		if err := m.store.Update(context.Background(), recovery); err != nil {
			m.mu.Lock()
			recovery.Status = RecoveryFailed
			recovery.Error = errors.Join(executionErr, err).Error()
			m.operations[recovery.ID] = recovery
			m.mu.Unlock()
		}
	}
}

func (m *RecoveryManager) Get(id uuid.UUID) (Recovery, error) {
	if m.store != nil {
		recovery, err := m.store.Get(context.Background(), id)
		if err == nil {
			return recovery, nil
		}

		if !errors.Is(err, ErrRecoveryNotFound) {
			return Recovery{}, err
		}
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	recovery, exists := m.operations[id]
	if !exists {
		return Recovery{}, ErrRecoveryNotFound
	}

	return recovery, nil
}

func (m *RecoveryManager) Cancel(id uuid.UUID) error {
	m.mu.RLock()
	cancel, exists := m.cancel[id]
	m.mu.RUnlock()

	if !exists {
		return ErrRecoveryNotFound
	}

	cancel()
	return nil
}

func (m *RecoveryManager) List() []Recovery {
	m.mu.RLock()
	defer m.mu.RUnlock()

	operations := make([]Recovery, 0, len(m.operations))

	for _, recovery := range m.operations {
		operations = append(operations, recovery)
	}

	return operations
}

func (m *RecoveryManager) ListByExperiment(
	experimentID uuid.UUID,
) ([]Recovery, error) {
	if m.store != nil {
		return m.store.ListByExperiment(
			context.Background(),
			experimentID,
		)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	var operations []Recovery

	for _, recovery := range m.operations {
		if recovery.ExperimentID == experimentID {
			operations = append(operations, recovery)
		}
	}

	return operations, nil
}
