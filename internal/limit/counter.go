package limit

import (
	"sync"
	"time"
)

// Counter allows each key a number of events in a window, which starts with the first of them. It counts in memory: a
// restart forgets everything, which gives an attacker nothing worth storing it for.
type Counter struct {
	now    func() time.Time
	most   int
	window time.Duration

	mu    sync.Mutex
	keys  map[string]events
	swept time.Time
}

type events struct {
	count int
	until time.Time
}

// NewCounter returns a counter that allows most events of a key in a window.
func NewCounter(now func() time.Time, most int, window time.Duration) *Counter {
	return &Counter{now: now, most: most, window: window, keys: map[string]events{}}
}

// Take counts one event; it is false when the key has used up its events.
func (c *Counter) Take(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if now.Sub(c.swept) >= c.window {
		for other, used := range c.keys {
			if !used.until.After(now) {
				delete(c.keys, other)
			}
		}
		c.swept = now
	}
	used := c.keys[key]
	if !used.until.After(now) {
		used = events{until: now.Add(c.window)}
	}
	if used.count >= c.most {
		return false
	}
	used.count++
	c.keys[key] = used
	return true
}

// Clear forgets the events of a key.
func (c *Counter) Clear(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.keys, key)
}
