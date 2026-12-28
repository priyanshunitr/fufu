// Package repositories owns the PostgreSQL queries used by the application.
package repositories

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fufu/backend/internal/models"
)

// DBTX lets a service run a query on its pool or inside an existing transaction.
type DBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func one[T any](row pgx.Row) (T, error) {
	var out T
	err := row.Scan(&out)
	return out, err
}

func list(ctx context.Context, db DBTX, query string, args ...any) (*models.Page, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []json.RawMessage{}
	}
	return &models.Page{Items: items}, nil
}

// Paginated queries select one extra row to decide if a cursor is needed.
func page(ctx context.Context, db DBTX, query string, args ...any) (*models.Page, error) {
	result, err := list(ctx, db, query, args...)
	if err != nil {
		return nil, err
	}
	if len(result.Items) > 30 {
		result.Items = result.Items[:30]
		var last struct {
			ID      string `json:"id"`
			Created string `json:"created_at"`
		}
		if err = json.Unmarshal(result.Items[29], &last); err != nil {
			return nil, err
		}
		cursor := base64.RawURLEncoding.EncodeToString([]byte(last.Created + "|" + last.ID))
		result.NextCursor = &cursor
	}
	return result, nil
}
