package action

import (
	"fmt"
	"strings"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

var typeLabels = map[string]string{
	"interview": "Собеседование", "test_task": "Тестовое задание", "reach_out": "Связаться",
	"follow_up": "Проверить / дождаться ответа", "other": "Другое",
}

var months = []string{
	"января", "февраля", "марта", "апреля", "мая", "июня",
	"июля", "августа", "сентября", "октября", "ноября", "декабря",
}

// message is the text of a reminder; offset is nil for one at an exact time.
func message(action *Action, offset *int64, today time.Time, publicURL string) string {
	lines := []string{heading(action.Type, offset, action.Time == nil), action.Title}
	if action.Application != nil {
		lines = append(lines, action.Application.JobTitle)
	}
	if action.Date != nil {
		lines = append(lines, when(action, today))
	}
	for _, key := range []string{"location", "task_url", "url"} {
		if place, ok := action.Details[key].(string); ok {
			label := "Место: "
			if httpx.IsURL(place) {
				label = "Ссылка: "
			}
			lines = append(lines, label+place)
		}
	}
	return strings.Join(append(lines, fmt.Sprintf("Открыть: %s/actions/%d", publicURL, action.ID)), "\n")
}

func heading(actionType string, offset *int64, isAllDay bool) string {
	text := "⏰ " + typeLabels[actionType]
	if offset == nil {
		return text
	}
	minutes := int(*offset)
	switch {
	case minutes == 0 && isAllDay:
		return text + " сегодня"
	case minutes == 0:
		return text + " сейчас"
	case minutes == minutesPerDay:
		return text + " завтра"
	case minutes%minutesPerDay == 0:
		days := minutes / minutesPerDay
		return fmt.Sprintf("%s через %d %s", text, days, httpx.Plural(days, "день", "дня", "дней"))
	case minutes%60 == 0:
		return fmt.Sprintf("%s через %d %s", text, minutes/60, httpx.Plural(minutes/60, "час", "часа", "часов"))
	default:
		return fmt.Sprintf("%s через %d %s", text, minutes, httpx.Plural(minutes, "минуту", "минуты", "минут"))
	}
}

func when(action *Action, today time.Time) string {
	date, _ := time.Parse(time.DateOnly, *action.Date)
	text := fmt.Sprintf("%d %s", date.Day(), months[date.Month()-1])
	switch {
	case date.Equal(today):
		text = "Сегодня"
	case date.Equal(today.AddDate(0, 0, 1)):
		text = "Завтра"
	}
	if action.Time == nil {
		return text
	}
	text += ", " + *action.Time
	if action.DurationMinutes != nil {
		start, _ := time.Parse("15:04", *action.Time)
		text += "–" + start.Add(time.Duration(*action.DurationMinutes)*time.Minute).Format("15:04")
	}
	return text
}
