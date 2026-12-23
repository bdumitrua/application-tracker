package db

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Insert adds a row and returns its id. Table and column names come from the code, never from a request.
func Insert(ctx context.Context, conn Querier, table string, values map[string]any) (int64, error) {
	columns := slices.Sorted(maps.Keys(values))
	args := make([]any, len(columns))
	for i, column := range columns {
		args[i] = values[column]
	}
	query := `INSERT INTO ` + table + ` (` + strings.Join(columns, ", ") + `) VALUES (` + Placeholders(len(columns)) + `) RETURNING id`
	var id int64
	if err := conn.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("add to %s: %w", table, err)
	}
	return id, nil
}

// Update changes the given columns of a row. The caller has checked whose row it is.
func Update(ctx context.Context, conn Querier, table string, id int64, values map[string]any) error {
	columns := slices.Sorted(maps.Keys(values))
	args := make([]any, len(columns), len(columns)+1)
	for i, column := range columns {
		args[i] = values[column]
	}
	query := `UPDATE ` + table + ` SET ` + strings.Join(columns, " = ?, ") + ` = ? WHERE id = ?`
	if _, err := conn.ExecContext(ctx, query, append(args, id)...); err != nil {
		return fmt.Errorf("update %s: %w", table, err)
	}
	return nil
}

// Delete removes a row. The caller has checked whose row it is.
func Delete(ctx context.Context, conn Querier, table string, id int64) error {
	query := `DELETE FROM ` + table + ` WHERE id = ?`
	if _, err := conn.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("delete from %s: %w", table, err)
	}
	return nil
}

// Exec runs a statement; doing names it in the error.
func Exec(ctx context.Context, conn Querier, doing, query string, args ...any) error {
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", doing, err)
	}
	return nil
}
