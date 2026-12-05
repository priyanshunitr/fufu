package app

import (
	"context"
	"github.com/jackc/pgx/v5"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Cleanup is retryable: failed file removal rolls back the job, already removed files are safe.
func (a *App) Cleanup(ctx context.Context) error {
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
	files, err := os.ReadDir(a.Options.MediaDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".jpg") {
			continue
		}
		info, e := f.Info()
		if e != nil {
			return e
		}
		if time.Since(info.ModTime()) < 24*time.Hour {
			continue
		}
		var exists bool
		if e = a.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM media WHERE file_key=$1)`, f.Name()).Scan(&exists); e != nil {
			return e
		}
		if !exists {
			if e = os.Remove(filepath.Join(a.Options.MediaDir, f.Name())); e != nil && !os.IsNotExist(e) {
				return e
			}
		}
	}
	return nil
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
		if filepath.Base(key) != key {
			return false, bad("Invalid stored media key.")
		}
		if err = os.Remove(filepath.Join(a.Options.MediaDir, key)); err != nil && !os.IsNotExist(err) {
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
