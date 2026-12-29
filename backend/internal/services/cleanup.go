package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fufu/backend/internal/media"
	"fufu/backend/internal/repositories"
)

type CleanupService struct {
	*dependencies
}

// NewCleanupService lets the worker start without creating the HTTP application.
func NewCleanupService(db *pgxpool.Pool, store media.Store) *CleanupService {
	return &CleanupService{dependencies: &dependencies{DB: db, Options: Options{MediaStore: store}}}
}

// Cleanup is retryable: failed file removal rolls back the job, already removed files are safe.
func (a *CleanupService) Cleanup(ctx context.Context) error {
	if err := a.CleanupAccounts(ctx); err != nil {
		return err
	}
	return a.CleanupOrphanMedia(ctx)
}

// CleanupAccounts runs frequently so deletion and retention do not wait for a storage scan.
func (a *CleanupService) CleanupAccounts(ctx context.Context) error {
	for i := 0; i < 50; i++ {
		done, err := a.purgeOne(ctx)
		if err != nil {
			return err
		}
		if !done {
			break
		}
	}
	if err := repositories.RemoveExpired(ctx, a.DB); err != nil {
		return err
	}
	return nil
}

// CleanupOrphanMedia scans only the app's prefix. Remote providers have listing quotas.
func (a *CleanupService) CleanupOrphanMedia(ctx context.Context) error {
	return a.Options.MediaStore.List(ctx, func(object media.Object) error {
		if time.Since(object.Modified) < 24*time.Hour {
			return nil
		}
		exists, e := repositories.MediaExists(ctx, a.DB, object.Key)
		if e != nil {
			return e
		}
		if !exists {
			return a.Options.MediaStore.Delete(ctx, object.Key)
		}
		return nil
	})
}

func (a *CleanupService) purgeOne(ctx context.Context) (bool, error) {
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	id, err := repositories.NextDeletion(ctx, tx)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	keys, err := repositories.MediaKeys(ctx, tx, id)
	if err != nil {
		return false, err
	}
	for _, key := range keys {
		if err = a.Options.MediaStore.Delete(ctx, key); err != nil {
			return false, err
		}
	}
	// Other people's reply trees survive as empty tombstones where needed.
	if err := repositories.PurgeAccount(ctx, tx, id); err != nil {
		return false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
