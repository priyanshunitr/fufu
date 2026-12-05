package app

import (
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
	"time"
)

const datingFrom = ` FROM dating_profiles d JOIN users u ON u.id=d.user_id JOIN community_profiles cp ON cp.user_id=u.id JOIN dating_profiles me ON me.user_id=$1 JOIN users mu ON mu.id=me.user_id `
const datingUnblocked = `NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=u.id) OR (b.target_id=$1 AND b.actor_id=u.id))`
const reciprocal = `d.discoverable AND me.discoverable AND d.gender=ANY(me.interested_in) AND me.gender=ANY(d.interested_in) AND date_part('year',age(u.birth_date)) BETWEEN me.min_age AND me.max_age AND date_part('year',age(mu.birth_date)) BETWEEN d.min_age AND d.max_age AND EXISTS(SELECT 1 FROM media WHERE owner_id=u.id) AND EXISTS(SELECT 1 FROM media WHERE owner_id=$1)`
const pairMatch = `m.user_low=LEAST($1::uuid,u.id) AND m.user_high=GREATEST($1::uuid,u.id)`
const datingVisible = `u.id<>$1 AND u.status='active' AND mu.status='active' AND ` + datingUnblocked + ` AND (EXISTS(SELECT 1 FROM matches m WHERE ` + pairMatch + ` AND m.status='active') OR (` + reciprocal + ` AND NOT EXISTS(SELECT 1 FROM matches m WHERE ` + pairMatch + ` AND m.status='ended')))`
const datingJSON = `jsonb_build_object('id',u.id,'display_name',cp.display_name,'age',date_part('year',age(u.birth_date)),'bio',d.bio,'prompt',d.prompt,'intention',d.intention,'interests',cp.interests,'shared_interests',ARRAY(SELECT unnest(cp.interests) INTERSECT SELECT unnest(p.interests) FROM community_profiles p WHERE p.user_id=$1),'shared_communities',CASE WHEN d.show_communities AND me.show_communities THEN ARRAY(SELECT c.name FROM community_memberships a JOIN community_memberships b ON a.community_id=b.community_id JOIN communities c ON c.id=a.community_id WHERE a.user_id=$1 AND b.user_id=u.id AND c.status='active') ELSE ARRAY[]::text[] END,'photos',ARRAY(SELECT id FROM media WHERE owner_id=u.id ORDER BY created_at))`

func (a *App) datingRoutes() {
	a.route("GET /api/v1/me/dating-profile", true, true, a.ownDating)
	a.route("PUT /api/v1/me/dating-profile", true, true, a.saveDating)
	a.route("DELETE /api/v1/me/dating-profile/discovery", true, true, func(w http.ResponseWriter, r *http.Request) error {
		_, err := a.DB.Exec(r.Context(), `UPDATE dating_profiles SET discoverable=false,updated_at=now() WHERE user_id=$1`, who(r).ID)
		if err != nil {
			return err
		}
		w.WriteHeader(204)
		return nil
	})
	a.route("GET /api/v1/discovery", true, true, a.discovery)
	a.route("DELETE /api/v1/me/passes", true, true, func(w http.ResponseWriter, r *http.Request) error {
		_, err := a.DB.Exec(r.Context(), `DELETE FROM dating_actions WHERE actor_id=$1 AND action='pass'`, who(r).ID)
		if err != nil {
			return err
		}
		w.WriteHeader(204)
		return nil
	})
	a.route("GET /api/v1/dating-profiles/{id}", true, true, a.datingProfile)
	a.route("POST /api/v1/dating-actions", true, true, a.datingAction)
	a.route("GET /api/v1/matches", true, true, a.matches)
	a.route("DELETE /api/v1/matches/{id}", true, true, a.unmatch)
}

type datingInput struct {
	Bio             string   `json:"bio"`
	Prompt          string   `json:"prompt"`
	Gender          string   `json:"gender"`
	InterestedIn    []string `json:"interested_in"`
	MinAge          int      `json:"min_age"`
	MaxAge          int      `json:"max_age"`
	Intention       string   `json:"intention"`
	Discoverable    bool     `json:"discoverable"`
	ShowCommunities bool     `json:"show_communities"`
}

