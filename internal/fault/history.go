
package fault

import (
	"errors"
	"sync"
)

type History struct {
	mu         sync.RWMutex
	results    []Result
	maxEntries int
}

func NewHistory(maxEntries int) *History {
	if maxEntries <= 0 {
		maxEntries = 1000
	}

	return &History{
		results:    make([]Result, 0),
		maxEntries: maxEntries,
	}
}

func (h *History) Add(result Result) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.results = append(h.results, result)

	if len(h.results) > h.maxEntries {
		h.results = append([]Result(nil), h.results[len(h.results)-h.maxEntries:]...)
	}
}

func (h *History) Get(id string) (Result, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for i := len(h.results) - 1; i >= 0; i-- {
		if h.results[i].ID == id {
			return h.results[i], nil
		}
	}

	return Result{}, errors.New("execution history entry not found")
}

func (h *History) List(limit int) []Result {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if limit <= 0 || limit > len(h.results) {
		limit = len(h.results)
	}

	results := make([]Result, 0, limit)

	for i := len(h.results) - 1; i >= len(h.results)-limit; i-- {
		results = append(results, h.results[i])
	}

	return results
}

func (h *History) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.results)
}

func (h *History) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.results = nil
}
