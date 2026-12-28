package repositories

import (
	"context"

	"fufu/backend/internal/models"
)

func SessionIdentity(ctx context.Context, db DBTX, tokenHash []byte) (models.Identity, error) {
	const query = `SELECT u.id,s.id,u.role,s.csrf_token,COALESCE(u.birth_date<=CURRENT_DATE-INTERVAL '18 years',false),COALESCE(s.admin_until>now(),false) FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now() AND u.status='active'`
	var id models.Identity
	err := db.QueryRow(ctx, query, tokenHash).Scan(&id.ID, &id.SessionID, &id.Role, &id.CSRF, &id.Adult, &id.Elevated)
	return id, err
}

func CountRequest(ctx context.Context, db DBTX, key, ttl string) (int, error) {
	const query = `INSERT INTO request_limits(key,hits,expires_at) VALUES($1,1,now()+$2::interval) ON CONFLICT(key) DO UPDATE SET hits=request_limits.hits+1 RETURNING hits`
	return one[int](db.QueryRow(ctx, query, key, ttl))
}
