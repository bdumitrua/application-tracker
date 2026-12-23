package mailing_test

import (
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/mailing"
)

func TestMAIL_12_NextTimeOfASchedule(t *testing.T) {
	date, days := func(text string) *string { return &text }, func(number int64) *int64 { return &number }
	interval := mailing.Schedule{Type: mailing.Interval, EveryDays: days(2), StartDate: date("2026-01-04"), Time: "15:00"}
	ancient := mailing.Schedule{Type: mailing.Interval, EveryDays: days(1), StartDate: date("0001-01-01"), Time: "15:00"}
	weekdays := mailing.Schedule{Type: mailing.Weekdays, Weekdays: []int64{3, 5}, Time: "09:00"}
	once := mailing.Schedule{Type: mailing.Once, Date: date("2026-03-29"), Time: "02:30"}
	tests := map[string]struct {
		schedule mailing.Schedule
		zone     string
		after    string
		want     string
	}{
		"interval before its start":              {interval, "UTC", "2026-01-01T00:00:00Z", "2026-01-04 15:00 = 2026-01-04T15:00:00Z"},
		"interval between two days":              {interval, "UTC", "2026-01-05T12:00:00Z", "2026-01-06 15:00 = 2026-01-06T15:00:00Z"},
		"interval at the very moment":            {interval, "UTC", "2026-01-06T15:00:00Z", "2026-01-08 15:00 = 2026-01-08T15:00:00Z"},
		"interval in a zone ahead":               {interval, "Asia/Tbilisi", "2026-01-06T12:00:00Z", "2026-01-08 15:00 = 2026-01-08T11:00:00Z"},
		"interval keeps the clock in summer":     {interval, "Europe/Berlin", "2026-03-29T10:00:00Z", "2026-03-29 15:00 = 2026-03-29T13:00:00Z"},
		"interval from an ancient date":          {ancient, "UTC", "2026-01-05T12:00:00Z", "2026-01-05 15:00 = 2026-01-05T15:00:00Z"},
		"weekdays later in the week":             {weekdays, "UTC", "2026-01-07T09:00:00Z", "2026-01-09 09:00 = 2026-01-09T09:00:00Z"},
		"weekdays in the next week":              {weekdays, "UTC", "2026-01-09T10:00:00Z", "2026-01-14 09:00 = 2026-01-14T09:00:00Z"},
		"weekdays by the date of the zone":       {weekdays, "Asia/Tokyo", "2026-01-06T20:00:00Z", "2026-01-07 09:00 = 2026-01-07T00:00:00Z"},
		"once ahead":                             {once, "UTC", "2026-01-05T12:00:00Z", "2026-03-29 02:30 = 2026-03-29T02:30:00Z"},
		"once that has passed":                   {once, "UTC", "2026-03-29T02:30:00Z", ""},
		"once in an hour that the clocks skip":   {once, "Europe/Berlin", "2026-01-05T12:00:00Z", "2026-03-29 02:30 = 2026-03-29T01:30:00Z"},
		"once skipped by the clocks, afterwards": {once, "Europe/Berlin", "2026-03-29T01:30:00Z", ""},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			zone, err := time.LoadLocation(test.zone)
			if err != nil {
				t.Fatal(err)
			}
			after, err := time.Parse(time.RFC3339, test.after)
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if slot := test.schedule.Next(after, zone); slot != "" {
				got = string(slot) + " = " + slot.In(zone).UTC().Format(time.RFC3339)
			}
			if got != test.want {
				t.Fatalf("next = %q, want %q", got, test.want)
			}
		})
	}
}
