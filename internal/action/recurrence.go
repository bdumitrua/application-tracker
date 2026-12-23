package action

import (
	"slices"
	"time"
)

// Rule says how an action repeats. The next instance appears when the current one is closed.
type Rule struct {
	Frequency string  `json:"frequency"`
	Interval  int     `json:"interval"`
	Weekdays  []int   `json:"weekdays"`
	Ends      string  `json:"ends"`
	Until     *string `json:"until"`
	Count     *int64  `json:"count"`
	// Occurrence is the number of this instance in the series, from 1.
	Occurrence int64 `json:"occurrence"`
	// MonthDay is the day a monthly series returns to after a shorter month. It is stored only.
	MonthDay int `json:"month_day,omitempty"`
}

// next is the date of the instance after the one on from: the first date of the rule that is not before today. There is
// none when the series ends earlier.
func (r *Rule) next(from, today time.Time) (time.Time, bool) {
	date, _ := r.skip(r.following(from), today)
	for date.Before(today) {
		date = r.following(date)
	}
	return date, !r.isOverBy(date)
}

// isOverBy tells whether the series ends before the instance after this one, which would be on date.
func (r *Rule) isOverBy(date time.Time) bool {
	return r.Ends == "count" && r.Occurrence >= *r.Count || r.Ends == "until" && date.Format(time.DateOnly) > *r.Until
}

// skip goes from a date of the rule to a later one that is not after to, over most of the dates between them, and tells
// how many it went over. A series may have tens of thousands of dates; a monthly one has few and is not skipped.
func (r *Rule) skip(date, to time.Time) (time.Time, int64) {
	days, dates := r.Interval, 1
	switch r.Frequency {
	case "daily":
	case "weekly":
		days, dates = 7*r.Interval, len(r.Weekdays)
	default:
		return date, 0
	}
	cycles := max(0, int(to.Sub(date)/(24*time.Hour))/days)
	return date.AddDate(0, 0, cycles*days), int64(cycles * dates)
}

// occurrences are the dates of a range on which the instances after the open one on from would be, each closed on time.
func (r *Rule) occurrences(from, today, start, end time.Time) []time.Time {
	var dates []time.Time
	rule := *r
	first, _ := rule.next(from, today)
	date, skipped := rule.skip(first, start)
	rule.Occurrence += skipped
	for !rule.isOverBy(date) && !date.After(end) {
		if !date.Before(start) {
			dates = append(dates, date)
		}
		rule.Occurrence++
		date = rule.following(date)
	}
	return dates
}

// following is the first date of the rule after a date, whatever the end of the series is.
func (r *Rule) following(date time.Time) time.Time {
	switch r.Frequency {
	case "daily":
		return date.AddDate(0, 0, r.Interval)
	case "weekly":
		today := isoWeekday(date)
		weekdays := slices.Sorted(slices.Values(r.Weekdays))
		for _, weekday := range weekdays {
			if weekday > today {
				return date.AddDate(0, 0, weekday-today)
			}
		}
		return date.AddDate(0, 0, 7*r.Interval+weekdays[0]-today)
	default:
		day := r.MonthDay
		if day == 0 {
			day = date.Day()
		}
		first := time.Date(date.Year(), date.Month()+time.Month(r.Interval), 1, 0, 0, 0, 0, time.UTC)
		return first.AddDate(0, 0, min(day, first.AddDate(0, 1, -1).Day())-1)
	}
}

// isoWeekday counts from Monday = 1 to Sunday = 7.
func isoWeekday(date time.Time) int { return (int(date.Weekday())+6)%7 + 1 }