func (a *App) ownDating(w http.ResponseWriter, r *http.Request) error {
	return a.object(w, r, `SELECT COALESCE((SELECT to_jsonb(d)-'user_id'-'updated_at' FROM dating_profiles d WHERE user_id=$1),'null'::jsonb)`, who(r).ID)
}
func genderOK(v string) bool { return v == "man" || v == "woman" || v == "nonbinary" }
func (a *App) saveDating(w http.ResponseWriter, r *http.Request) error {
	var in datingInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := a.screenText(in.Bio, in.Prompt); err != nil {
		return err
	}
	if !genderOK(in.Gender) || len(in.InterestedIn) < 1 || len(in.InterestedIn) > 3 || in.MinAge < 18 || in.MaxAge > 120 || in.MinAge > in.MaxAge || !bounded(in.Bio, 0, 500) || !bounded(in.Prompt, 0, 300) || (in.Intention != "relationship" && in.Intention != "casual" && in.Intention != "figuring_it_out") {
		return bad("Check your profile and preferences. Age limits must be 18–120.")
	}
	seen := map[string]bool{}
	for _, v := range in.InterestedIn {
		if !genderOK(v) || seen[v] {
			return bad("Choose valid preferences.")
		}
		seen[v] = true
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var id string
	if err = tx.QueryRow(r.Context(), `SELECT id FROM users WHERE id=$1 FOR UPDATE`, who(r).ID).Scan(&id); err != nil {
		return err
	}
	if in.Discoverable {
		var hasPhoto bool
		if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM media WHERE owner_id=$1)`, id).Scan(&hasPhoto); err != nil {
			return err
		}
		if !hasPhoto || !bounded(in.Bio, 10, 500) {
			return bad("Add a photo and a bio of at least 10 characters before enabling discovery.")
		}
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO dating_profiles(user_id,bio,prompt,gender,interested_in,min_age,max_age,intention,discoverable,show_communities) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT(user_id) DO UPDATE SET bio=excluded.bio,prompt=excluded.prompt,gender=excluded.gender,interested_in=excluded.interested_in,min_age=excluded.min_age,max_age=excluded.max_age,intention=excluded.intention,discoverable=excluded.discoverable,show_communities=excluded.show_communities,updated_at=now()`, id, strings.TrimSpace(in.Bio), strings.TrimSpace(in.Prompt), in.Gender, in.InterestedIn, in.MinAge, in.MaxAge, in.Intention, in.Discoverable, in.ShowCommunities)
	if err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) discovery(w http.ResponseWriter, r *http.Request) error {
	return a.items(w, r, `SELECT `+datingJSON+datingFrom+` WHERE `+datingVisible+` AND `+reciprocal+` AND NOT EXISTS(SELECT 1 FROM dating_actions WHERE actor_id=$1 AND target_id=u.id) AND NOT EXISTS(SELECT 1 FROM matches m WHERE `+pairMatch+`) ORDER BY (d.intention=me.intention) DESC,(SELECT count(*) FROM unnest(cp.interests) i WHERE i=ANY((SELECT p.interests FROM community_profiles p WHERE p.user_id=$1)::text[])) DESC,u.created_at DESC,u.id LIMIT 20`, who(r).ID)
}
func (a *App) datingProfile(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	return a.object(w, r, `SELECT `+datingJSON+datingFrom+` WHERE u.id=$2 AND `+datingVisible, who(r).ID, r.PathValue("id"))
}

