package app

import (
	"net/http"
	"strings"
	"time"
)

const unblocked = `NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=p.author_id) OR (b.target_id=$1 AND b.actor_id=p.author_id))`
const memberOfPost = `EXISTS(SELECT 1 FROM community_memberships cm WHERE cm.community_id=p.community_id AND cm.user_id=$1)`
const postJSON = `jsonb_build_object('id',p.id,'community_id',p.community_id,'community_name',c.name,'author_id',p.author_id,'author_name',cp.display_name,'title',p.title,'body',p.body,'created_at',p.created_at,'updated_at',p.updated_at,'is_owner',p.author_id=$1,'reacted',EXISTS(SELECT 1 FROM post_reactions pr WHERE pr.post_id=p.id AND pr.user_id=$1),'reaction_count',(SELECT count(*) FROM post_reactions pr WHERE pr.post_id=p.id),'comment_count',(SELECT count(*) FROM comments co JOIN users cu ON cu.id=co.author_id AND cu.status='active' WHERE co.post_id=p.id AND co.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id))))`
const postFrom = ` FROM posts p JOIN communities c ON c.id=p.community_id JOIN users u ON u.id=p.author_id AND u.status='active' JOIN community_profiles cp ON cp.user_id=p.author_id `
const visiblePost = `p.status='active' AND ` + memberOfPost + ` AND ` + unblocked

func (a *App) communityRoutes() {
	a.route("GET /api/v1/communities", true, true, a.communities)
	a.route("GET /api/v1/communities/{id}", true, true, a.community)
	a.route("PUT /api/v1/communities/{id}/membership", true, true, a.join)
	a.route("DELETE /api/v1/communities/{id}/membership", true, true, a.leave)
	a.route("GET /api/v1/feed", true, true, a.feed)
	a.route("GET /api/v1/communities/{id}/posts", true, true, a.communityPosts)
	a.route("POST /api/v1/communities/{id}/posts", true, true, a.createPost)
	a.route("GET /api/v1/posts/{id}", true, true, a.post)
	a.route("PATCH /api/v1/posts/{id}", true, true, a.editPost)
	a.route("DELETE /api/v1/posts/{id}", true, true, a.deletePost)
	a.route("PUT /api/v1/posts/{id}/reaction", true, true, a.react)
	a.route("DELETE /api/v1/posts/{id}/reaction", true, true, a.unreact)
	a.route("GET /api/v1/posts/{id}/comments", true, true, a.comments)
	a.route("POST /api/v1/posts/{id}/comments", true, true, a.createComment)
	a.route("PATCH /api/v1/comments/{id}", true, true, a.editComment)
	a.route("DELETE /api/v1/comments/{id}", true, true, a.deleteComment)
	a.route("GET /api/v1/me/posts", true, true, a.ownPosts)
	a.route("GET /api/v1/me/comments", true, true, a.ownComments)
	a.route("GET /api/v1/notifications", true, true, a.notifications)
	a.route("PUT /api/v1/notifications/{id}/read", true, true, a.readNotification)
	a.route("POST /api/v1/admin/communities", true, true, a.createCommunity)
	a.route("PATCH /api/v1/admin/communities/{id}", true, true, a.editCommunity)
}

const communityJSON = `jsonb_build_object('id',c.id,'slug',c.slug,'name',c.name,'description',c.description,'icon',c.icon,'rules',c.rules,'status',c.status,'joined',EXISTS(SELECT 1 FROM community_memberships m WHERE m.community_id=c.id AND m.user_id=$1),'member_count',(SELECT count(*) FROM community_memberships m JOIN users u ON u.id=m.user_id AND u.status='active' WHERE m.community_id=c.id))`

