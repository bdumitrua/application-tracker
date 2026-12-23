package limit

import (
	"context"
	"sync"
	"time"
)

// Gate lets a number of requests of each key in at once. The others wait for their turn, but not forever.
type Gate struct {
	most     int
	patience time.Duration

	mu     sync.Mutex
	places map[string]*place
}

// place is there while anyone is inside or waits.
type place struct {
	inside chan struct{}
	people int
}

// NewGate returns a gate that lets most requests of a key in and makes another one wait for up to patience.
func NewGate(most int, patience time.Duration) *Gate {
	return &Gate{most: most, patience: patience, places: map[string]*place{}}
}

// Enter waits for a turn. Whoever is let in calls leave; ok is false when the turn did not come.
func (g *Gate) Enter(ctx context.Context, key string) (leave func(), ok bool) {
	at := g.come(key)
	timer := time.NewTimer(g.patience)
	defer timer.Stop()
	select {
	case at.inside <- struct{}{}:
		return func() {
			<-at.inside
			g.goAway(key)
		}, true
	case <-timer.C:
	case <-ctx.Done():
	}
	g.goAway(key)
	return nil, false
}

func (g *Gate) come(key string) *place {
	g.mu.Lock()
	defer g.mu.Unlock()
	at := g.places[key]
	if at == nil {
		at = &place{inside: make(chan struct{}, g.most)}
		g.places[key] = at
	}
	at.people++
	return at
}

func (g *Gate) goAway(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.places[key].people--; g.places[key].people == 0 {
		delete(g.places, key)
	}
}
