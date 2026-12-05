package app

import (
	"net/http"
	"strings"
)

func (a *App) screenText(values ...string) error {
	for _, value := range values {
		if strings.ContainsRune(value, '\x00') {
			return bad("Remove invalid characters.")
		}
		lower := strings.ToLower(value)
		for _, term := range a.Options.BlockedTerms {
			term = strings.ToLower(strings.TrimSpace(term))
			if term != "" && strings.Contains(lower, term) {
				return bad("Please revise this text under the community rules. Contact support if this seems wrong.")
			}
		}
	}
	return nil
}
func (a *App) operationsRoutes() {
	a.route("GET /api/v1/admin/overview", true, true, func(w http.ResponseWriter, r *http.Request) error {
		if err := a.staff(r); err != nil {
			return err
		}
		return a.object(w, r, `SELECT jsonb_build_object('open_reports',(SELECT count(*) FROM reports WHERE status='open'),'open_support',(SELECT count(*) FROM support_tickets WHERE status='open'),'pending_deletions',(SELECT count(*) FROM deletion_jobs),'oldest_deletion',(SELECT min(requested_at) FROM deletion_jobs),'migrations',(SELECT count(*) FROM schema_migrations))`)
	})
	a.route("GET /api/v1/admin/actions", true, true, func(w http.ResponseWriter, r *http.Request) error {
		if err := a.moderator(r); err != nil {
			return err
		}
		return a.items(w, r, `SELECT jsonb_build_object('id',ma.id,'action',ma.action,'note',ma.note,'created_at',ma.created_at,'report_id',ma.report_id) FROM moderation_actions ma LEFT JOIN reports r ON r.id=ma.report_id WHERE `+reportScope+` ORDER BY ma.created_at DESC LIMIT 100`, who(r).ID, who(r).Role)
	})
}