func (a *App) communities(w http.ResponseWriter, r *http.Request) error {
	return a.items(w, r, `SELECT `+communityJSON+` FROM communities c WHERE c.status='active' OR $2::text='admin' OR EXISTS(SELECT 1 FROM community_memberships m WHERE m.community_id=c.id AND m.user_id=$1) ORDER BY c.name LIMIT 100`, who(r).ID, who(r).Role)
}
func (a *App) community(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	return a.object(w, r, `SELECT `+communityJSON+` FROM communities c WHERE c.id=$2`, who(r).ID, r.PathValue("id"))
}
func (a *App) join(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	var status string
	if err := a.DB.QueryRow(r.Context(), `SELECT status FROM communities WHERE id=$1`, r.PathValue("id")).Scan(&status); err != nil {
		return err
	}
	if status != "active" {
		return bad("This community is archived.")
	}
	_, err := a.DB.Exec(r.Context(), `INSERT INTO community_memberships(community_id,user_id) SELECT id,$2 FROM communities WHERE id=$1 AND status='active' ON CONFLICT DO NOTHING`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) leave(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	_, err := a.DB.Exec(r.Context(), `DELETE FROM community_memberships WHERE community_id=$1 AND user_id=$2`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) membership(r *http.Request, id string, writeAccess bool) error {
	if !validID(id) {
		return missing
	}
	var status string
	if err := a.DB.QueryRow(r.Context(), `SELECT c.status FROM communities c JOIN community_memberships m ON m.community_id=c.id WHERE c.id=$1 AND m.user_id=$2`, id, who(r).ID).Scan(&status); err != nil {
		return missing
	}
	if writeAccess && status != "active" {
		return bad("This community is archived and read-only.")
	}
	return nil
}
func (a *App) feed(w http.ResponseWriter, r *http.Request) error {
	t, id, err := cursor(r)
	if err != nil {
		return err
	}
	filter := r.URL.Query().Get("community_id")
	if filter != "" && !validID(filter) {
		return bad("Invalid community.")
	}
	return a.page(w, r, `SELECT `+postJSON+postFrom+` WHERE `+visiblePost+` AND (p.created_at,p.id)<($2::timestamptz,$3::uuid) AND ($4='' OR p.community_id=NULLIF($4,'')::uuid) ORDER BY p.created_at DESC,p.id DESC LIMIT 31`, who(r).ID, t, id, filter)
}
func (a *App) communityPosts(w http.ResponseWriter, r *http.Request) error {
	if err := a.membership(r, r.PathValue("id"), false); err != nil {
		return err
	}
	query := r.URL.Query()
	query.Set("community_id", r.PathValue("id"))
	r.URL.RawQuery = query.Encode()
	return a.feed(w, r)
}
func (a *App) post(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	return a.object(w, r, `SELECT `+postJSON+postFrom+` WHERE p.id=$2 AND `+visiblePost, who(r).ID, r.PathValue("id"))
}
func (a *App) ownPosts(w http.ResponseWriter, r *http.Request) error {
	t, id, err := cursor(r)
	if err != nil {
		return err
	}
	return a.page(w, r, `SELECT `+postJSON+postFrom+` WHERE p.author_id=$1 AND p.status='active' AND (p.created_at,p.id)<($2::timestamptz,$3::uuid) ORDER BY p.created_at DESC,p.id DESC LIMIT 31`, who(r).ID, t, id)
}
func contentOK(text string, max int) bool {
	return bounded(text, 1, max) && !strings.ContainsRune(text, '\x00')
}
func (a *App) createPost(w http.ResponseWriter, r *http.Request) error {
	if err := a.membership(r, r.PathValue("id"), true); err != nil {
		return err
	}
	if err := a.limit(r, "posts:"+who(r).ID, 10, time.Hour); err != nil {
		return err
	}
	var in struct {
		Title    string `json:"title"`
		Body     string `json:"body"`
		ClientID string `json:"client_id"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := a.screenText(in.Title, in.Body); err != nil {
		return err
	}
	if !bounded(in.Title, 0, 120) || !contentOK(in.Body, 4000) || !validID(in.ClientID) {
		return bad("Add a post of 1–4,000 characters and a valid request ID.")
	}
	var id string
	err := a.DB.QueryRow(r.Context(), `INSERT INTO posts(community_id,author_id,title,body,client_id) SELECT c.id,$2,$3,$4,$5 FROM communities c JOIN community_memberships m ON m.community_id=c.id AND m.user_id=$2 WHERE c.id=$1 AND c.status='active' ON CONFLICT(author_id,client_id) DO UPDATE SET client_id=excluded.client_id WHERE posts.community_id=excluded.community_id AND posts.body=excluded.body AND posts.title=excluded.title RETURNING id`, r.PathValue("id"), who(r).ID, strings.TrimSpace(in.Title), strings.TrimSpace(in.Body), in.ClientID).Scan(&id)
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) editPost(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := a.screenText(in.Title, in.Body); err != nil {
		return err
	}
	if !bounded(in.Title, 0, 120) || !contentOK(in.Body, 4000) {
		return bad("Check the post length.")
	}
	result, err := a.DB.Exec(r.Context(), `UPDATE posts SET title=$3,body=$4,updated_at=now() WHERE id=$1 AND author_id=$2 AND status='active' AND EXISTS(SELECT 1 FROM communities c WHERE c.id=posts.community_id AND c.status='active')`, r.PathValue("id"), who(r).ID, strings.TrimSpace(in.Title), strings.TrimSpace(in.Body))
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return missing
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) deletePost(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	result, err := a.DB.Exec(r.Context(), `UPDATE posts SET status='deleted',title='',body='',updated_at=now() WHERE id=$1 AND author_id=$2`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return missing
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) visiblePostID(r *http.Request, id string, writeAccess bool) error {
	if !validID(id) {
		return missing
	}
	var status string
	err := a.DB.QueryRow(r.Context(), `SELECT c.status `+postFrom+` WHERE p.id=$2 AND `+visiblePost, who(r).ID, id).Scan(&status)
	if err != nil {
		return missing
	}
	if writeAccess && status != "active" {
		return bad("This community is archived and read-only.")
	}
	return nil
}
func (a *App) react(w http.ResponseWriter, r *http.Request) error {
	if err := a.visiblePostID(r, r.PathValue("id"), true); err != nil {
		return err
	}
	_, err := a.DB.Exec(r.Context(), `INSERT INTO post_reactions(post_id,user_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) unreact(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	_, err := a.DB.Exec(r.Context(), `DELETE FROM post_reactions WHERE post_id=$1 AND user_id=$2`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
