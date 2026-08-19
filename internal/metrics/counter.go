package metrics

import "sync/atomic"

type Counter struct{ value atomic.Int64 }

func (c *Counter) Add(delta int64) { c.value.Add(delta) }

func (c *Counter) Value() int64 { return c.value.Load() }

func (c *Counter) Reset() { c.value.Store(0) }
