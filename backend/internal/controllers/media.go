package controllers

import (
	"io"
	"log/slog"
	"net/http"

	"fufu/backend/internal/services"
)

func (c *Controller) Photos(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Photos(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) UploadPhoto(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		return services.Bad("Choose a JPEG or PNG smaller than 6 MB.")
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("photo")
	if err != nil {
		return services.Bad("Choose a photo.")
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return services.Bad("Could not read this photo.")
	}

	id, err := c.service.UploadPhoto(r.Context(), who(r), data)
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}

func (c *Controller) GetPhoto(w http.ResponseWriter, r *http.Request) error {
	f, err := c.service.GetPhoto(r.Context(), who(r), r.PathValue("id"))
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

func (c *Controller) DeletePhoto(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.DeletePhoto(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
