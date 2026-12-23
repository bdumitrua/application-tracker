package action

import (
	"testing"
	"time"
)

func day(text string) time.Time {
	date, err := time.Parse(time.DateOnly, text)
	if err != nil {
		panic(err)
	}
	return date
}

func TestACT_4_NextDateOfASeries(t *testing.T) {
	until, count := "2026-02-10", int64(3)
	for name, test := range map[string]struct {
		rule              Rule
		from, today, want string
	}{
		"every day":               {Rule{Frequency: "daily", Interval: 1}, "2026-01-05", "2026-01-05", "2026-01-06"},
		"every third day":         {Rule{Frequency: "daily", Interval: 3}, "2026-01-05", "2026-01-01", "2026-01-08"},
		"missed days are skipped": {Rule{Frequency: "daily", Interval: 3}, "2026-01-05", "2026-01-12", "2026-01-14"},
		"another day of the week": {Rule{Frequency: "weekly", Interval: 1, Weekdays: []int{4, 1}}, "2026-01-05", "2026-01-05", "2026-01-08"},
		"every second week":       {Rule{Frequency: "weekly", Interval: 2, Weekdays: []int{1, 4}}, "2026-01-08", "2026-01-08", "2026-01-19"},
		"a Sunday":                {Rule{Frequency: "weekly", Interval: 1, Weekdays: []int{7}}, "2026-01-05", "2026-01-05", "2026-01-11"},
		"a short month":           {Rule{Frequency: "monthly", Interval: 1, MonthDay: 31}, "2026-01-31", "2026-01-31", "2026-02-28"},
		"back to the day":         {Rule{Frequency: "monthly", Interval: 1, MonthDay: 31}, "2026-02-28", "2026-02-28", "2026-03-31"},
		"over the end of a year":  {Rule{Frequency: "monthly", Interval: 3, MonthDay: 15}, "2025-11-15", "2025-11-15", "2026-02-15"},
		"on the last date":        {Rule{Frequency: "monthly", Interval: 1, MonthDay: 10, Ends: "until", Until: &until}, "2026-01-10", "2026-01-10", "2026-02-10"},
		"after the last date":     {Rule{Frequency: "monthly", Interval: 1, MonthDay: 11, Ends: "until", Until: &until}, "2026-01-11", "2026-01-11", ""},
		"the last of a count":     {Rule{Frequency: "daily", Interval: 1, Ends: "count", Count: &count, Occurrence: 2}, "2026-01-05", "2026-01-05", "2026-01-06"},
		"after the count":         {Rule{Frequency: "daily", Interval: 1, Ends: "count", Count: &count, Occurrence: 3}, "2026-01-05", "2026-01-05", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got := ""
			if date, more := test.rule.next(day(test.from), day(test.today)); more {
				got = date.Format(time.DateOnly)
			}
			if got != test.want {
				t.Fatalf("next = %q, want %q", got, test.want)
			}
		})
	}
}

func TestACT_7_FireTimeOfAReminder(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	// The clocks go forward on this night
	date, clock, at := "2026-03-29", "10:00", "2026-03-29 09:15"
	hour, dayBefore, dayAndHour := int64(60), int64(1440), int64(1500)
	for name, test := range map[string]struct {
		date, clock *string
		reminder    Reminder
		want        string
	}{
		"an hour before":                    {&date, &clock, Reminder{OffsetMinutes: &hour}, "2026-03-29T07:00:00Z"},
		"a day before keeps the wall clock": {&date, &clock, Reminder{OffsetMinutes: &dayBefore}, "2026-03-28T09:00:00Z"},
		"a day and an hour":                 {&date, &clock, Reminder{OffsetMinutes: &dayAndHour}, "2026-03-28T08:00:00Z"},
		"all day counts from the set time":  {&date, nil, Reminder{OffsetMinutes: &dayBefore}, "2026-03-28T08:30:00Z"},
		"an exact time":                     {nil, nil, Reminder{At: &at}, "2026-03-29T07:15:00Z"},
		"an offset without a date":          {nil, nil, Reminder{OffsetMinutes: &hour}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			got := ""
			if fireAt := (schedule{berlin, "09:30"}).fireAt(test.date, test.clock, &test.reminder); fireAt != nil {
				got = *fireAt
			}
			if got != test.want {
				t.Fatalf("fireAt = %q, want %q", got, test.want)
			}
		})
	}
}

func TestACT_7_ASkippedHourMovesForwardWestOfUTCToo(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// 02:30 does not exist on the day before
	date, clock, dayBefore := "2026-03-09", "02:30", int64(1440)
	got := (schedule{newYork, "10:00"}).fireAt(&date, &clock, &Reminder{OffsetMinutes: &dayBefore})
	if want := "2026-03-08T07:30:00Z"; *got != want {
		t.Fatalf("fireAt = %q, want %q: 03:30 on the clock", *got, want)
	}
}
