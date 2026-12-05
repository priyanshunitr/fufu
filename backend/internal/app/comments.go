package app

import (
	"net/http"
	"strings"
	"time"
)

func (a *App) comments(w http.ResponseWriter, r *http.Request) error {
	if err := a.visiblePostID(r, r.PathValue("id"), false); err != nil {
		return err
	}
	t, id, err := cursor(r)
	if err != nil {
		return err
	}
	return a.page(w, r, `SELECT jsonb_build_object('id',co.id,'post_id',co.post_id,'parent_id',co.parent_id,'parent_preview',(SELECT jsonb_build_object('author_name',pp.display_name,'body',left(parent.body,120)) FROM comments parent JOIN users pu ON pu.id=parent.author_id AND pu.status='active' JOIN community_profiles pp ON pp.user_id=parent.author_id WHERE parent.id=co.parent_id AND parent.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=parent.author_id) OR (b.target_id=$1 AND b.actor_id=parent.author_id))),'author_id',CASE WHEN co.status='active' THEN co.author_id END,'author_name',CASE WHEN co.status='active' THEN cp.display_name ELSE 'Removed comment' END,'body',CASE WHEN co.status='active' THEN co.body ELSE '' END,'status',co.status,'created_at',co.created_at,'updated_at',co.updated_at,'is_owner',co.author_id=$1) FROM comments co LEFT JOIN community_profiles cp ON cp.user_id=co.author_id LEFT JOIN users u ON u.id=co.author_id WHERE co.post_id=$2 AND (co.author_id IS NULL OR u.status='active') AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id)) AND (co.created_at,co.id)<($3::timestamptz,$4::uuid) ORDER BY co.created_at DESC,co.id DESC LIMIT 31`, who(r).ID, r.PathValue("id"), t, id)
}
func (a *App) ownComments(w http.ResponseWriter, r *http.Request) error {
	t, id, err := cursor(r)
	if err != nil {
		return err
	}
	return a.page(w, r, `SELECT jsonb_build_object('id',co.id,'post_id',co.post_id,'body',co.body,'created_at',co.created_at) FROM comments co WHERE co.author_id=$1 AND co.status='active' AND (co.created_at,co.id)<($2::timestamptz,$3::uuid) ORDER BY co.created_at DESC,co.id DESC LIMIT 31`, who(r).ID, t, id)
}
func (a *App) createComment(w http.ResponseWriter, r *http.Request) error {
	if err := a.visiblePostID(r, r.PathValue("id"), true); err != nil {
		return err
	}
	if err := a.limit(r, "comments:"+who(r).ID, 60, time.Hour); err != nil {
		return err
	}
	var in struct {
		Body     string `json:"body"`
		ParentID string `json:"parent_id"`
		ClientID string `json:"client_id"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := a.screenText(in.Body); err != nil {
		return err
	}
	if !contentOK(in.Body, 1000) || !validID(in.ClientID) || (in.ParentID != "" && !validID(in.ParentID)) {
		return bad("Check your reply and request ID.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var recipient string
	if in.ParentID != "" {
		err = tx.QueryRow(r.Context(), `SELECT author_id FROM comments co WHERE id=$2 AND post_id=$3 AND parent_id IS NULL AND status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id))`, who(r).ID, in.ParentID, r.PathValue("id")).Scan(&recipient)
	} else {
		err = tx.QueryRow(r.Context(), `SELECT author_id FROM posts WHERE id=$1`, r.PathValue("id")).Scan(&recipient)
	}
	if err != nil {
		return bad("This reply target is no longer available.")
	}
	var id string
	err = tx.QueryRow(r.Context(), `INSERT INTO comments(post_id,author_id,parent_id,body,client_id) VALUES($1,$2,NULLIF($3,'')::uuid,$4,$5) ON CONFLICT(author_id,client_id) DO UPDATE SET client_id=excluded.client_id WHERE comments.post_id=excluded.post_id AND comments.parent_id IS NOT DISTINCT FROM excluded.parent_id AND comments.body=excluded.body RETURNING id`, r.PathValue("id"), who(r).ID, in.ParentID, strings.TrimSpace(in.Body), in.ClientID).Scan(&id)
	if err != nil {
		return err
	}
	if recipient != who(r).ID {
		_, err = tx.Exec(r.Context(), `INSERT INTO notifications(user_id,actor_id,kind,post_id,comment_id,dedupe_key) SELECT $1,$2,'reply',$3,$4,'reply:'||($4::uuid)::text FROM users u WHERE u.id=$1 AND u.status='active' AND COALESCE((SELECT community FROM notification_preferences WHERE user_id=$1),true) AND EXISTS(SELECT 1 FROM posts p JOIN community_memberships cm ON cm.community_id=p.community_id WHERE p.id=$3 AND cm.user_id=$1) AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=$2) OR (b.target_id=$1 AND b.actor_id=$2)) ON CONFLICT(dedupe_key) DO NOTHING`, recipient, who(r).ID, r.PathValue("id"), id)
		if err != nil {
			return err
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) editComment(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := a.screenText(in.Body); err != nil {
		return err
	}
	if !contentOK(in.Body, 1000) {
		return bad("A reply must be 1–1,000 characters.")
	}
	result, err := a.DB.Exec(r.Context(), `UPDATE comments SET body=$3,updated_at=now() WHERE id=$1 AND author_id=$2 AND status='active' AND EXISTS(SELECT 1 FROM posts p JOIN communities c ON c.id=p.community_id WHERE p.id=comments.post_id AND p.status='active' AND c.status='active')`, r.PathValue("id"), who(r).ID, strings.TrimSpace(in.Body))
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return missing
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) deleteComment(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	result, err := a.DB.Exec(r.Context(), `UPDATE comments SET body='',status='deleted',updated_at=now() WHERE id=$1 AND author_id=$2`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return missing
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) notifications(w http.ResponseWriter, r *http.Request) error {
	t, id, err := cursor(r)
	if err != nil {
		return err
	}
	return a.page(w, r, `SELECT jsonb_build_object('id',n.id,'kind',n.kind,'post_id',n.post_id,'match_id',n.match_id,'read',n.read_at IS NOT NULL,'created_at',n.created_at) FROM notifications n WHERE n.user_id=$1 AND (n.match_id IS NULL OR EXISTS(SELECT 1 FROM matches m WHERE m.id=n.match_id AND m.status='active')) AND (n.created_at,n.id)<($2::timestamptz,$3::uuid) AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=n.actor_id) OR (b.target_id=$1 AND b.actor_id=n.actor_id)) AND (n.actor_id IS NULL OR EXISTS(SELECT 1 FROM users u WHERE u.id=n.actor_id AND u.status='active')) AND (n.post_id IS NULL OR EXISTS(SELECT 1 FROM posts p JOIN community_memberships cm ON cm.community_id=p.community_id WHERE p.id=n.post_id AND p.status='active' AND cm.user_id=$1 AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=p.author_id) OR (b.target_id=$1 AND b.actor_id=p.author_id)))) AND (n.comment_id IS NULL OR EXISTS(SELECT 1 FROM comments co WHERE co.id=n.comment_id AND co.status='active')) ORDER BY n.created_at DESC,n.id DESC LIMIT 31`, who(r).ID, t, id)
}
func (a *App) readNotification(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	_, err := a.DB.Exec(r.Context(), `UPDATE notifications SET read_at=COALESCE(read_at,now()) WHERE id=$1 AND user_id=$2`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
