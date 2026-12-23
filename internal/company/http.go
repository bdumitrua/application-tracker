package company

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/fields"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/link"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

// Routes mounts the API of companies.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("GET /companies", s.list)
	handle("GET /companies/options", s.options)
	handle("POST /companies", s.save)
	handle("GET /companies/{id}", s.show)
	handle("PUT /companies/{id}", s.save)
	handle("DELETE /companies/{id}", s.delete)
}

// sorts maps the keys of "sort" to columns; names are compared without case.
var sorts = map[string]string{
	"name": "name_key", "country": "fold(country)", "city": "fold(city)",
	"applications_count": "applications_count", "created_at": "created_at", "updated_at": "updated_at",
}

func (s *Service) list(w http.ResponseWriter, r *http.Request) error {
	ctx, userID, in := r.Context(), account.Current(r.Context()).ID, httpx.Query(r)
	text := in.Text("q", "Поиск", httpx.MaxLine)
	sort, direction := httpx.Sort(in, "name", "country", "city", "applications_count", "created_at", "updated_at")
	conditions, args, err := fields.Company.Filter(ctx, s.conn, in, "companies")
	if err != nil {
		return err
	}
	if countries := in.List("country", "Страна", math.MaxInt32); len(countries) > 0 {
		conditions = append(conditions, `country IN (`+db.Placeholders(len(countries))+`)`)
		args = append(args, countries...)
	}
	if err := in.Err(); err != nil {
		return err
	}
	var highlights map[int64]search.Highlight
	if text != nil {
		if highlights, err = search.Companies.Find(ctx, s.conn, userID, *text); err != nil {
			return err
		}
		conditions = append(conditions, `id IN (SELECT value FROM json_each(?))`)
		args = append(args, db.Keys(highlights))
	}
	conditions = append(conditions, `user_id = ? AND deleted_at IS NULL`)
	query := `SELECT ` + summaryColumns + ` FROM companies WHERE ` + strings.Join(conditions, " AND ") + `
		ORDER BY ` + sorts[sort] + ` ` + direction + `, id`
	found, ids := []*ListItem{}, []int64{}
	err = db.Each(ctx, s.conn, query, append(args, userID), func(rows *sql.Rows) error {
		one := &ListItem{}
		err := rows.Scan(one.columns()...)
		one.Highlight = highlights[one.ID]
		found, ids = append(found, one), append(ids, one.ID)
		return err
	})
	if err != nil {
		return fmt.Errorf("list companies: %w", err)
	}
	values, err := fields.Company.Load(ctx, s.conn, ids)
	if err != nil {
		return err
	}
	for _, one := range found {
		one.FieldValues = values.Of(one.ID)
	}
	return httpx.OK(w, found)
}

func (s *Service) options(w http.ResponseWriter, r *http.Request) error {
	type option struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	companies, countries := []option{}, []string{}
	ctx, args := r.Context(), []any{account.Current(r.Context()).ID}
	err := db.Each(ctx, s.conn, `SELECT id, name FROM companies WHERE user_id = ? AND deleted_at IS NULL ORDER BY name_key, id`,
		args, func(rows *sql.Rows) error {
			var one option
			err := rows.Scan(&one.ID, &one.Name)
			companies = append(companies, one)
			return err
		})
	if err != nil {
		return fmt.Errorf("list company names: %w", err)
	}
	err = db.Each(ctx, s.conn, `SELECT DISTINCT country FROM companies
		WHERE user_id = ? AND deleted_at IS NULL AND country IS NOT NULL ORDER BY fold(country)`, args, func(rows *sql.Rows) error {
		var country string
		err := rows.Scan(&country)
		countries = append(countries, country)
		return err
	})
	if err != nil {
		return fmt.Errorf("list countries: %w", err)
	}
	return httpx.OK(w, map[string]any{"companies": companies, "countries": countries})
}

func (s *Service) show(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	found, err := s.find(r.Context(), s.conn, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, found)
}

func (s *Service) save(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.OptionalID(r)
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var saved *Company
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		current := &Company{}
		if id != 0 {
			if current, err = s.find(ctx, tx, id); err != nil {
				return err
			}
		}
		data, err := read(ctx, tx, in, current.Contacts)
		if err != nil {
			return err
		}
		savedID, err := s.Save(ctx, tx, id, data)
		if err != nil {
			return err
		}
		saved, err = s.find(ctx, tx, savedID)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, httpx.SavedStatus(id), saved)
}

func read(ctx context.Context, conn db.Querier, in *httpx.Input, current []Contact) (Data, error) {
	in.Required("name", "Название")
	data := Data{
		Name: in.Text("name", "Название", httpx.MaxLine), Website: in.URL("website", "Сайт"),
		Country: in.Text("country", "Страна", httpx.MaxLine), City: in.Text("city", "Город", httpx.MaxLine),
		About: in.Text("about", "О компании", httpx.MaxText), Notes: in.Text("notes", "Заметки", httpx.MaxText),
	}
	if data.Website != nil {
		*data.Website = link.Clean(*data.Website)
	}
	left := map[int64]bool{}
	for _, one := range current {
		left[one.ID] = true
	}
	for _, row := range in.Objects("contacts", "Контакты", math.MaxInt32) {
		contact := Contact{Name: row.Line("name", "Имя контакта"), Value: row.Text("value", "Контакт", httpx.MaxLine)}
		if row.Value("id") != nil {
			contact.ID, _ = httpx.Whole(row.Value("id"))
			if !left[contact.ID] {
				row.Fail("id", "Выбранное значение поля «Контакт» не существует.")
			}
			delete(left, contact.ID)
		}
		data.Contacts = append(data.Contacts, contact)
	}
	var err error
	if data.FieldValues, err = fields.Company.Read(ctx, conn, in); err != nil {
		return Data{}, err
	}
	return data, in.Err()
}

func (s *Service) delete(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if _, err := s.find(ctx, tx, id); err != nil {
			return err
		}
		return s.remove(ctx, tx, id)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}
