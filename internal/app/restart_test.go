package app_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

func TestINST_5_ARestartKeepsSessionsAndPlannedReminders(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	for _, at := range []string{"13:00", "15:00"} {
		add(t, client, "/actions", interview(object{
			"title": "Созвон в " + at, "date": "2026-01-05", "time": at, "reminders": []object{{"offset_minutes": 0}},
		}))
	}

	instance.Clock.Add(2 * time.Hour)
	instance.Restart(t)
	client.Get(t, "/actions/1").Want(t, http.StatusOK)
	remind := func() {
		t.Helper()
		if err := instance.App.SendReminders(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	remind()
	want(t, "messages missed while it was off", recorder.sent, "[]")
	instance.Clock.Add(time.Hour)
	remind()
	remind()
	if len(recorder.sent) != 1 {
		t.Fatalf("messages after the restart = %q, want the one of 15:00", recorder.sent)
	}
}
