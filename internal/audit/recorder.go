package audit

import (
	"sync"
	"time"
)

type Record struct {
	Action string
	Entity string
	At     time.Time
}

type Recorder struct {
	mu      sync.Mutex
	records []Record
}

func NewRecorder() *Recorder { return &Recorder{records: make([]Record, 0, 16)} }

func (r *Recorder) Add(action, entity string, at time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, Record{Action: action, Entity: entity, At: at})
}

func (r *Recorder) List() []Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Record(nil), r.records...)
}
