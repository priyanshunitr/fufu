package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) Communities(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Communities(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Community(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Community(r.Context(), who(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Join(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Join(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Leave(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Leave(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Feed(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Feed(r.Context(), who(r), r.URL.Query().Get("cursor"), r.URL.Query().Get("community_id"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) CommunityPosts(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.CommunityPosts(r.Context(), who(r), r.PathValue("id"), r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Post(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Post(r.Context(), who(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) OwnPosts(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.OwnPosts(r.Context(), who(r), r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) CreatePost(w http.ResponseWriter, r *http.Request) error {
	id, err := c.service.CreatePost(r.Context(), who(r), r.PathValue("id"), jsonBody[models.CreatePostInput](w, r))
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}

func (c *Controller) EditPost(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.EditPost(r.Context(), who(r), r.PathValue("id"), jsonBody[models.EditPostInput](w, r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) DeletePost(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.DeletePost(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) React(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.React(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Unreact(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Unreact(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
