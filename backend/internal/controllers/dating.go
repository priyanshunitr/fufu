package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) PauseDiscovery(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.PauseDiscovery(r.Context(), who(r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) ResetPasses(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.ResetPasses(r.Context(), who(r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) OwnDating(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.OwnDating(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) SaveDating(w http.ResponseWriter, r *http.Request) error {
	var in models.DatingInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := c.service.SaveDating(r.Context(), who(r), in); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Discovery(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Discovery(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) DatingProfile(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.DatingProfile(r.Context(), who(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) DatingAction(w http.ResponseWriter, r *http.Request) error {
	var in models.DatingActionInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	matchID, err := c.service.DatingAction(r.Context(), who(r), in)
	if err != nil {
		return err
	}
	write(w, 200, map[string]any{"match_id": matchID})
	return nil
}

func (c *Controller) Matches(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Matches(r.Context(), who(r), r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Unmatch(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Unmatch(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
