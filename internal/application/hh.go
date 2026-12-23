package application

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/company"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/dictionary"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

const hhSource = "hh.ru"

var hhID = regexp.MustCompile(`^\d{1,20}$`)

// vacancy is what the bookmarklet reads from a page of hh.ru.
type vacancy struct {
	url           string
	columns       map[string]any
	employerID    *string
	company       string
	country, city *string
}

func readVacancy(in *httpx.Input) (*vacancy, error) {
	in.Required("vacancy_id", "Вакансия")
	id, employerID := readHHID(in, "vacancy_id", "Вакансия"), readHHID(in, "employer_id", "Работодатель")
	found := &vacancy{
		columns: map[string]any{"job_title": in.Line("job_title", "Должность")}, employerID: employerID,
		company: in.Line("company_name", "Компания"),
		country: in.Text("country", "Страна", httpx.MaxLine), city: in.Text("city", "Город", httpx.MaxLine),
	}
	readSalary(in, found.columns)
	if err := in.Err(); err != nil {
		return nil, err
	}
	found.url = "https://hh.ru/vacancy/" + *id
	return found, nil
}

// readHHID reads an id of hh.ru, sent as a number or as text.
func readHHID(in *httpx.Input, field, label string) *string {
	value := in.Value(field)
	if value == nil {
		return nil
	}
	text := fmt.Sprint(value)
	if !hhID.MatchString(text) {
		in.Failf(field, "Поле «%s» должно состоять из цифр.", label)
		return nil
	}
	return &text
}

// importVacancy adds an application in the first stage, or returns the one this vacancy already has: a second click on
// the bookmarklet opens it.
func (s *Service) importVacancy(ctx context.Context, tx *sql.Tx, found *vacancy) (*Application, bool, error) {
	userID := account.Current(ctx).ID
	tracked, err := db.IDs(ctx, tx, `SELECT id FROM applications WHERE user_id = ? AND vacancy_url = ? AND deleted_at IS NULL
		ORDER BY id LIMIT 1`, userID, found.url)
	if err != nil {
		return nil, false, err
	}
	if len(tracked) > 0 {
		existing, err := find(ctx, tx, tracked[0])
		return existing, false, err
	}
	data := &input{columns: found.columns}
	data.columns["vacancy_url"] = found.url
	if data.companyID, err = s.employer(ctx, tx, found); err != nil {
		return nil, false, err
	}
	if data.columns["source_id"], err = dictionary.SourceNamed(ctx, tx, hhSource); err != nil {
		return nil, false, err
	}
	err = tx.QueryRowContext(ctx, `SELECT id FROM statuses WHERE user_id = ? ORDER BY position, id LIMIT 1`, userID).
		Scan(&data.stageID)
	if err != nil {
		return nil, false, fmt.Errorf("find the first stage: %w", err)
	}
	created, err := s.create(ctx, tx, data)
	return created, true, err
}

// employer finds the company by its id on hh.ru, then by name, or adds it. One found by name remembers the id.
func (s *Service) employer(ctx context.Context, tx *sql.Tx, found *vacancy) (int64, error) {
	userID := account.Current(ctx).ID
	ids, err := db.IDs(ctx, tx, `SELECT id FROM companies WHERE user_id = ? AND hh_employer_id = ? AND deleted_at IS NULL
		ORDER BY id LIMIT 1`, userID, found.employerID)
	if err != nil {
		return 0, err
	}
	if len(ids) > 0 {
		return ids[0], nil
	}
	ids, err = db.IDs(ctx, tx, `SELECT id FROM companies WHERE user_id = ? AND name_key = ? AND deleted_at IS NULL`,
		userID, db.Fold(found.company))
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		id, err := s.companies.Save(ctx, tx, 0, company.Data{Name: &found.company, Country: found.country, City: found.city})
		if err != nil {
			return 0, err
		}
		ids = []int64{id}
	}
	if err := db.Exec(ctx, tx, "link a company to hh.ru", `UPDATE companies SET hh_employer_id = ? WHERE id = ? AND hh_employer_id IS NULL`,
		found.employerID, ids[0]); err != nil {
		return 0, err
	}
	return ids[0], nil
}
