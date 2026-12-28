package repositories

import (
	"context"
	_ "image/png"

	"fufu/backend/internal/models"
)

func Photos(ctx context.Context, db DBTX, userID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',id,'created_at',created_at) FROM media WHERE owner_id=$1 ORDER BY created_at`
	return list(ctx, db, query, userID)
}

func PhotoCount(ctx context.Context, db DBTX, userID string) (int, error) {
	const query = `SELECT count(*) FROM media WHERE owner_id=$1`
	return one[int](db.QueryRow(ctx, query, userID))
}

func NewPhotoID(ctx context.Context, db DBTX) (string, error) {
	const query = `SELECT gen_random_uuid()::text`
	return one[string](db.QueryRow(ctx, query))
}

func InsertPhoto(ctx context.Context, db DBTX, photoID, userID, key string) error {
	const query = `INSERT INTO media(id,owner_id,file_key) VALUES($1,$2,$3)`
	_, err := db.Exec(ctx, query, photoID, userID, key)
	return err
}

func Photo(ctx context.Context, db DBTX, photoID string) (string, string, error) {
	const query = `SELECT owner_id,file_key FROM media WHERE id=$1`
	var owner string
	var key string
	err := db.QueryRow(ctx, query, photoID).Scan(&owner, &key)
	return owner, key, err
}

func DeletePhoto(ctx context.Context, db DBTX, photoID, userID string) (string, error) {
	const query = `DELETE FROM media WHERE id=$1 AND owner_id=$2 RETURNING file_key`
	return one[string](db.QueryRow(ctx, query, photoID, userID))
}

func PauseIfNoPhotos(ctx context.Context, db DBTX, userID string) error {
	const query = `UPDATE dating_profiles SET discoverable=false WHERE user_id=$1 AND NOT EXISTS(SELECT 1 FROM media WHERE owner_id=$1)`
	_, err := db.Exec(ctx, query, userID)
	return err
}
