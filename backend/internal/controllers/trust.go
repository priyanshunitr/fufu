package controllers

import (
	"net/http"

	"fufu/backend/internal/models"
)

func (c *Controller) Blocks(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Blocks(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Reports(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.Reports(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) Block(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Block(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Unblock(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.Unblock(r.Context(), who(r), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (c *Controller) Report(w http.ResponseWriter, r *http.Request) error {
	var in models.ReportInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	id, err := c.service.Report(r.Context(), who(r), in)
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}

func (c *Controller) StepUp(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.StepUp(r.Context(), who(r), jsonBody[models.StepUpInput](w, r)); err != nil {
		return err
	}
	write(w, 200, map[string]bool{"verified": true})
	return nil
}

func (c *Controller) AdminReports(w http.ResponseWriter, r *http.Request) error {
	data, err := c.service.AdminReports(r.Context(), who(r))
	if err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}

func (c *Controller) ResolveReport(w http.ResponseWriter, r *http.Request) error {
	if err := c.service.ResolveReport(r.Context(), who(r), r.PathValue("id"), jsonBody[models.ResolveReportInput](w, r)); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
