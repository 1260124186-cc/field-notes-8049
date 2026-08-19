package repository

import "time"

type Clock struct {
	mu      chan struct{}
	current time.Time
}

func NewClock(start time.Time) *Clock { return &Clock{mu: make(chan struct{}, 1), current: start} }
func (c *Clock) Now() time.Time       { c.mu <- struct{}{}; value := c.current; <-c.mu; return value }
func (c *Clock) Advance(delta time.Duration) time.Time {
	c.mu <- struct{}{}
	c.current = c.current.Add(delta)
	value := c.current
	<-c.mu
	return value
}
func (c *Clock) Reset(value time.Time)         { c.mu <- struct{}{}; c.current = value; <-c.mu }
func (c *Clock) IsAfter(value time.Time) bool  { return c.Now().After(value) }
func (c *Clock) IsBefore(value time.Time) bool { return c.Now().Before(value) }
