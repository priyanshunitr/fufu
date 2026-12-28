package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) CreateCommunity(w http.ResponseWriter, r *http.Request) error {
	id, err := c.service.CreateCommunity(r.Context(), who(r), jsonBody[models.CommunityInput](w, r))
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}

func (c *Controller) EditCommunity(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.EditCommunity(r.Context(), who(r), r.PathValue("id"), jsonBody[models.CommunityInput](w, r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
