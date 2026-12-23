package app_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

func TestINST_5_ARestartKeepsPlannedMailings(t *testing.T) {
	m := newMailer(t)
	add(t, m.Client, "/mailings", twoChats(nil))
	m.Restart(t)
	m.tick(t, time.Hour)
	m.wantPosts(t, "1 2/0: Привет!")
	// The second chat waits for its pause, and the first one does not go again
	m.Restart(t)
	m.tick(t, 2*time.Minute)
	m.tick(t, time.Minute)
	m.wantPosts(t, "1 2/0: Привет!", "1 1/0: Привет!")
}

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
