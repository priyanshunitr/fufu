package app

import (
	"net/http"
	"strings"
	"time"
)

func (a *App) chatRoutes() {
	a.route("GET /api/v1/matches/{id}", true, true, a.matchDetail)
	a.route("GET /api/v1/matches/{id}/messages", true, true, a.messages)
	a.route("POST /api/v1/matches/{id}/messages", true, true, a.sendMessage)
	a.route("PUT /api/v1/matches/{id}/read", true, true, a.readMessages)
	a.route("DELETE /api/v1/matches/{id}/inbox", true, true, a.hideConversation)
	a.route("GET /api/v1/me/notification-preferences", true, true, func(w http.ResponseWriter, r *http.Request) error {
		return a.object(w, r, `SELECT jsonb_build_object('community',COALESCE((SELECT community FROM notification_preferences WHERE user_id=$1),true),'dating',COALESCE((SELECT dating FROM notification_preferences WHERE user_id=$1),true))`, who(r).ID)
	})
	a.route("PUT /api/v1/me/notification-preferences", true, true, a.notificationPreferences)
}
func (a *App) matchDetail(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	return a.object(w, r, `SELECT jsonb_build_object('id',m.id,'user_id',u.id,'display_name',p.display_name,'status',m.status,'created_at',m.created_at)`+matchFrom+` WHERE m.id=$2 AND `+matchAccess, who(r).ID, r.PathValue("id"))
}
func (a *App) conversationAccess(r *http.Request, id string) (string, error) {
	if !validID(id) {
		return "", missing
	}
	var status string
	err := a.DB.QueryRow(r.Context(), `SELECT m.status`+matchFrom+` WHERE m.id=$2 AND `+matchAccess, who(r).ID, id).Scan(&status)
	return status, err
}
func (a *App) messages(w http.ResponseWriter, r *http.Request) error {
	if _, err := a.conversationAccess(r, r.PathValue("id")); err != nil {
		return err
	}
	t, id, err := cursor(r)
	if err != nil {
		return err
	}
	return a.page(w, r, `SELECT jsonb_build_object('id',ms.id,'sequence',ms.sequence::text,'client_id',ms.client_id,'body',ms.body,'mine',ms.sender_id=$1,'created_at',ms.created_at,'read',ms.sequence<=COALESCE((SELECT read_sequence FROM conversation_states cs WHERE cs.match_id=ms.match_id AND cs.user_id<>$1),0)) FROM messages ms WHERE ms.match_id=$2 AND (ms.created_at,ms.id)<($3::timestamptz,$4::uuid) ORDER BY ms.created_at DESC,ms.id DESC LIMIT 31`, who(r).ID, r.PathValue("id"), t, id)
}
func (a *App) sendMessage(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	var in struct {
		Body     string `json:"body"`
		ClientID string `json:"client_id"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := a.screenText(in.Body); err != nil {
		return err
	}
	if !contentOK(in.Body, 2000) || !validID(in.ClientID) {
		return bad("Send a message of 1–2,000 characters and a valid request ID.")
	}
	if err := a.limit(r, "messages:"+who(r).ID, 60, time.Minute); err != nil {
		return err
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var other string
	if err = tx.QueryRow(r.Context(), `SELECT u.id`+matchFrom+` WHERE m.id=$2 AND `+matchAccess, who(r).ID, r.PathValue("id")).Scan(&other); err != nil {
		return err
	}
	if err = lockPair(r, tx, other); err != nil {
		return err
	}
	// Recheck after taking the same participant locks used by block and unmatch.
	var status string
	if err = tx.QueryRow(r.Context(), `SELECT m.status`+matchFrom+` WHERE m.id=$2 AND `+matchAccess+` AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active') AND EXISTS(SELECT 1 FROM sessions WHERE id=$3 AND expires_at>now())`, who(r).ID, r.PathValue("id"), who(r).SessionID).Scan(&status); err != nil {
		return err
	}
	if status != "active" {
		return bad("This conversation has ended and is read-only.")
	}
	var id string
	err = tx.QueryRow(r.Context(), `INSERT INTO messages(match_id,sender_id,client_id,body) VALUES($1,$2,$3,$4) ON CONFLICT(sender_id,client_id) DO UPDATE SET client_id=excluded.client_id WHERE messages.match_id=excluded.match_id AND messages.body=excluded.body RETURNING id`, r.PathValue("id"), who(r).ID, in.ClientID, strings.TrimSpace(in.Body)).Scan(&id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO notifications(user_id,actor_id,kind,match_id,message_id,dedupe_key) SELECT $1,$2,'message',$3::uuid,$4::uuid,'message:'||($4::uuid)::text WHERE COALESCE((SELECT dating FROM notification_preferences WHERE user_id=$1),true) ON CONFLICT DO NOTHING`, other, who(r).ID, r.PathValue("id"), id)
	if err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) readMessages(w http.ResponseWriter, r *http.Request) error {
	if _, err := a.conversationAccess(r, r.PathValue("id")); err != nil {
		return err
	}
	var in struct {
		MessageID string `json:"message_id"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !validID(in.MessageID) {
		return bad("Choose a visible message.")
	}
	result, err := a.DB.Exec(r.Context(), `INSERT INTO conversation_states(match_id,user_id,read_sequence) SELECT match_id,$1,sequence FROM messages WHERE id=$2 AND match_id=$3 ON CONFLICT(match_id,user_id) DO UPDATE SET read_sequence=GREATEST(conversation_states.read_sequence,excluded.read_sequence)`, who(r).ID, in.MessageID, r.PathValue("id"))
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return missing
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) hideConversation(w http.ResponseWriter, r *http.Request) error {
	status, err := a.conversationAccess(r, r.PathValue("id"))
	if err != nil {
		return err
	}
	if status != "ended" {
		return bad("Unmatch before removing a conversation from your inbox.")
	}
	_, err = a.DB.Exec(r.Context(), `INSERT INTO conversation_states(match_id,user_id,hidden) VALUES($1,$2,true) ON CONFLICT(match_id,user_id) DO UPDATE SET hidden=true`, r.PathValue("id"), who(r).ID)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) notificationPreferences(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Community bool `json:"community"`
		Dating    bool `json:"dating"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	_, err := a.DB.Exec(r.Context(), `INSERT INTO notification_preferences(user_id,community,dating) VALUES($1,$2,$3) ON CONFLICT(user_id) DO UPDATE SET community=excluded.community,dating=excluded.dating`, who(r).ID, in.Community, in.Dating)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
