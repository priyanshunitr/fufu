package app

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"time"
)

func (a *App) mediaRoutes() {
	a.route("POST /api/v1/me/photos", true, true, a.uploadPhoto)
	a.route("GET /api/v1/me/photos", true, true, func(w http.ResponseWriter, r *http.Request) error {
		return a.items(w, r, `SELECT jsonb_build_object('id',id,'created_at',created_at) FROM media WHERE owner_id=$1 ORDER BY created_at`, who(r).ID)
	})
	a.route("GET /api/v1/media/{id}", true, true, a.getPhoto)
	a.route("DELETE /api/v1/me/photos/{id}", true, true, a.deletePhoto)
}
func (a *App) uploadPhoto(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		return bad("Choose a JPEG or PNG smaller than 6 MB.")
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("photo")
	if err != nil {
		return bad("Choose a photo.")
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return bad("Could not read this photo.")
	}
	info, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || info.Width < 1 || info.Height < 1 || info.Width > 4096 || info.Height > 4096 {
		return bad("Use a JPEG or PNG up to 4096 pixels on each side.")
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return bad("This photo is invalid.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var locked string
	if err = tx.QueryRow(r.Context(), `SELECT id FROM users WHERE id=$1 FOR UPDATE`, who(r).ID).Scan(&locked); err != nil {
		return err
	}
	var count int
	if err = tx.QueryRow(r.Context(), `SELECT count(*) FROM media WHERE owner_id=$1`, who(r).ID).Scan(&count); err != nil {
		return err
	}
	if count >= 6 {
		return bad("You can add up to six photos.")
	}
	var id string
	if err = tx.QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&id); err != nil {
		return err
	}
	key := id + ".jpg"
	var encoded bytes.Buffer
	// Re-encoding strips source metadata rather than serving arbitrary uploads.
	if err = jpeg.Encode(&encoded, decoded, &jpeg.Options{Quality: 85}); err != nil {
		return err
	}
	if err = a.Options.MediaStore.Put(r.Context(), key, encoded.Bytes()); err != nil {
		return err
	}
	committed := false
	commitAttempted := false
	defer func() {
		if !committed && !commitAttempted {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
			defer cancel()
			_ = a.Options.MediaStore.Delete(cleanup, key)
		}
	}()
	if _, err = tx.Exec(r.Context(), `INSERT INTO media(id,owner_id,file_key) VALUES($1,$2,$3)`, id, who(r).ID, key); err != nil {
		return err
	}
	// If commit acknowledgement is lost, retain the object for orphan reconciliation.
	commitAttempted = true
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	committed = true
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) canViewPhotos(r *http.Request, owner string) (bool, error) {
	if owner == who(r).ID {
		return true, nil
	}
	var ok bool
	err := a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 `+datingFrom+` WHERE u.id=$2 AND `+datingVisible+`)`, who(r).ID, owner).Scan(&ok)
	return ok, err
}
func (a *App) getPhoto(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if !validID(id) {
		return missing
	}
	var owner, key string
	if err := a.DB.QueryRow(r.Context(), `SELECT owner_id,file_key FROM media WHERE id=$1`, id).Scan(&owner, &key); err != nil {
		return err
	}
	allowed, err := a.canViewPhotos(r, owner)
	if err != nil {
		return err
	}
	if !allowed {
		return missing
	}
	f, err := a.Options.MediaStore.Open(r.Context(), key)
	if errors.Is(err, fs.ErrNotExist) {
		return missing
	}
	if err != nil {
		return err
	}
	defer f.Close()
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, no-store")
	_, err = io.Copy(w, f)
	if err != nil {
		// Headers/body may already be sent. Do not append a JSON error to a JPEG.
		slog.Warn("Photo stream interrupted")
	}
	return nil
}
func (a *App) deletePhoto(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	var key string
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var locked string
	if err = tx.QueryRow(r.Context(), `SELECT id FROM users WHERE id=$1 FOR UPDATE`, who(r).ID).Scan(&locked); err != nil {
		return err
	}
	if err := tx.QueryRow(r.Context(), `DELETE FROM media WHERE id=$1 AND owner_id=$2 RETURNING file_key`, r.PathValue("id"), who(r).ID).Scan(&key); err != nil {
		return err
	}
	if _, err = tx.Exec(r.Context(), `UPDATE dating_profiles SET discoverable=false WHERE user_id=$1 AND NOT EXISTS(SELECT 1 FROM media WHERE owner_id=$1)`, who(r).ID); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	// Access is revoked by the committed row deletion; orphan cleanup retries storage failures.
	_ = a.Options.MediaStore.Delete(r.Context(), key)
	w.WriteHeader(204)
	return nil
}
