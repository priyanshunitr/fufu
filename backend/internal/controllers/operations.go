package controllers

import (
	"net/http"
)

func (c *Controller) Overview(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Overview(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) ModerationActions(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.ModerationActions(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}
