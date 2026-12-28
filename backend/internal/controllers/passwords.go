package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) RegisterPassword(w http.ResponseWriter, r *http.Request) error {
	session, err := c.service.RegisterPassword(r.Context(), remoteIP(r), r.UserAgent(), jsonBody[models.PasswordInput](w, r))
	if err != nil {
		return err
	}
	c.session(w, session)
	return nil
}

func (c *Controller) PasswordSignIn(w http.ResponseWriter, r *http.Request) error {
	session, err := c.service.PasswordSignIn(r.Context(), remoteIP(r), r.UserAgent(), jsonBody[models.PasswordInput](w, r))
	if err != nil {
		return err
	}
	c.session(w, session)
	return nil
}

func (c *Controller) ChangePassword(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.ChangePassword(r.Context(), who(r), jsonBody[models.ChangePasswordInput](w, r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
