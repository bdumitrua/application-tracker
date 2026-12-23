package action

import (
	"context"
	"math"
	"slices"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/company"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/dictionary"
	"github.com/bdumitrua/application-tracker-go/internal/fields"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/link"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

var progresses = []string{"planned", "in_progress", "done", "cancelled"}

const defaultInterviewMinutes = 60

// input is what the user fills in. The columns are written as they are.
type input struct {
	columns     map[string]any
	date, clock *string
	progress    *string
	contactIDs  []int64
	reminders   []Reminder
	fieldValues fields.Values
}

// read reads an action; current is nil for a new one.
func read(ctx context.Context, conn db.Querier, in *httpx.Input, current *Action) (*input, error) {
	in.Required("type", "Тип")
	actionType := ""
	if found := httpx.Enum(in, "type", "Тип", dictionary.ActionTypes); found != nil {
		actionType = *found
	}
	data := &input{progress: httpx.Enum(in, "progress", "Состояние", progresses)}
	data.date, data.clock = in.Date("date", "Дата"), in.Clock("time", "Время")
	rule := readRule(in, data.date, current)
	switch {
	case in.Value("date") != nil:
	case rule != nil:
		in.Fail("date", "Для повтора нужна дата.")
	case actionType != "other" && actionType != "":
		in.Fail("date", "Укажите дату.")
	}
	if actionType == "interview" && in.Value("time") == nil {
		in.Fail("time", "Для собеседования нужно указать время.")
	}
	duration := in.Int("duration_minutes", "Длительность", 1, minutesPerDay)
	if actionType != "interview" {
		duration = nil
	} else if duration == nil {
		standard := int64(defaultInterviewMinutes)
		duration = &standard
	}
	data.columns = map[string]any{
		"type": actionType, "title": in.Line("title", "Название"), "date": data.date, "time": data.clock,
		"duration_minutes": duration, "details": encode(readDetails(in.Object("details", "Детали"), actionType)),
		"notes": in.Text("notes", "Заметки", httpx.MaxText), "recurrence": nil,
	}
	if rule != nil {
		data.columns["recurrence"] = encode(rule)
	}
	data.reminders = readReminders(in)
	if err := data.readOwner(ctx, conn, in); err != nil {
		return nil, err
	}
	values, err := fields.Action.Read(ctx, conn, in)
	if err != nil {
		return nil, err
	}
	if err := in.Err(); err != nil {
		return nil, err
	}
	data.fieldValues, err = fields.Action.OfType(ctx, conn, values, actionType)
	return data, err
}

// readOwner reads what the action belongs to: an application brings its own company.
func (data *input) readOwner(ctx context.Context, conn db.Querier, in *httpx.Input) error {
	applicationID, err := account.Reference(ctx, conn, in, "application_id", "Отклик", account.LiveApplication)
	if err != nil {
		return err
	}
	var companyID *int64
	if applicationID != nil {
		ids, err := db.IDs(ctx, conn, `SELECT company_id FROM applications WHERE id = ?`, *applicationID)
		if err != nil {
			return err
		}
		companyID = &ids[0]
	} else if companyID, err = account.Reference(ctx, conn, in, "company_id", "Компания", account.LiveCompany); err != nil {
		return err
	}
	data.columns["application_id"], data.columns["company_id"] = applicationID, companyID
	if data.contactIDs = in.IDs("contact_ids", "Контакты"); len(data.contactIDs) == 0 {
		return nil
	}
	belong := false
	if companyID != nil {
		if belong, err = company.Employs(ctx, conn, *companyID, data.contactIDs); err != nil {
			return err
		}
	}
	if !belong {
		in.Fail("contact_ids", "Контакт не относится к компании задачи.")
	}
	return nil
}

// readDetails reads the keys of the type; every one is there, null when empty, and the others are left out.
func readDetails(in *httpx.Input, actionType string) map[string]any {
	address := func(key, label string) any {
		if found := in.URL(key, label); found != nil {
			return link.Clean(*found)
		}
		return nil
	}
	switch actionType {
	case "interview":
		return map[string]any{
			"format":   httpx.Enum(in, "format", "Формат", []string{"online", "office", "phone"}),
			"location": in.Text("location", "Ссылка или адрес", httpx.MaxURL),
			"stage":    httpx.Enum(in, "stage", "Этап", []string{"screening", "technical", "manager", "final", "other"}),
			"outcome":  in.Text("outcome", "Итог", httpx.MaxText),
			"rating":   in.Int("rating", "Оценка", 1, 5),
		}
	case "test_task":
		return map[string]any{
			"issued_on": in.Date("issued_on", "Дата выдачи"),
			"task_url":  address("task_url", "Ссылка на задание"),
			"task_text": in.Text("task_text", "Текст задания", httpx.MaxText),
			"submit_to": in.Text("submit_to", "Куда отправить", httpx.MaxURL),
		}
	case "reach_out":
		return map[string]any{
			"purpose": in.Text("purpose", "Цель", 1000),
			"channel": httpx.Enum(in, "channel", "Канал", []string{"email", "telegram", "linkedin", "phone", "other"}),
		}
	case "follow_up":
		return map[string]any{"url": address("url", "Ссылка")}
	default:
		return map[string]any{}
	}
}

func readReminders(in *httpx.Input) []Reminder {
	var reminders []Reminder
	for _, row := range in.Objects("reminders", "Напоминания", settings.MaxReminders) {
		one := Reminder{
			OffsetMinutes: row.Int("offset_minutes", "За сколько напомнить", 0, settings.MaxOffset),
			At:            row.Moment("at", "Время напоминания"),
		}
		one.ID, _ = httpx.Whole(row.Value("id"))
		switch {
		case row.Value("offset_minutes") == nil && row.Value("at") == nil:
			row.Fail("offset_minutes", "Укажите, за сколько напомнить, или точное время.")
		case row.Value("offset_minutes") != nil && row.Value("at") != nil:
			row.Fail("offset_minutes", "Укажите что-то одно: за сколько напомнить или точное время.")
		}
		reminders = append(reminders, one)
	}
	return reminders
}

// readRule reads the repeat of an action. The number of the instance stays with the series; a monthly one remembers its
// day over the shorter months until the date changes.
func readRule(in *httpx.Input, date *string, current *Action) *Rule {
	if in.Value("recurrence") == nil {
		return nil
	}
	row := in.Object("recurrence", "Повтор")
	rule := &Rule{Weekdays: []int{}, Occurrence: 1}
	row.Required("frequency", "Повтор")
	if found := httpx.Enum(row, "frequency", "Повтор", []string{"daily", "weekly", "monthly"}); found != nil {
		rule.Frequency = *found
	}
	row.Required("interval", "Интервал повтора")
	if found := row.Int("interval", "Интервал повтора", 1, 99); found != nil {
		rule.Interval = int(*found)
	}
	row.Required("ends", "Окончание")
	if found := httpx.Enum(row, "ends", "Окончание", []string{"never", "until", "count"}); found != nil {
		rule.Ends = *found
	}
	if rule.Frequency == "weekly" {
		for _, weekday := range row.IDs("weekdays", "Дни недели") {
			if weekday > 7 {
				row.Fail("weekdays", "Недопустимое значение поля «Дни недели».")
			}
			rule.Weekdays = append(rule.Weekdays, int(weekday))
		}
		if len(rule.Weekdays) == 0 && !row.Failed("weekdays") {
			row.Fail("weekdays", "Выберите дни недели.")
		}
		slices.Sort(rule.Weekdays)
	}
	if rule.Ends == "until" && row.Required("until", "Дата окончания") {
		rule.Until = row.Date("until", "Дата окончания")
	}
	if rule.Ends == "count" && row.Required("count", "Число повторений") {
		rule.Count = row.Int("count", "Число повторений", 1, 999)
	}
	var stored *Rule
	if current != nil && current.Recurrence != nil {
		stored = current.Recurrence
		rule.Occurrence = stored.Occurrence
	}
	if rule.Frequency == "monthly" && date != nil {
		if stored != nil && stored.Frequency == "monthly" && current.Date != nil && *current.Date == *date {
			rule.MonthDay = current.monthDay
		} else if day, err := time.Parse(time.DateOnly, *date); err == nil {
			rule.MonthDay = day.Day()
		}
	}
	return rule
}

// filter reads the filters of the list.
func filter(in *httpx.Input) (condition string, args []any) {
	condition = `1`
	for _, list := range []struct {
		field, label, column string
		allowed              []string
	}{
		{"progress", "Состояние", "progress", progresses}, {"type", "Тип", "type", dictionary.ActionTypes},
	} {
		if values := httpx.Enums(in, list.field, list.label, list.allowed); len(values) > 0 {
			condition += ` AND actions.` + list.column + ` IN (` + db.Placeholders(len(values)) + `)`
			args = append(args, db.Args(values)...)
		}
	}
	if ids := in.IDs("company", "Компания"); len(ids) > 0 {
		condition, args = condition+` AND actions.company_id IN (SELECT value FROM json_each(?))`, append(args, db.List(ids))
	}
	if id := in.Int("application", "Отклик", 0, math.MaxInt64); id != nil {
		condition, args = condition+` AND actions.application_id = ?`, append(args, *id)
	}
	if id := in.Int("company_id", "Компания", 0, math.MaxInt64); id != nil {
		condition, args = condition+` AND actions.company_id = ?`, append(args, *id)
	}
	return condition, args
}
