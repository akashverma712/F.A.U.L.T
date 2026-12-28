
package fault

import (
	"context"
	"errors"
	"sort"
	"sync"
)

type CleanupFunc func(context.Context) error

type CleanupManager struct {
	mu       sync.Mutex
	cleanups map[string][]CleanupFunc
}

func NewCleanupManager() *CleanupManager {
	return &CleanupManager{
		cleanups: make(map[string][]CleanupFunc),
	}
}

func (m *CleanupManager) Add(id string, fn CleanupFunc) error {
	if id == "" {
		return errors.New("cleanup id is required")
	}
	if fn == nil {
		return errors.New("cleanup function is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanups[id] = append(m.cleanups[id], fn)
	return nil
}

func (m *CleanupManager) Run(ctx context.Context, id string) error {
	m.mu.Lock()
	functions := m.cleanups[id]
	delete(m.cleanups, id)
	m.mu.Unlock()

	var result error

	for i := len(functions) - 1; i >= 0; i-- {
		result = errors.Join(result, functions[i](ctx))
	}

	return result
}

func (m *CleanupManager) RunAll(ctx context.Context) error {
	m.mu.Lock()

	ids := make([]string, 0, len(m.cleanups))
	for id := range m.cleanups {
		ids = append(ids, id)
	}

	m.mu.Unlock()

	sort.Strings(ids)

	var result error
	for _, id := range ids {
		result = errors.Join(result, m.Run(ctx, id))
	}

	return result
}

func (m *CleanupManager) Pending() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.cleanups)
}
