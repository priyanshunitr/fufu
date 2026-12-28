package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) MySupport(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.MySupport(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) AdminSupport(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.AdminSupport(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) DeleteAccount(w http.ResponseWriter, r *http.Request) error {
	var in models.DeleteAccountInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := c.service.DeleteAccount(r.Context(), who(r), in); err != nil {
		return err
	}
	c.setCookie(w, "", -1)
	write(w, 202, map[string]string{"message": "Your account is hidden and signed out. Cleanup is queued."})
	return nil
}

func (c *Controller) SupportTicket(w http.ResponseWriter, r *http.Request) error {
	var in models.SupportInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	id, err := c.service.SupportTicket(r.Context(), who(r), in)
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}

func (c *Controller) Appeal(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Appeal(r.Context(), remoteIP(r), jsonBody[models.SupportInput](w, r)); err != nil {
		return err
	}
	write(w, 202, map[string]string{"message": "Appeal received for local review. This does not change account access."})
	return nil
}

func (c *Controller) ResolveSupport(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.ResolveSupport(r.Context(), who(r), r.PathValue("id"), jsonBody[models.ResolveSupportInput](w, r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