// Sorted row locks serialize actions with profile changes and lifecycle transitions.
func lockPair(r *http.Request, tx pgx.Tx, other string) error {
	rows, err := tx.Query(r.Context(), `SELECT id FROM users WHERE id IN ($1,$2) ORDER BY id FOR UPDATE`, who(r).ID, other)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
	}
	return rows.Err()
}
func (a *App) datingAction(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		TargetID string `json:"target_id"`
		Action   string `json:"action"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !validID(in.TargetID) || in.TargetID == who(r).ID || (in.Action != "like" && in.Action != "pass") {
		return bad("Choose a person and an action.")
	}
	if err := a.limit(r, "dating:"+who(r).ID, 100, 24*time.Hour); err != nil {
		return err
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if err = lockPair(r, tx, in.TargetID); err != nil {
		return err
	}
	var allowed bool
	err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 `+datingFrom+` WHERE u.id=$2 AND `+datingVisible+`)`, who(r).ID, in.TargetID).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return missing
	}
	var existing string
	err = tx.QueryRow(r.Context(), `SELECT action FROM dating_actions WHERE actor_id=$1 AND target_id=$2`, who(r).ID, in.TargetID).Scan(&existing)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if err == nil && existing != in.Action {
		return bad("This decision has already been recorded.")
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO dating_actions(actor_id,target_id,action) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, who(r).ID, in.TargetID, in.Action)
	if err != nil {
		return err
	}
	var matchID *string
	if in.Action == "like" {
		var mutual bool
		if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM dating_actions WHERE actor_id=$2 AND target_id=$1 AND action='like')`, who(r).ID, in.TargetID).Scan(&mutual); err != nil {
			return err
		}
		if mutual {
			var id string
			err = tx.QueryRow(r.Context(), `INSERT INTO matches(user_low,user_high) VALUES(LEAST($1::uuid,$2::uuid),GREATEST($1::uuid,$2::uuid)) ON CONFLICT(user_low,user_high) DO UPDATE SET user_low=excluded.user_low WHERE matches.status='active' RETURNING id`, who(r).ID, in.TargetID).Scan(&id)
			if err != nil {
				return err
			}
			matchID = &id
			_, err = tx.Exec(r.Context(), `INSERT INTO notifications(user_id,actor_id,kind,match_id,dedupe_key) SELECT u.id,CASE WHEN u.id=$1 THEN $2::uuid ELSE $1::uuid END,'match',$3::uuid,'match:'||($3::uuid)::text||':'||u.id::text FROM users u WHERE u.id IN($1,$2) AND COALESCE((SELECT dating FROM notification_preferences WHERE user_id=u.id),true) ON CONFLICT DO NOTHING`, who(r).ID, in.TargetID, id)
			if err != nil {
				return err
			}
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	write(w, 200, map[string]any{"match_id": matchID})
	return nil
}

const matchAccess = `(m.user_low=$1 OR m.user_high=$1) AND u.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=u.id) OR (b.target_id=$1 AND b.actor_id=u.id))`
const matchFrom = ` FROM matches m JOIN users u ON u.id=CASE WHEN m.user_low=$1 THEN m.user_high ELSE m.user_low END JOIN community_profiles p ON p.user_id=u.id `

func (a *App) matches(w http.ResponseWriter, r *http.Request) error {
	t, id, err := cursor(r)
	if err != nil {
		return err
	}
	return a.page(w, r, `SELECT jsonb_build_object('id',m.id,'user_id',u.id,'display_name',p.display_name,'status',m.status,'created_at',m.created_at,'last_message',(SELECT left(ms.body,200) FROM messages ms WHERE ms.match_id=m.id ORDER BY ms.sequence DESC LIMIT 1),'unread',(SELECT count(*) FROM messages ms WHERE ms.match_id=m.id AND ms.sender_id<>$1 AND ms.sequence>COALESCE((SELECT read_sequence FROM conversation_states cs WHERE cs.match_id=m.id AND cs.user_id=$1),0)))`+matchFrom+` WHERE `+matchAccess+` AND NOT EXISTS(SELECT 1 FROM conversation_states cs WHERE cs.match_id=m.id AND cs.user_id=$1 AND cs.hidden) AND (m.created_at,m.id)<($2::timestamptz,$3::uuid) ORDER BY m.created_at DESC,m.id DESC LIMIT 31`, who(r).ID, t, id)
}
func (a *App) unmatch(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var other string
	err = tx.QueryRow(r.Context(), `SELECT u.id`+matchFrom+` WHERE m.id=$2 AND `+matchAccess, who(r).ID, r.PathValue("id")).Scan(&other)
	if err != nil {
		return err
	}
	if err = lockPair(r, tx, other); err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `UPDATE matches SET status='ended',ended_at=COALESCE(ended_at,now()) WHERE id=$1`, r.PathValue("id"))
	if err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
