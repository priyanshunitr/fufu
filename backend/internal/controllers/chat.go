package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) GetNotificationPreferences(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.GetNotificationPreferences(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) MatchDetail(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.MatchDetail(r.Context(), who(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Messages(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Messages(r.Context(), who(r), r.PathValue("id"), r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) SendMessage(w http.ResponseWriter, r *http.Request) error {
	id, err := c.service.SendMessage(r.Context(), who(r), r.PathValue("id"), jsonBody[models.SendMessageInput](w, r))
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}

func (c *Controller) ReadMessages(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.ReadMessages(r.Context(), who(r), r.PathValue("id"), jsonBody[models.ReadMessagesInput](w, r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) HideConversation(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.HideConversation(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) NotificationPreferences(w http.ResponseWriter, r *http.Request) error {
	var in models.NotificationPreferencesInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := c.service.NotificationPreferences(r.Context(), who(r), in); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
