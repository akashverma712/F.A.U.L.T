
package process

import (
	"context"
	"sync"
)

type Manager struct {
	mu      sync.Mutex
	running map[string]context.CancelFunc
}

func NewManager() *Manager {
	return &Manager{
		running: make(map[string]context.CancelFunc),
	}
}

func (m *Manager) Register(id string, cancel context.CancelFunc) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.running[id] = cancel
}

func (m *Manager) Stop(id string) bool {
	m.mu.Lock()
	cancel, exists := m.running[id]
	m.mu.Unlock()

	if !exists {
		return false
	}

	cancel()
	return true
}

func (m *Manager) Remove(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.running, id)
}

func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, cancel := range m.running {
		cancel()
	}
}
