package httpx

import (
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
)

// Query reads the parameters of the address like a JSON body: "stage[]=1" is a list, "cf[5][]=2" a list in an object.
func Query(r *http.Request) *Input {
	values := map[string]any{}
	for key, sent := range r.URL.Query() {
		name, rest, _ := strings.Cut(key, "[")
		target := values
		if inner, tail, nested := strings.Cut(rest, "]"); nested && inner != "" {
			object, ok := values[name].(map[string]any)
			if !ok {
				object = map[string]any{}
				values[name] = object
			}
			target, name, rest = object, inner, strings.TrimPrefix(tail, "[")
		}
		if !strings.HasSuffix(rest, "]") {
			target[name] = sent[len(sent)-1]
			continue
		}
		list := make([]any, len(sent))
		for i, value := range sent {
			list[i] = value
		}
		target[name] = list
	}
	return NewInput(values)
}

// Enums reads an array of allowed values.
func Enums[T ~string](in *Input, field, label string, allowed []T) []T {
	var found []T
	for i, item := range in.List(field, label, math.MaxInt32) {
		text, ok := item.(string)
		if !ok || !slices.Contains(allowed, T(text)) {
			in.Failf(fmt.Sprintf("%s.%d", field, i), "Недопустимое значение поля «%s».", label)
			continue
		}
		found = append(found, T(text))
	}
	return found
}

// Sort reads "sort", one of the allowed keys, and "dir"; it returns the key (the first allowed one by default) and the
// SQL direction.
func Sort(in *Input, allowed ...string) (key, direction string) {
	key, direction = allowed[0], "ASC"
	if found := Enum(in, "sort", "Сортировка", allowed); found != nil {
		key = *found
	}
	if found := Enum(in, "dir", "Направление", []string{"asc", "desc"}); found != nil && *found == "desc" {
		direction = "DESC"
	}
	return key, direction
}
