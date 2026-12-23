package httpx

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Limits of the texts a user types, in characters.
const (
	MaxLine = 255
	MaxURL  = 2048
	MaxText = 16000
)

// MaxItems is the length of a list that has no smaller limit of its own.
const MaxItems = 1000

// Input reads the fields of a JSON object and collects what is wrong with them. Strings are trimmed, and an empty
// one is the same as null. A wrong field reads as missing, so a caller checks Err before it uses the values.
type Input struct {
	values map[string]any
	prefix string
	errs   *Invalid
}

// NewInput wraps a decoded JSON object.
func NewInput(values map[string]any) *Input {
	return &Input{values: values, errs: &Invalid{}}
}

// Err returns every collected error as one 422, or nil.
func (in *Input) Err() error {
	if len(in.errs.Fields) == 0 {
		return nil
	}
	return in.errs
}

// Fail records an error of a field.
func (in *Input) Fail(field, message string) { in.errs.add(in.prefix+field, message) }

// Failf records a formatted error of a field.
func (in *Input) Failf(field, format string, args ...any) {
	in.Fail(field, fmt.Sprintf(format, args...))
}

// Failed tells whether a field already has an error.
func (in *Input) Failed(field string) bool { return len(in.errs.Fields[in.prefix+field]) > 0 }

// Has tells whether the field was sent at all, null included.
func (in *Input) Has(field string) bool {
	_, ok := in.values[field]
	return ok
}

// Raw returns the field exactly as it was sent.
func (in *Input) Raw(field string) any { return in.values[field] }

// Value returns the field as it was sent, with strings trimmed and empty ones turned into nil.
func (in *Input) Value(field string) any {
	value := in.values[field]
	if text, ok := value.(string); ok {
		if text = strings.TrimSpace(text); text == "" {
			return nil
		}
		return text
	}
	return value
}

// Required records an error when the field is missing or empty.
func (in *Input) Required(field, label string) bool {
	if in.Value(field) != nil {
		return true
	}
	if !in.Failed(field) {
		in.Failf(field, "Поле «%s» обязательно.", label)
	}
	return false
}

// Text reads a string of at most limit characters. A letter sent as a letter and a mark (й, ё) becomes one character, or
// the search and the comparison of names would take it for another text.
func (in *Input) Text(field, label string, limit int) *string {
	switch value := in.Value(field).(type) {
	case nil:
		return nil
	case string:
		value = norm.NFC.String(value)
		if utf8.RuneCountInString(value) > limit {
			in.Failf(field, "Поле «%s» должно быть не длиннее %d символов.", label, limit)
			return nil
		}
		return &value
	default:
		in.Failf(field, "Поле «%s» должно быть строкой.", label)
		return nil
	}
}

// Line reads a required one-line text; it is empty only when the field has an error.
func (in *Input) Line(field, label string) string {
	if in.Required(field, label) {
		if text := in.Text(field, label, MaxLine); text != nil {
			return *text
		}
	}
	return ""
}

// URL reads an absolute http or https link and leaves it as it was written.
func (in *Input) URL(field, label string) *string {
	text := in.Text(field, label, MaxURL)
	if text == nil {
		return nil
	}
	if !IsURL(*text) {
		in.Failf(field, "Поле «%s» должно быть корректной ссылкой.", label)
		return nil
	}
	*text, _ = in.Value(field).(string)
	return text
}

// IsURL tells whether text is an absolute http or https link.
func IsURL(text string) bool {
	link, err := url.Parse(text)
	return err == nil && (link.Scheme == "http" || link.Scheme == "https") && link.Hostname() != ""
}

// Int reads a whole number between low and high.
func (in *Input) Int(field, label string, low, high int64) *int64 {
	value := in.Value(field)
	if value == nil {
		return nil
	}
	number, ok := Whole(value)
	if !ok {
		in.Failf(field, "Поле «%s» должно быть целым числом.", label)
		return nil
	}
	if number < low || number > high {
		in.Failf(field, "Поле «%s» должно быть от %d до %d.", label, low, high)
		return nil
	}
	return &number
}

// Whole reads a whole number from a JSON number or from a string of digits.
func Whole(value any) (int64, bool) {
	var text string
	switch value := value.(type) {
	case json.Number:
		text = value.String()
	case string:
		text = value
	default:
		return 0, false
	}
	number, err := strconv.ParseInt(text, 10, 64)
	return number, err == nil
}

// Bool reads true or false; missing and null are false.
func (in *Input) Bool(field, label string) bool {
	switch value := in.Value(field).(type) {
	case nil:
		return false
	case bool:
		return value
	default:
		in.Failf(field, "Поле «%s» должно быть true или false.", label)
		return false
	}
}

