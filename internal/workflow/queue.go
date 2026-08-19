package workflow

import (
	"example.com/field-notes/internal/model"
	"sort"
)

type Queue struct{ items []model.Observation }

func BuildQueue(items []model.Observation) Queue {
	copyItems := append([]model.Observation(nil), items...)
	sort.SliceStable(copyItems, func(i, j int) bool { return copyItems[i].UpdatedAt.Before(copyItems[j].UpdatedAt) })
	return Queue{items: copyItems}
}

func (q Queue) First() (model.Observation, bool) {
	if len(q.items) == 0 {
		return model.Observation{}, false
	}
	return q.items[0], true
}

func (q Queue) Items() []model.Observation { return append([]model.Observation(nil), q.items...) }
