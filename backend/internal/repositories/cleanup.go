package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func MediaKeys(ctx context.Context, db DBTX, userID string) ([]string, error) {
	rows, err := db.Query(ctx, `SELECT file_key FROM media WHERE owner_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func RemoveExpired(ctx context.Context, db DBTX) error {
	for _, query := range []string{
		`DELETE FROM sessions WHERE expires_at<now()`,
		`DELETE FROM verification_challenges WHERE expires_at<now()`,
		`DELETE FROM request_limits WHERE expires_at<now()`,
		`DELETE FROM admin_totp_steps WHERE step<extract(epoch FROM now())::bigint/30-2`,
		`DELETE FROM notifications WHERE created_at<now()-interval '30 days'`,
		`DELETE FROM support_tickets WHERE status='resolved' AND created_at<now()-interval '30 days'`,
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

func PurgeAccount(ctx context.Context, db DBTX, userID string) error {
	for _, query := range []string{
		`DELETE FROM verification_challenges WHERE email=(SELECT email FROM users WHERE id=$1)`,
		`DELETE FROM support_tickets WHERE email=(SELECT email FROM users WHERE id=$1)`,
		`DELETE FROM posts WHERE author_id=$1`,
		`UPDATE comments SET body='',status='deleted' WHERE author_id=$1`,
		`DELETE FROM users WHERE id=$1`,
	} {
		if _, err := db.Exec(ctx, query, userID); err != nil {
			return err
		}
	}
	return nil
}

func MediaExists(ctx context.Context, db DBTX, key string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM media WHERE file_key=$1)`
	return one[bool](db.QueryRow(ctx, query, key))
}

func NextDeletion(ctx context.Context, db DBTX) (string, error) {
	const query = `SELECT j.user_id FROM deletion_jobs j JOIN users u ON u.id=j.user_id WHERE u.status='deleting' ORDER BY j.requested_at FOR UPDATE OF j SKIP LOCKED LIMIT 1`
	return one[string](db.QueryRow(ctx, query))
}
