package account

import (
	"sync"
	"time"
)

// Failed sign-ins allowed per email and IP within the window (AUTH-3).
const (
	maxFailures   = 5
	failureWindow = time.Minute
)

type attempts struct {
	count int
	until time.Time
}

// limiter counts failed sign-ins in memory: a restart forgets them, which costs an attacker nothing worth storing.
type limiter struct {
	now  func() time.Time
	mu   sync.Mutex
	keys map[string]attempts
}

func newLimiter(now func() time.Time) *limiter {
	return &limiter{now: now, keys: map[string]attempts{}}
}

// take counts one attempt; it is false when the key has used up its attempts.
func (l *limiter) take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for other, used := range l.keys {
		if !used.until.After(now) {
			delete(l.keys, other)
		}
	}
	used, ok := l.keys[key]
	if !ok {
		used.until = now.Add(failureWindow)
	}
	if used.count >= maxFailures {
		return false
	}
	used.count++
	l.keys[key] = used
	return true
}

func (l *limiter) clear(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.keys, key)
}
