package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// Each runs a query and calls scan for every row.
func Each(ctx context.Context, conn Querier, query string, args []any, scan func(rows *sql.Rows) error) error {
	rows, err := conn.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// Exists tells whether a query finds any row.
func Exists(ctx context.Context, conn Querier, query string, args ...any) (bool, error) {
	var found bool
	whole := `SELECT EXISTS (` + query + `)`
	if err := conn.QueryRowContext(ctx, whole, args...).Scan(&found); err != nil {
		return false, fmt.Errorf("look up a row: %w", err)
	}
	return found, nil
}

// IDs returns the first column of a query.
func IDs(ctx context.Context, conn Querier, query string, args ...any) ([]int64, error) {
	ids := []int64{}
	err := Each(ctx, conn, query, args, func(rows *sql.Rows) error {
		var id int64
		err := rows.Scan(&id)
		ids = append(ids, id)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list ids: %w", err)
	}
	return ids, nil
}

// List encodes ids as one argument, for "id IN (SELECT value FROM json_each(?))": the number of arguments is limited.
func List(ids []int64) string {
	encoded, err := json.Marshal(ids)
	if err != nil || ids == nil {
		return "[]"
	}
	return string(encoded)
}

// Keys encodes the ids that are the keys of a map as List does.
func Keys[T any](records map[int64]T) string { return List(slices.Collect(maps.Keys(records))) }
