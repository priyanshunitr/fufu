package services

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"time"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type MediaService struct {
	*dependencies
}

func (a *MediaService) Photos(ctx context.Context, actor models.Identity) (*models.Page, error) {
	return repositories.Photos(ctx, a.DB, actor.ID)
}

func (a *MediaService) UploadPhoto(ctx context.Context, actor models.Identity, data []byte) (string, error) {
	info, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || info.Width < 1 || info.Height < 1 || info.Width > 4096 || info.Height > 4096 {
		return "", Bad("Use a JPEG or PNG up to 4096 pixels on each side.")
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", Bad("This photo is invalid.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if _, err = repositories.LockUser(ctx, tx, actor.ID); err != nil {
		return "", err
	}
	count, err := repositories.PhotoCount(ctx, tx, actor.ID)
	if err != nil {
		return "", err
	}
	if count >= 6 {
		return "", Bad("You can add up to six photos.")
	}
	id, err := repositories.NewPhotoID(ctx, tx)
	if err != nil {
		return "", err
	}
	key := id + ".jpg"
	var encoded bytes.Buffer
	// Re-encoding strips source metadata rather than serving arbitrary uploads.
	if err = jpeg.Encode(&encoded, decoded, &jpeg.Options{Quality: 85}); err != nil {
		return "", err
	}
	if err = a.Options.MediaStore.Put(ctx, key, encoded.Bytes()); err != nil {
		return "", err
	}
	committed := false
	commitAttempted := false
	defer func() {
		if !committed && !commitAttempted {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_ = a.Options.MediaStore.Delete(cleanup, key)
		}
	}()
	if err = repositories.InsertPhoto(ctx, tx, id, actor.ID, key); err != nil {
		return "", err
	}
	// If commit acknowledgement is lost, retain the object for orphan reconciliation.
	commitAttempted = true
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	committed = true
	return id, nil
}

func (a *MediaService) canViewPhotos(ctx context.Context, actor models.Identity, owner string) (bool, error) {
	if owner == actor.ID {
		return true, nil
	}
	return repositories.DatingVisible(ctx, a.DB, actor.ID, owner)
}

func (a *MediaService) GetPhoto(ctx context.Context, actor models.Identity, id string) (io.ReadCloser, error) {
	if !validID(id) {
		return nil, Missing
	}
	owner, key, err := repositories.Photo(ctx, a.DB, id)
	if err != nil {
		return nil, err
	}
	allowed, err := a.canViewPhotos(ctx, actor, owner)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, Missing
	}
	f, err := a.Options.MediaStore.Open(ctx, key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, Missing
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (a *MediaService) DeletePhoto(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = repositories.LockUser(ctx, tx, actor.ID); err != nil {
		return err
	}
	key, err := repositories.DeletePhoto(ctx, tx, resourceID, actor.ID)
	if err != nil {
		return err
	}
	if err = repositories.PauseIfNoPhotos(ctx, tx, actor.ID); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	// Access is revoked by the committed row deletion; orphan cleanup retries storage failures.
	_ = a.Options.MediaStore.Delete(ctx, key)
	return nil
}