// Enum reads one of the allowed values.
func Enum[T ~string](in *Input, field, label string, allowed []T) *T {
	value := in.Value(field)
	if value == nil {
		return nil
	}
	if text, ok := value.(string); ok && slices.Contains(allowed, T(text)) {
		found := T(text)
		return &found
	}
	in.Failf(field, "Недопустимое значение поля «%s».", label)
	return nil
}

// Date reads a calendar date YYYY-MM-DD of our time: a series or a calendar walks from it day by day.
func (in *Input) Date(field, label string) *string {
	return in.ofOurTime(field, label, in.AnyDate(field, label))
}

// AnyDate reads a calendar date YYYY-MM-DD that is only kept or compared. A company may be founded in 1898, and the year
// 0002 is what a filter gets while 2026 is being typed.
func (in *Input) AnyDate(field, label string) *string {
	return in.layout(field, label, time.DateOnly, "ГГГГ-ММ-ДД")
}

// Clock reads a time of day HH:MM.
func (in *Input) Clock(field, label string) *string {
	return in.layout(field, label, "15:04", "ЧЧ:ММ")
}

// Moment reads a wall-clock date and time YYYY-MM-DD HH:MM.
func (in *Input) Moment(field, label string) *string {
	return in.ofOurTime(field, label, in.layout(field, label, "2006-01-02 15:04", "ГГГГ-ММ-ДД ЧЧ:ММ"))
}

func (in *Input) ofOurTime(field, label string, moment *string) *string {
	if moment == nil {
		return nil
	}
	if year := (*moment)[:4]; year < "1970" || year > "2200" {
		in.Failf(field, "Поле «%s» должно быть датой с 1970 по 2200 год.", label)
		return nil
	}
	return moment
}

func (in *Input) layout(field, label, layout, shown string) *string {
	value := in.Value(field)
	if value == nil {
		return nil
	}
	text, ok := value.(string)
	if ok {
		// Formatting back refuses what the parser forgives, such as "9:05"
		moment, err := time.Parse(layout, text)
		ok = err == nil && moment.Format(layout) == text
	}
	if !ok {
		in.Failf(field, "Поле «%s» должно быть датой в формате %s.", label, shown)
		return nil
	}
	return &text
}

// List reads an array of at most limit items.
func (in *Input) List(field, label string, limit int) []any {
	value := in.Value(field)
	if value == nil {
		return nil
	}
	items, ok := value.([]any)
	if !ok {
		in.Failf(field, "Поле «%s» должно быть массивом.", label)
		return nil
	}
	if len(items) > limit {
		in.Failf(field, "В поле «%s» должно быть не больше %d элементов.", label, limit)
		return nil
	}
	return items
}

// IDs reads an array of record ids without repeats, in the order sent.
func (in *Input) IDs(field, label string) []int64 {
	ids, known := []int64{}, map[int64]bool{}
	for i, item := range in.List(field, label, MaxItems) {
		id, ok := Whole(item)
		if !ok || id <= 0 {
			in.Failf(fmt.Sprintf("%s.%d", field, i), "Поле «%s» должно быть целым числом.", label)
			continue
		}
		if !known[id] {
			ids, known[id] = append(ids, id), true
		}
	}
	return ids
}

// Object reads a nested object; its errors are recorded as "field.key". A missing one reads as empty.
func (in *Input) Object(field, label string) *Input {
	value := in.Value(field)
	values, ok := value.(map[string]any)
	if value != nil && !ok {
		in.Failf(field, "Поле «%s» должно быть массивом.", label)
	}
	return in.nested(field, values)
}

// Objects reads an array of objects; their errors are recorded as "field.0.key".
func (in *Input) Objects(field, label string, limit int) []*Input {
	items := in.List(field, label, limit)
	objects := make([]*Input, 0, len(items))
	for i, item := range items {
		key := fmt.Sprintf("%s.%d", field, i)
		values, ok := item.(map[string]any)
		if !ok {
			in.Failf(key, "Поле «%s» должно быть массивом.", label)
			continue
		}
		objects = append(objects, in.nested(key, values))
	}
	return objects
}

// Keys returns the names of the sent fields, sorted.
func (in *Input) Keys() []string {
	keys := make([]string, 0, len(in.values))
	for key := range in.values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (in *Input) nested(field string, values map[string]any) *Input {
	return &Input{values: values, prefix: in.prefix + field + ".", errs: in.errs}
}
