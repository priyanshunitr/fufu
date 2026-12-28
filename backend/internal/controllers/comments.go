package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) Comments(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Comments(r.Context(), who(r), r.PathValue("id"), r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) OwnComments(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.OwnComments(r.Context(), who(r), r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) CreateComment(w http.ResponseWriter, r *http.Request) error {
	id, err := c.service.CreateComment(r.Context(), who(r), r.PathValue("id"), jsonBody[models.CreateCommentInput](w, r))
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}

func (c *Controller) EditComment(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.EditComment(r.Context(), who(r), r.PathValue("id"), jsonBody[models.EditCommentInput](w, r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) DeleteComment(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.DeleteComment(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Notifications(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Notifications(r.Context(), who(r), r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) ReadNotification(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.ReadNotification(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
