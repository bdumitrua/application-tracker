package account

import (
	"context"
	"math"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

// The records a payload may point to.
const (
	LiveCompany     = `SELECT 1 FROM companies WHERE id = ? AND user_id = ? AND deleted_at IS NULL`
	LiveApplication = `SELECT 1 FROM applications WHERE id = ? AND user_id = ? AND deleted_at IS NULL`
	Stage           = `SELECT 1 FROM statuses WHERE id = ? AND user_id = ?`
	Source          = `SELECT 1 FROM sources WHERE id = ? AND user_id = ?`
	Resume          = `SELECT 1 FROM resumes WHERE id = ? AND user_id = ?`
)

// Reference reads the id of a record of the signed-in account; lookup is one of the queries above. A missing record and
// one of another account are the same error of the field.
func Reference(ctx context.Context, conn db.Querier, in *httpx.Input, field, label, lookup string) (*int64, error) {
	id := in.Int(field, label, math.MinInt64, math.MaxInt64)
	if id == nil {
		return nil, nil
	}
	found, err := db.Exists(ctx, conn, lookup, *id, Current(ctx).ID)
	if err != nil {
		return nil, err
	}
	if !found {
		in.Failf(field, "Выбранное значение поля «%s» не существует.", label)
		return nil, nil
	}
	return id, nil
}
