package application

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/comment"
	"github.com/bdumitrua/application-tracker-go/internal/company"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/fields"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/link"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

var (
	workFormats = []string{"remote", "office", "hybrid", "unknown"}
	currencies  = []string{"RUB", "USD", "EUR"}
)

const maxSalary = 1_000_000_000

// input is what the user fills in. The columns are written as they are.
type input struct {
	companyID, stageID    int64
	columns               map[string]any
	contactIDs, resumeIDs []int64
	fieldValues           fields.Values
}

func read(ctx context.Context, conn db.Querier, in *httpx.Input) (*input, error) {
	in.Required("company_id", "Компания")
	in.Required("status_id", "Статус")
	companyID, err := account.Reference(ctx, conn, in, "company_id", "Компания", account.LiveCompany)
	if err != nil {
		return nil, err
	}
	stageID, err := account.Reference(ctx, conn, in, "status_id", "Статус", account.Stage)
	if err != nil {
		return nil, err
	}
	sourceID, err := account.Reference(ctx, conn, in, "source_id", "Источник", account.Source)
	if err != nil {
		return nil, err
	}
	data := &input{columns: map[string]any{
		"job_title": in.Line("job_title", "Должность"), "source_id": sourceID,
		"vacancy_url": in.URL("vacancy_url", "Ссылка на вакансию"),
		"applied_at":  in.Date("applied_at", "Дата отклика"),
		"description": in.Text("description", "Описание", httpx.MaxText),
		"notes":       in.Text("notes", "Заметки", httpx.MaxText),
	}}
	if address, ok := data.columns["vacancy_url"].(*string); ok && address != nil {
		*address = link.Clean(*address)
	}
	readSalary(in, data.columns)
	data.contactIDs, data.resumeIDs = in.IDs("contact_ids", "Контакты"), in.IDs("resume_ids", "Резюме")
	if companyID != nil && len(data.contactIDs) > 0 {
		belong, err := company.Employs(ctx, conn, *companyID, data.contactIDs)
		if err != nil {
			return nil, err
		}
		if !belong {
			in.Fail("contact_ids", "Контакты должны принадлежать выбранной компании")
		}
	}
	for i, id := range data.resumeIDs {
		found, err := db.Exists(ctx, conn, account.Resume, id, account.Current(ctx).ID)
		if err != nil {
			return nil, err
		}
		if !found {
			in.Fail(fmt.Sprintf("resume_ids.%d", i), "Выбранное значение поля «Резюме» не существует.")
		}
	}
	if data.fieldValues, err = fields.Application.Read(ctx, conn, in); err != nil {
		return nil, err
	}
	if err := in.Err(); err != nil {
		return nil, err
	}
	data.companyID, data.stageID = *companyID, *stageID
	return data, nil
}

// readSalary reads the work format and the salary, which an import has too.
func readSalary(in *httpx.Input, columns map[string]any) {
	columns["work_format"] = httpx.Enum(in, "work_format", "Формат работы", workFormats)
	from := in.Int("salary_from", "Зарплата от", 0, maxSalary)
	to := in.Int("salary_to", "Зарплата до", 0, maxSalary)
	if from != nil && to != nil && *to < *from {
		in.Failf("salary_to", "Поле «Зарплата до» должно быть не меньше %d.", *from)
	}
	if from != nil || to != nil {
		in.Required("salary_currency", "Валюта")
	}
	columns["salary_from"], columns["salary_to"] = from, to
	columns["salary_currency"] = httpx.Enum(in, "salary_currency", "Валюта", currencies)
}

// create adds an application at the top of its stage.
func (s *Service) create(ctx context.Context, tx *sql.Tx, data *input) (*Application, error) {
	now := db.Time(s.now())
	data.columns["user_id"], data.columns["created_at"] = account.Current(ctx).ID, now
	data.columns["company_id"], data.columns["status_id"], data.columns["updated_at"] = data.companyID, data.stageID, now
	id, err := db.Insert(ctx, tx, "applications", data.columns)
	if err != nil {
		return nil, err
	}
	if err := saveRelations(ctx, tx, id, nil, data); err != nil {
		return nil, err
	}
	if err := placeAt(ctx, tx, data.stageID, id, 0); err != nil {
		return nil, err
	}
	if err := search.Applications.Sync(ctx, tx, id); err != nil {
		return nil, err
	}
	return find(ctx, tx, id)
}

