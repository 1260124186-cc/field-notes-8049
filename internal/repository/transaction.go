package repository

import (
	"example.com/field-notes/internal/model"
	"sync"
)

type Transaction struct {
	mu      sync.Mutex
	pending []model.Event
	closed  bool
}

func NewTransaction() *Transaction { return &Transaction{pending: make([]model.Event, 0, 8)} }
func (t *Transaction) Add(event model.Event) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return false
	}
	t.pending = append(t.pending, event)
	return true
}
func (t *Transaction) Pending() []model.Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]model.Event(nil), t.pending...)
}
func (t *Transaction) Commit(store *EventStore) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return 0
	}
	for _, event := range t.pending {
		store.Append(event)
	}
	count := len(t.pending)
	t.pending = nil
	t.closed = true
	return count
}
func (t *Transaction) Rollback() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	count := len(t.pending)
	t.pending = nil
	t.closed = true
	return count
}
func (t *Transaction) Closed() bool { t.mu.Lock(); defer t.mu.Unlock(); return t.closed }
func (t *Transaction) Size() int    { t.mu.Lock(); defer t.mu.Unlock(); return len(t.pending) }
