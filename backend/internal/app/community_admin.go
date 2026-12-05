package app

import (
	"net/http"
	"regexp"
)

// A scoped moderator can only review content in communities assigned to them.
func (a *App) moderator(r *http.Request) error {
	if !who(r).Elevated {
		return forbidden
	}
	if who(r).Role != "member" {
		return nil
	}
	var ok bool
	err := a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM community_memberships WHERE user_id=$1 AND role='moderator')`, who(r).ID).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return forbidden
	}
	return nil
}

const reportScope = `($2::text<>'member' OR EXISTS(SELECT 1 FROM community_memberships cm WHERE cm.user_id=$1 AND cm.role='moderator' AND cm.community_id=COALESCE((SELECT community_id FROM posts WHERE id=r.post_id),(SELECT p.community_id FROM comments co JOIN posts p ON p.id=co.post_id WHERE co.id=r.comment_id))))`

type communityInput struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Rules       string `json:"rules"`
	Status      string `json:"status"`
}

func (a *App) createCommunity(w http.ResponseWriter, r *http.Request) error {
	if err := a.staff(r); err != nil {
		return err
	}
	if who(r).Role != "admin" {
		return forbidden
	}
	var in communityInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{2,39}$`).MatchString(in.Slug) || !bounded(in.Name, 2, 50) || !bounded(in.Description, 1, 500) || !bounded(in.Rules, 1, 2000) {
		return bad("Check the community name, slug, description and rules.")
	}
	var id string
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	err = tx.QueryRow(r.Context(), `INSERT INTO communities(slug,name,description,rules,icon) VALUES($1,$2,$3,$4,'people-outline') RETURNING id`, in.Slug, in.Name, in.Description, in.Rules).Scan(&id)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO moderation_actions(actor_id,action,note) VALUES($1,'community-created',$2)`, who(r).ID, id+": "+in.Name); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) editCommunity(w http.ResponseWriter, r *http.Request) error {
	if err := a.staff(r); err != nil {
		return err
	}
	if who(r).Role != "admin" {
		return forbidden
	}
	if !validID(r.PathValue("id")) {
		return missing
	}
	var in communityInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !bounded(in.Name, 2, 50) || !bounded(in.Description, 1, 500) || !bounded(in.Rules, 1, 2000) || (in.Status != "active" && in.Status != "archived") {
		return bad("Check the community fields.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	result, err := tx.Exec(r.Context(), `UPDATE communities SET name=$2,description=$3,rules=$4,status=$5 WHERE id=$1`, r.PathValue("id"), in.Name, in.Description, in.Rules, in.Status)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return missing
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO moderation_actions(actor_id,action,note) VALUES($1,'community-update',$2)`, who(r).ID, r.PathValue("id")+": "+in.Status)
	if err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