func (s *Service) update(ctx context.Context, tx *sql.Tx, current *ListItem, data *input) (*Application, error) {
	id := current.ID
	data.columns["company_id"], data.columns["updated_at"] = data.companyID, db.Time(s.now())
	if err := db.Update(ctx, tx, "applications", id, data.columns); err != nil {
		return nil, err
	}
	if err := saveRelations(ctx, tx, id, current.Resumes, data); err != nil {
		return nil, err
	}
	if current.CompanyID != data.companyID {
		if err := moveActions(ctx, tx, id, data.companyID); err != nil {
			return nil, err
		}
	}
	if current.StatusID != data.stageID {
		if err := s.setStage(ctx, tx, current, data.stageID, 0); err != nil {
			return nil, err
		}
	}
	if err := search.Applications.Sync(ctx, tx, id); err != nil {
		return nil, err
	}
	return find(ctx, tx, id)
}

// moveActions gives the actions of an application its new company; the contacts of the old one leave them.
func moveActions(ctx context.Context, tx *sql.Tx, id, companyID int64) error {
	for query, args := range map[string][]any{
		`UPDATE actions SET company_id = ? WHERE application_id = ?`:                                       {companyID, id},
		`DELETE FROM action_contacts WHERE action_id IN (SELECT id FROM actions WHERE application_id = ?)`: {id},
	} {
		if err := db.Exec(ctx, tx, "move the actions of an application", query, args...); err != nil {
			return err
		}
	}
	return nil
}

func saveRelations(ctx context.Context, tx *sql.Tx, id int64, sent []SentResume, data *input) error {
	if err := db.Exec(ctx, tx, "clear the contacts of an application", `DELETE FROM application_contacts WHERE application_id = ?`, id); err != nil {
		return err
	}
	for _, contactID := range data.contactIDs {
		if err := db.Exec(ctx, tx, "link a contact", `INSERT INTO application_contacts (application_id, company_contact_id) VALUES (?, ?)`,
			id, contactID); err != nil {
			return err
		}
	}
	if err := saveResumes(ctx, tx, id, sent, data.resumeIDs); err != nil {
		return err
	}
	return fields.Application.Save(ctx, tx, id, data.fieldValues)
}

// saveResumes links the resumes. One that is already linked keeps the version it was sent with; a new one gets its
// current version and must not be archived.
func saveResumes(ctx context.Context, tx *sql.Tx, id int64, sent []SentResume, resumeIDs []int64) error {
	if err := db.Exec(ctx, tx, "unlink resumes", `DELETE FROM application_resumes WHERE application_id = ?
		AND resume_id NOT IN (SELECT value FROM json_each(?))`, id, db.List(resumeIDs)); err != nil {
		return err
	}
	for _, resumeID := range resumeIDs {
		if slices.ContainsFunc(sent, func(one SentResume) bool { return one.ID == resumeID }) {
			continue
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO application_resumes (application_id, resume_id, resume_version_id)
			SELECT ?, resumes.id, resume_versions.id FROM resumes JOIN resume_versions ON resume_id = resumes.id
			WHERE resumes.id = ? AND archived_at IS NULL ORDER BY number DESC LIMIT 1`, id, resumeID)
		if err != nil {
			return fmt.Errorf("link a resume: %w", err)
		}
		if linked, err := result.RowsAffected(); err != nil || linked == 0 {
			return httpx.Refuse("resume_ids", "Резюме в архиве")
		}
	}
	return nil
}

// setStage puts an application into a stage at a position and closes the gap it leaves behind.
func (s *Service) setStage(ctx context.Context, tx *sql.Tx, current *ListItem, stageID int64, position int) error {
	if current.StatusID != stageID {
		if err := db.Update(ctx, tx, "applications", current.ID, map[string]any{
			"status_id": stageID, "updated_at": db.Time(s.now()),
		}); err != nil {
			return err
		}
		if err := comment.StageChanged(ctx, tx, s.now(), current.ID, current.StatusID, stageID); err != nil {
			return err
		}
		if err := closeGap(ctx, tx, current.StatusID); err != nil {
			return err
		}
	}
	return placeAt(ctx, tx, stageID, current.ID, position)
}

// closeGap rewrites the positions of a stage after an application left it.
func closeGap(ctx context.Context, tx *sql.Tx, stageID int64) error {
	return placeAt(ctx, tx, stageID, 0, 0)
}

// placeAt rewrites the positions of a stage as 0..n-1 with application id (none when 0) at a position.
func placeAt(ctx context.Context, tx *sql.Tx, stageID, id int64, position int) error {
	column, err := db.IDs(ctx, tx, `SELECT id FROM applications WHERE status_id = ? AND deleted_at IS NULL AND id <> ?
		ORDER BY position, id`, stageID, id)
	if err != nil {
		return err
	}
	if id != 0 {
		column = slices.Insert(column, min(position, len(column)), id)
	}
	for index, one := range column {
		if err := db.Exec(ctx, tx, "order a stage", `UPDATE applications SET position = ? WHERE id = ? AND position <> ?`,
			index, one, index); err != nil {
			return err
		}
	}
	return nil
}
