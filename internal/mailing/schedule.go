package mailing

import (
	"slices"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

// ScheduleType tells how a schedule repeats.
type ScheduleType string

// The types of schedules.
const (
	Interval ScheduleType = "interval"
	Weekdays ScheduleType = "weekdays"
	Once     ScheduleType = "once"
)

var scheduleTypes = []ScheduleType{Interval, Weekdays, Once}

// Schedule is when posts go out, on the wall clock of the account.
type Schedule struct {
	Type      ScheduleType `json:"type"`
	EveryDays *int64       `json:"every_days"`
	StartDate *string      `json:"start_date"`
	// Weekdays are 1 = Monday … 7 = Sunday, sorted.
	Weekdays []int64 `json:"weekdays"`
	Date     *string `json:"date"`
	Time     string  `json:"time"`
}

// Slot is a planned time "2006-01-02 15:04" on the wall clock of the account, or "" for none. It does not change with the
// time zone, only the moment it stands for does.
type Slot string

// In is the moment of a slot in a time zone.
func (s Slot) In(zone *time.Location) time.Time {
	return settings.Moment(string(s), zone)
}

func (s Schedule) slot(day time.Time) Slot { return Slot(day.Format(time.DateOnly) + " " + s.Time) }

// Next returns the first slot after a moment.
func (s Schedule) Next(after time.Time, zone *time.Location) Slot {
	// Days are counted in UTC, where each has 24 hours
	year, month, day := after.In(zone).Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	switch s.Type {
	case Once:
		if slot := Slot(*s.Date + " " + s.Time); slot.In(zone).After(after) {
			return slot
		}
	case Weekdays:
		for days := range 8 {
			next := today.AddDate(0, 0, days)
			if !slices.Contains(s.Weekdays, isoWeekday(next)) {
				continue
			}
			if slot := s.slot(next); slot.In(zone).After(after) {
				return slot
			}
		}
	case Interval:
		start, _ := time.Parse(time.DateOnly, *s.StartDate)
		step := int(*s.EveryDays)
		// By the seconds: a duration holds no more than 292 years
		const secondsPerDay = 24 * 60 * 60
		passed := max(0, int((today.Unix()-start.Unix())/secondsPerDay))
		next := start.AddDate(0, 0, passed/step*step)
		if slot := s.slot(next); slot.In(zone).After(after) {
			return slot
		}
		return s.slot(next.AddDate(0, 0, step))
	}
	return ""
}

func isoWeekday(day time.Time) int64 { return int64((day.Weekday()+6)%7) + 1 }

func (s Schedule) equal(other Schedule) bool {
	return s.Type == other.Type && s.Time == other.Time && slices.Equal(s.Weekdays, other.Weekdays) &&
		same(s.EveryDays, other.EveryDays) && same(s.StartDate, other.StartDate) && same(s.Date, other.Date)
}

func same[T comparable](a, b *T) bool { return a == b || (a != nil && b != nil && *a == *b) }
