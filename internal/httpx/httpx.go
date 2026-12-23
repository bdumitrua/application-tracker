// Package httpx holds what every API handler shares: the shape of answers and errors, and reading of input.
package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

// What one request may hold however short its parts are: a value takes hundreds of bytes in memory and two in the body.
// The size of the body itself is limited by its route.
const (
	maxValues = 10_000
	maxDepth  = 10
	// maxErrors bounds the messages of one answer.
	maxErrors = 100
)

// Error is a refusal the user sees: a status and a message in Russian, bound to a field when Field is set.
type Error struct {
	Status  int
	Message string
	Field   string
}

func (e *Error) Error() string { return e.Message }

// The refusals that say nothing about the content of a request.
var (
	// ErrNotFound answers for a missing record and for one of another account alike.
	ErrNotFound    = &Error{Status: http.StatusNotFound, Message: "Запись не найдена"}
	ErrTooFrequent = &Error{Status: http.StatusTooManyRequests, Message: "Слишком много запросов, попробуйте через минуту"}
	ErrBusy        = &Error{Status: http.StatusServiceUnavailable, Message: "Сервер занят, попробуйте ещё раз"}

	errTooLarge   = &Error{Status: http.StatusRequestEntityTooLarge, Message: "Слишком большой запрос"}
	errUnfinished = &Error{Status: http.StatusRequestTimeout, Message: "Запрос не дошёл целиком, попробуйте ещё раз"}
	errNotJSON    = &Error{Status: http.StatusBadRequest, Message: "Запрос должен быть в формате JSON"}
)

// Refuse returns a 422 for a business rule, shown at field.
func Refuse(field, message string) error {
	return &Error{Status: http.StatusUnprocessableEntity, Message: message, Field: field}
}

// Invalid is a 422 with the messages of every wrong field.
type Invalid struct {
	first  string
	count  int
	Fields map[string][]string
}

func (e *Invalid) Error() string { return e.first }

func (e *Invalid) add(field, message string) {
	if e.count++; e.count > maxErrors {
		return
	}
	if e.Fields == nil {
		e.Fields = map[string][]string{}
		e.first = message
	}
	e.Fields[field] = append(e.Fields[field], message)
}

// Handler is an API handler; the error it returns becomes the answer.
type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h(w, r)
	if err == nil {
		return
	}
	var refusal *Error
	var invalid *Invalid
	switch {
	case errors.As(err, &invalid):
		write(w, http.StatusUnprocessableEntity, map[string]any{"message": invalid.first, "errors": invalid.Fields})
	case errors.As(err, &refusal):
		body := map[string]any{"message": refusal.Message}
		if refusal.Field != "" {
			body["errors"] = map[string][]string{refusal.Field: {refusal.Message}}
		}
		write(w, refusal.Status, body)
	case r.Context().Err() != nil:
		// The browser went away: nobody reads the answer, and a cancelled query is not a failure
	default:
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		write(w, http.StatusInternalServerError, map[string]any{"message": "Что-то пошло не так, попробуйте ещё раз"})
	}
}

// OK answers 200 with body under "data".
func OK(w http.ResponseWriter, body any) error { return Data(w, http.StatusOK, body) }

// Created answers 201 with body under "data".
func Created(w http.ResponseWriter, body any) error { return Data(w, http.StatusCreated, body) }

// Data answers status with body under "data".
func Data(w http.ResponseWriter, status int, body any) error {
	write(w, status, map[string]any{"data": body})
	return nil
}

// Meta tells which part of a list a page holds.
type Meta struct {
	CurrentPage int64 `json:"current_page"`
	LastPage    int64 `json:"last_page"`
	PerPage     int64 `json:"per_page"`
	Total       int64 `json:"total"`
}

// Page answers 200 with one page of a list.
func Page(w http.ResponseWriter, items any, meta Meta) error {
	write(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
	return nil
}

// NoContent answers 204.
func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func write(w http.ResponseWriter, status int, body any) {
	encoded, err := json.Marshal(body)
	if err != nil {
		slog.Error("encode an answer", "error", err)
		http.Error(w, `{"message":"Что-то пошло не так, попробуйте ещё раз"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(encoded)
}

// ID reads a numeric path parameter; anything else is a missing record.
func ID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrNotFound
	}
	return id, nil
}

// Body reads a JSON object from the request.
func Body(_ http.ResponseWriter, r *http.Request) (*Input, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, Unread(err)
	}
	if !isSane(body) {
		return nil, errTooLarge
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var values map[string]any
	if err := decoder.Decode(&values); err != nil && !errors.Is(err, io.EOF) {
		return nil, errNotJSON
	}
	return NewInput(values), nil
}

// Unread explains why a body could not be read: it is over the limit of its route, or did not arrive in time or at all.
func Unread(err error) error {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return errTooLarge
	case errors.Is(err, os.ErrDeadlineExceeded), errors.Is(err, io.ErrUnexpectedEOF):
		return errUnfinished
	default:
		return fmt.Errorf("read a body: %w", err)
	}
}

// isSane counts the values of a JSON text and how deep they are before anything is made of them.
func isSane(body []byte) bool {
	values, depth, isText := 0, 0, false
	for i := 0; i < len(body); i++ {
		switch char := body[i]; {
		case isText && char == '\\':
			i++
		case char == '"':
			isText = !isText
		case isText:
		case char == '{', char == '[':
			values++
			depth++
		case char == '}', char == ']':
			depth--
		case char == ',':
			values++
		}
		if values > maxValues || depth > maxDepth {
			return false
		}
	}
	return true
}

// OptionalID reads the id in the address of an update, or 0 for a new record.
func OptionalID(r *http.Request) (int64, error) {
	if r.PathValue("id") == "" {
		return 0, nil
	}
	return ID(r, "id")
}

// SavedStatus is 201 for a new record and 200 for an update of record id.
func SavedStatus(id int64) int {
	if id == 0 {
		return http.StatusCreated
	}
	return http.StatusOK
}

// Plural picks the Russian form of a noun after a number: 1 отклик, 2 отклика, 5 откликов.
func Plural(count int, one, few, many string) string {
	switch last := count % 10; {
	case count%100 >= 11 && count%100 <= 14:
		return many
	case last == 1:
		return one
	case last >= 2 && last <= 4:
		return few
	default:
		return many
	}
}

// Found turns the result of a lookup into an error: its own one, or ErrNotFound when there is no such record.
func Found(found bool, err error) error {
	if err == nil && !found {
		return ErrNotFound
	}
	return err
}
