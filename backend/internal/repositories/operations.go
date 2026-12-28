package repositories

import (
	"context"
	"encoding/json"

	"fufu/backend/internal/models"
)

func Overview(ctx context.Context, db DBTX) (json.RawMessage, error) {
	const query = `SELECT jsonb_build_object('open_reports',(SELECT count(*) FROM reports WHERE status='open'),'open_support',(SELECT count(*) FROM support_tickets WHERE status='open'),'pending_deletions',(SELECT count(*) FROM deletion_jobs),'oldest_deletion',(SELECT min(requested_at) FROM deletion_jobs),'migrations',(SELECT count(*) FROM schema_migrations))`
	return one[json.RawMessage](db.QueryRow(ctx, query))
}

func ModerationActions(ctx context.Context, db DBTX, userID, role string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',ma.id,'action',ma.action,'note',ma.note,'created_at',ma.created_at,'report_id',ma.report_id) FROM moderation_actions ma LEFT JOIN reports r ON r.id=ma.report_id WHERE ` + reportScope + ` ORDER BY ma.created_at DESC LIMIT 100`
	return list(ctx, db, query, userID, role)
}
