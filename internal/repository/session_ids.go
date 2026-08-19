package repository

import (
	"fmt"
	"sync/atomic"
)

type SessionIDAllocator struct{ sequence atomic.Uint64 }

func (a *SessionIDAllocator) Next() string {
	return fmt.Sprintf("ses-%08d", a.sequence.Add(1))
}
