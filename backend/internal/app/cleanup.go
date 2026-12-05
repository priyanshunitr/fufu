package app

import (
	"context"
	"fufu/backend/internal/media"
	"github.com/jackc/pgx/v5"
	"time"
)

// Cleanup is retryable: failed file removal rolls back the job, already removed files are safe.
func (a *App) Cleanup(ctx context.Context) error {
	if err := a.CleanupAccounts(ctx); err != nil {
		return err
	}
	return a.CleanupOrphanMedia(ctx)
}

// CleanupAccounts runs frequently so deletion and retention do not wait for a storage scan.
func (a *App) CleanupAccounts(ctx context.Context) error {
	for i := 0; i < 50; i++ {
		done, err := a.purgeOne(ctx)
		if err != nil {
			return err
		}
		if !done {
			break
		}
	}
	for _, q := range []string{`DELETE FROM sessions WHERE expires_at<now()`, `DELETE FROM verification_challenges WHERE expires_at<now()`, `DELETE FROM request_limits WHERE expires_at<now()`, `DELETE FROM admin_totp_steps WHERE step<extract(epoch FROM now())::bigint/30-2`, `DELETE FROM notifications WHERE created_at<now()-interval '30 days'`, `DELETE FROM support_tickets WHERE status='resolved' AND created_at<now()-interval '30 days'`} {
		if _, err := a.DB.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

// CleanupOrphanMedia scans only the app's prefix. Remote providers have listing quotas.
func (a *App) CleanupOrphanMedia(ctx context.Context) error {
	return a.Options.MediaStore.List(ctx, func(object media.Object) error {
		if time.Since(object.Modified) < 24*time.Hour {
			return nil
		}
		var exists bool
		if e := a.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM media WHERE file_key=$1)`, object.Key).Scan(&exists); e != nil {
			return e
		}
		if !exists {
			return a.Options.MediaStore.Delete(ctx, object.Key)
		}
		return nil
	})
}
func (a *App) purgeOne(ctx context.Context) (bool, error) {
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var id string
	err = tx.QueryRow(ctx, `SELECT j.user_id FROM deletion_jobs j JOIN users u ON u.id=j.user_id WHERE u.status='deleting' ORDER BY j.requested_at FOR UPDATE OF j SKIP LOCKED LIMIT 1`).Scan(&id)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	rows, err := tx.Query(ctx, `SELECT file_key FROM media WHERE owner_id=$1`, id)
	if err != nil {
		return false, err
	}
	keys := []string{}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			rows.Close()
			return false, err
		}
		keys = append(keys, key)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return false, err
	}
	for _, key := range keys {
		if err = a.Options.MediaStore.Delete(ctx, key); err != nil {
			return false, err
		}
	}
	// Other people's reply trees survive as empty tombstones where needed.
	for _, q := range []string{`DELETE FROM verification_challenges WHERE email=(SELECT email FROM users WHERE id=$1)`, `DELETE FROM support_tickets WHERE email=(SELECT email FROM users WHERE id=$1)`, `DELETE FROM posts WHERE author_id=$1`, `UPDATE comments SET body='',status='deleted' WHERE author_id=$1`, `DELETE FROM users WHERE id=$1`} {
		if _, err = tx.Exec(ctx, q, id); err != nil {
			return false, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
