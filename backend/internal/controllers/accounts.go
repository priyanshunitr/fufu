package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) AuthOptions(w http.ResponseWriter, r *http.Request) error {
	mode := c.service.AuthMode()
	write(w, 200, map[string]any{"mode": mode, "email_code_required": mode == "email_code"})
	return nil
}

func (c *Controller) Interests(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Interests(r.Context())
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) RequestCode(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.RequestCode(r.Context(), remoteIP(r), jsonBody[models.RequestCodeInput](w, r)); err != nil {
		return err
	}
	write(w, 202, map[string]string{"message": "If this address can receive mail, a sign-in code has been sent. Wait 60 seconds before requesting another."})
	return nil
}

func (c *Controller) VerifyCode(w http.ResponseWriter, r *http.Request) error {
	session, err := c.service.VerifyCode(r.Context(), remoteIP(r), r.UserAgent(), jsonBody[models.VerifyCodeInput](w, r))
	if err != nil {
		return err
	}
	c.session(w, session)
	return nil
}

func (c *Controller) LocalSignIn(w http.ResponseWriter, r *http.Request) error {
	session, err := c.service.LocalSignIn(r.Context(), remoteIP(r), r.UserAgent(), jsonBody[models.LocalSignInInput](w, r))
	if err != nil {
		return err
	}
	c.session(w, session)
	return nil
}

func (c *Controller) Me(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Me(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Onboard(w http.ResponseWriter, r *http.Request) error {
	var in models.OnboardInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	data, err := c.service.Onboard(r.Context(), who(r), in)
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) UpdateCommunityProfile(w http.ResponseWriter, r *http.Request) error {
	var in models.UpdateCommunityProfileInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	data, err := c.service.UpdateCommunityProfile(r.Context(), who(r), in)
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Logout(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Logout(r.Context(), who(r)); err != nil {
		return err
	}
	c.setCookie(w, "", -1)
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Sessions(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Sessions(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) RevokeSession(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.RevokeSession(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
