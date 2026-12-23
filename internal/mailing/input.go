package mailing

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

const (
	maxFiles   = 10
	maxCaption = 1024
	maxPost    = 4096
	maxChats   = 500
)

var (
	peerID   = regexp.MustCompile(`^-?[1-9]\d{0,18}$`)
	username = regexp.MustCompile(`^[a-zA-Z0-9_]{1,32}$`)
)

// parsePeerID reads the id of a chat, numbered as in the Bot API.
func parsePeerID(text string) (int64, bool) {
	if !peerID.MatchString(text) {
		return 0, false
	}
	id, err := strconv.ParseInt(text, 10, 64)
	return id, err == nil
}

// chatInput is a chat as it was sent.
type chatInput struct {
	Chat
	in     *httpx.Input
	peerID int64
	// keepsPause tells that the state of the pause was not sent: it may have changed while the form was open.
	keepsPause bool
}

// sentMailing is a mailing as it was sent.
type sentMailing struct {
	Mailing
	in      *httpx.Input
	chats   []chatInput
	fileIDs []int64
}

// readMailing reads a sent mailing and refuses one that cannot be posted.
func readMailing(in *httpx.Input) (*sentMailing, error) {
	m := &sentMailing{in: in}
	m.Name, m.Format, m.SendMode = in.Line("name", "Название"), Plain, OnlyText
	in.Required("format", "Формат")
	if format := httpx.Enum(in, "format", "Формат", formats); format != nil {
		m.Format = *format
	}
	in.Required("send_mode", "Что отправлять")
	if mode := httpx.Enum(in, "send_mode", "Что отправлять", sendModes); mode != nil {
		m.SendMode = *mode
	}
	if text := in.Text("text", "Текст", httpx.MaxText); text != nil {
		m.Text = *text
	}
	if in.Required("schedule", "Расписание") {
		if schedule := readSchedule(in.Object("schedule", "Расписание")); schedule != nil {
			m.Schedule = *schedule
		}
	}
	for _, one := range in.Objects("chats", "Чаты", maxChats) {
		m.chats = append(m.chats, readChat(one))
	}
	m.fileIDs = in.IDs("file_ids", "Файлы")
	if len(m.fileIDs) > maxFiles {
		in.Failf("file_ids", "Можно прикрепить не больше %d файлов.", maxFiles)
	}
	if err := in.Err(); err != nil {
		return nil, err
	}
	return m, m.checkContent(len(m.fileIDs))
}

func readChat(in *httpx.Input) chatInput {
	chat := chatInput{in: in, keepsPause: in.Value("paused") == nil}
	if id := in.Int("id", "Чат", 1, math.MaxInt64); id != nil {
		chat.ID = *id
	}
	if in.Required("peer_id", "Чат") {
		text, _ := in.Value("peer_id").(string)
		var isValid bool
		if chat.peerID, isValid = parsePeerID(text); !isValid {
			in.Fail("peer_id", "Некорректный идентификатор чата")
		}
	}
	chat.Title = in.Line("title", "Название чата")
	in.Required("type", "Тип чата")
	if kind := httpx.Enum(in, "type", "Тип чата", chatTypes); kind != nil {
		chat.Type = *kind
	}
	if chat.Username = in.Text("username", "Имя чата", httpx.MaxLine); chat.Username != nil && !username.MatchString(*chat.Username) {
		in.Fail("username", "Недопустимое значение поля «Имя чата».")
	}
	if chat.Type == Forum && in.Required("topic_id", "Тема") {
		chat.TopicID = in.Int("topic_id", "Тема", 1, math.MaxInt32)
		chat.TopicTitle = in.Text("topic_title", "Название темы", httpx.MaxLine)
	}
	if in.Value("own_schedule") != nil {
		chat.OwnSchedule = readSchedule(in.Object("own_schedule", "Своё расписание"))
	}
	chat.DeletePrevious = in.Bool("delete_previous", "Удалять предыдущий пост")
	chat.Paused = in.Bool("paused", "Пауза")
	return chat
}

// readSchedule reads a schedule and drops the fields of the other types; nil when it has an error.
func readSchedule(in *httpx.Input) *Schedule {
	in.Required("type", "Тип расписания")
	kind := httpx.Enum(in, "type", "Тип расписания", scheduleTypes)
	in.Required("time", "Время")
	clock := in.Clock("time", "Время")
	if kind == nil || clock == nil {
		return nil
	}
	schedule := &Schedule{Type: *kind, Time: *clock, Weekdays: []int64{}}
	switch schedule.Type {
	case Interval:
		in.Required("every_days", "Каждые N дней")
		in.Required("start_date", "Дата начала")
		schedule.EveryDays = in.Int("every_days", "Каждые N дней", 1, 365)
		schedule.StartDate = in.Date("start_date", "Дата начала")
		if schedule.EveryDays == nil || schedule.StartDate == nil {
			return nil
		}
	case Weekdays:
		for _, item := range in.List("weekdays", "Дни недели", 7) {
			day, isWhole := httpx.Whole(item)
			if !isWhole || day < 1 || day > 7 {
				in.Fail("weekdays", "Недопустимое значение поля «Дни недели».")
				return nil
			}
			if !slices.Contains(schedule.Weekdays, day) {
				schedule.Weekdays = append(schedule.Weekdays, day)
			}
		}
		slices.Sort(schedule.Weekdays)
		if len(schedule.Weekdays) == 0 {
			if !in.Failed("weekdays") {
				in.Fail("weekdays", "Поле «Дни недели» обязательно.")
			}
			return nil
		}
	case Once:
		in.Required("date", "Дата")
		if schedule.Date = in.Date("date", "Дата"); schedule.Date == nil {
			return nil
		}
	}
	return schedule
}

// checkContent refuses a text or files that cannot be posted in the send mode.
func (m *Mailing) checkContent(filesCount int) error {
	preview, err := Parse(m.Format, m.Text)
	if err != nil {
		return err
	}
	switch {
	case m.SendMode.hasText() && strings.TrimSpace(preview.Text) == "":
		return httpx.Refuse("text", "Добавьте текст")
	case m.SendMode.hasFiles() && filesCount == 0:
		return httpx.Refuse("file_ids", "Добавьте файлы")
	case m.SendMode == Caption && preview.VisibleLength > maxCaption:
		return httpx.Refuse("text", "Подпись к файлам не длиннее 1024 символов, выберите «Текст и файлы отдельно»")
	case preview.VisibleLength > maxPost:
		return httpx.Refuse("text", "Текст не длиннее 4096 символов")
	}
	return nil
}
