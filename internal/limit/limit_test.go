package limit_test

import (
	"context"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/limit"
)

func TestCounterStartsAgainAfterTheWindow(t *testing.T) {
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	counter := limit.NewCounter(func() time.Time { return now }, 2, time.Minute)
	take := func(key string, want bool) {
		t.Helper()
		if got := counter.Take(key); got != want {
			t.Fatalf("%s at %s: allowed = %v, want %v", key, now.Format(time.TimeOnly), got, want)
		}
	}
	take("a", true)
	now = now.Add(30 * time.Second)
	take("a", true)
	take("a", false)
	take("b", true)
	now = now.Add(30 * time.Second)
	take("a", true)
	take("b", true)
	take("b", false)
	counter.Clear("b")
	take("b", true)
}

func TestGateLetsTheNextOneInWhenAPlaceIsFree(t *testing.T) {
	gate, ctx := limit.NewGate(1, 20*time.Millisecond), context.Background()
	leave, ok := gate.Enter(ctx, "a")
	if !ok {
		t.Fatal("the first one did not get in")
	}
	if _, ok := gate.Enter(ctx, "a"); ok {
		t.Fatal("two are inside")
	}
	other, ok := gate.Enter(ctx, "b")
	if !ok {
		t.Fatal("another key waits for this one")
	}
	other()

	patient := limit.NewGate(1, time.Minute)
	leavePatient, _ := patient.Enter(ctx, "a")
	entered := make(chan bool)
	go func() {
		leaveNext, ok := patient.Enter(ctx, "a")
		if ok {
			leaveNext()
		}
		entered <- ok
	}()
	leavePatient()
	if !<-entered {
		t.Fatal("the one who waited did not get the free place")
	}
	leave()
	if leave, ok = gate.Enter(ctx, "a"); !ok {
		t.Fatal("a free place was not given")
	}
	leave()
}
