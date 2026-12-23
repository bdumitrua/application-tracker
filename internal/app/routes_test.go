package app

import (
	"context"
	"slices"
	"testing"
	"testing/fstest"

	"golang.org/x/crypto/bcrypt"

	"github.com/bdumitrua/application-tracker-go/internal/db"
)

func TestEveryLimitBelongsToARoute(t *testing.T) {
	dir := t.TempDir()
	conn, err := db.Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	instance, err := New(Config{DataDir: dir, UI: fstest.MapFS{}, PasswordCost: bcrypt.MinCost}, conn)
	if err != nil {
		t.Fatal(err)
	}
	routes := append(instance.Guarded(), instance.Open()...)
	for pattern := range bodies {
		if !slices.Contains(routes, pattern) {
			t.Errorf("%s is no route: its limit is not in force", pattern)
		}
	}
	for pattern := range uploads {
		if !slices.Contains(routes, pattern) {
			t.Errorf("%s is no route: an upload has no time to arrive", pattern)
		}
	}
}
