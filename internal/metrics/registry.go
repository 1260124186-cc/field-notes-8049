package metrics

import "sync"

type Registry struct {
	mu       sync.RWMutex
	counters map[string]*Counter
}

func NewRegistry() *Registry { return &Registry{counters: make(map[string]*Counter)} }
func (r *Registry) Counter(name string) *Counter {
	r.mu.Lock()
	defer r.mu.Unlock()
	if item, ok := r.counters[name]; ok {
		return item
	}
	item := &Counter{}
	r.counters[name] = item
	return item
}
func (r *Registry) Snapshot() map[string]int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]int64, len(r.counters))
	for name, item := range r.counters {
		out[name] = item.Value()
	}
	return out
}
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.counters))
	for name := range r.counters {
		out = append(out, name)
	}
	return out
}
func (r *Registry) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, item := range r.counters {
		item.Reset()
	}
}
