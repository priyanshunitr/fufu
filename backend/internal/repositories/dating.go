package repositories

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"fufu/backend/internal/models"
)

const datingFrom = ` FROM dating_profiles d JOIN users u ON u.id=d.user_id JOIN community_profiles cp ON cp.user_id=u.id JOIN dating_profiles me ON me.user_id=$1 JOIN users mu ON mu.id=me.user_id `
const datingUnblocked = `NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=u.id) OR (b.target_id=$1 AND b.actor_id=u.id))`
const reciprocal = `d.discoverable AND me.discoverable AND d.gender=ANY(me.interested_in) AND me.gender=ANY(d.interested_in) AND date_part('year',age(u.birth_date)) BETWEEN me.min_age AND me.max_age AND date_part('year',age(mu.birth_date)) BETWEEN d.min_age AND d.max_age AND EXISTS(SELECT 1 FROM media WHERE owner_id=u.id) AND EXISTS(SELECT 1 FROM media WHERE owner_id=$1)`
const pairMatch = `m.user_low=LEAST($1::uuid,u.id) AND m.user_high=GREATEST($1::uuid,u.id)`
const datingVisible = `u.id<>$1 AND u.status='active' AND mu.status='active' AND ` + datingUnblocked + ` AND (EXISTS(SELECT 1 FROM matches m WHERE ` + pairMatch + ` AND m.status='active' AND m.mutual) OR (` + reciprocal + ` AND NOT EXISTS(SELECT 1 FROM matches m WHERE ` + pairMatch + ` AND m.status='ended')))`
const datingJSON = `jsonb_build_object('id',u.id,'display_name',cp.display_name,'age',date_part('year',age(u.birth_date)),'bio',d.bio,'prompt',d.prompt,'intention',d.intention,'interests',cp.interests,'shared_interests',ARRAY(SELECT unnest(cp.interests) INTERSECT SELECT unnest(p.interests) FROM community_profiles p WHERE p.user_id=$1),'shared_communities',CASE WHEN d.show_communities AND me.show_communities THEN ARRAY(SELECT c.name FROM community_memberships a JOIN community_memberships b ON a.community_id=b.community_id JOIN communities c ON c.id=a.community_id WHERE a.user_id=$1 AND b.user_id=u.id AND c.status='active') ELSE ARRAY[]::text[] END,'photos',ARRAY(SELECT id FROM media WHERE owner_id=u.id ORDER BY created_at))`
const matchAccess = `(m.user_low=$1 OR m.user_high=$1) AND u.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=u.id) OR (b.target_id=$1 AND b.actor_id=u.id))`
const matchFrom = ` FROM matches m JOIN users u ON u.id=CASE WHEN m.user_low=$1 THEN m.user_high ELSE m.user_low END JOIN community_profiles p ON p.user_id=u.id `

// Sorted row locks serialize actions with profile changes and lifecycle transitions.
func LockPair(ctx context.Context, tx pgx.Tx, userID, other string) error {
	rows, err := tx.Query(ctx, `SELECT id FROM users WHERE id IN ($1,$2) ORDER BY id FOR UPDATE`, userID, other)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
	}
	return rows.Err()
}

func PauseDiscovery(ctx context.Context, db DBTX, userID string) error {
	const query = `UPDATE dating_profiles SET discoverable=false,updated_at=now() WHERE user_id=$1`
	_, err := db.Exec(ctx, query, userID)
	return err
}

func ResetPasses(ctx context.Context, db DBTX, userID string) error {
	const query = `DELETE FROM dating_actions WHERE actor_id=$1 AND action='pass'`
	_, err := db.Exec(ctx, query, userID)
	return err
}

func DatingSettings(ctx context.Context, db DBTX, userID string) (json.RawMessage, error) {
	const query = `SELECT COALESCE((SELECT to_jsonb(d)-'user_id'-'updated_at' FROM dating_profiles d WHERE user_id=$1),'null'::jsonb)`
	return one[json.RawMessage](db.QueryRow(ctx, query, userID))
}

func LockUser(ctx context.Context, db DBTX, userID string) (string, error) {
	const query = `SELECT id FROM users WHERE id=$1 FOR UPDATE`
	return one[string](db.QueryRow(ctx, query, userID))
}

func HasPhoto(ctx context.Context, db DBTX, userID string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM media WHERE owner_id=$1)`
	return one[bool](db.QueryRow(ctx, query, userID))
}

func SaveDatingSettings(ctx context.Context, db DBTX, userID, bio, prompt, gender string, interestedIn []string, minAge, maxAge int, intention string, discoverable, showCommunities bool) error {
	const query = `INSERT INTO dating_profiles(user_id,bio,prompt,gender,interested_in,min_age,max_age,intention,discoverable,show_communities) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT(user_id) DO UPDATE SET bio=excluded.bio,prompt=excluded.prompt,gender=excluded.gender,interested_in=excluded.interested_in,min_age=excluded.min_age,max_age=excluded.max_age,intention=excluded.intention,discoverable=excluded.discoverable,show_communities=excluded.show_communities,updated_at=now()`
	_, err := db.Exec(ctx, query, userID, bio, prompt, gender, interestedIn, minAge, maxAge, intention, discoverable, showCommunities)
	return err
}

func Discovery(ctx context.Context, db DBTX, userID, after string) (*models.Page, error) {
	// Use the last card's ID to reconstruct the ranking without exposing account
	// timestamps. The sort boundary still works after a like or pass removes it.
	const rank = `ROW(d.intention<>me.intention,
		-(SELECT count(*) FROM unnest(cp.interests) i WHERE i=ANY((SELECT p.interests FROM community_profiles p WHERE p.user_id=$1)::text[])),
		-extract(epoch FROM u.created_at), u.id)`
	const query = `WITH boundary AS (SELECT ` + rank + ` AS position` + datingFrom + `
		WHERE u.id=NULLIF($2,'')::uuid AND ` + datingVisible + `)
		SELECT ` + datingJSON + datingFrom + ` LEFT JOIN boundary ON true
		WHERE ` + datingVisible + ` AND ` + reciprocal + `
		AND NOT EXISTS(SELECT 1 FROM dating_actions WHERE actor_id=$1 AND target_id=u.id)
		AND NOT EXISTS(SELECT 1 FROM matches m WHERE ` + pairMatch + `)
		AND (boundary.position IS NULL OR ` + rank + ` > boundary.position)
		ORDER BY ` + rank + ` LIMIT 21`
	result, err := list(ctx, db, query, userID, after)
	if err != nil {
		return nil, err
	}
	if len(result.Items) > 20 {
		result.Items = result.Items[:20]
		var last struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(result.Items[19], &last); err != nil {
			return nil, err
		}
		result.NextCursor = &last.ID
	}
	return result, nil
}

func DatingProfile(ctx context.Context, db DBTX, userID, targetID string) (json.RawMessage, error) {
	// Only expose the viewer's own outstanding decision. An introduction or
	// match already has a conversation and must not show another starter.
	const query = `SELECT ` + datingJSON + ` || jsonb_build_object('pending_like',
		EXISTS(SELECT FROM dating_actions WHERE actor_id=$1 AND target_id=u.id AND action='like')
		AND NOT EXISTS(SELECT FROM matches m WHERE ` + pairMatch + `))` +
		datingFrom + ` WHERE u.id=$2 AND ` + datingVisible
	return one[json.RawMessage](db.QueryRow(ctx, query, userID, targetID))
}

func DatingVisible(ctx context.Context, db DBTX, userID, targetID string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 ` + datingFrom + ` WHERE u.id=$2 AND ` + datingVisible + `)`
	return one[bool](db.QueryRow(ctx, query, userID, targetID))
}

func PreviousAction(ctx context.Context, db DBTX, userID, targetID string) (string, error) {
	const query = `SELECT action FROM dating_actions WHERE actor_id=$1 AND target_id=$2`
	return one[string](db.QueryRow(ctx, query, userID, targetID))
}

func RecordAction(ctx context.Context, db DBTX, userID, targetID, action string) error {
	const query = `INSERT INTO dating_actions(actor_id,target_id,action) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`
	_, err := db.Exec(ctx, query, userID, targetID, action)
	return err
}

func ReciprocalLike(ctx context.Context, db DBTX, userID, targetID string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM dating_actions WHERE actor_id=$2 AND target_id=$1 AND action='like')`
	return one[bool](db.QueryRow(ctx, query, userID, targetID))
}

func CreateMatch(ctx context.Context, db DBTX, userID, targetID string) (string, error) {
	const query = `INSERT INTO matches(user_low,user_high) VALUES(LEAST($1::uuid,$2::uuid),GREATEST($1::uuid,$2::uuid)) ON CONFLICT(user_low,user_high) DO UPDATE SET mutual=true WHERE matches.status='active' RETURNING id`
	return one[string](db.QueryRow(ctx, query, userID, targetID))
}

func NotifyMatch(ctx context.Context, db DBTX, userID, targetID, matchID string) error {
	const query = `INSERT INTO notifications(user_id,actor_id,kind,match_id,dedupe_key) SELECT u.id,CASE WHEN u.id=$1 THEN $2::uuid ELSE $1::uuid END,'match',$3::uuid,'match:'||($3::uuid)::text||':'||u.id::text FROM users u WHERE u.id IN($1,$2) AND COALESCE((SELECT dating FROM notification_preferences WHERE user_id=u.id),true) ON CONFLICT DO NOTHING`
	_, err := db.Exec(ctx, query, userID, targetID, matchID)
	return err
}

func Matches(ctx context.Context, db DBTX, userID, before, beforeID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',m.id,'user_id',u.id,'display_name',p.display_name,'status',m.status,'mutual',m.mutual,'phase',` + conversationPhase + `,'created_at',m.created_at,'last_message',(SELECT left(ms.body,200) FROM messages ms WHERE ms.match_id=m.id ORDER BY ms.sequence DESC LIMIT 1),'unread',(SELECT count(*) FROM messages ms WHERE ms.match_id=m.id AND ms.sender_id<>$1 AND ms.sequence>COALESCE((SELECT read_sequence FROM conversation_states cs WHERE cs.match_id=m.id AND cs.user_id=$1),0)))` + matchFrom + ` WHERE ` + matchAccess + ` AND NOT EXISTS(SELECT 1 FROM conversation_states cs WHERE cs.match_id=m.id AND cs.user_id=$1 AND cs.hidden) AND (m.created_at,m.id)<($2::timestamptz,$3::uuid) ORDER BY m.created_at DESC,m.id DESC LIMIT 31`
	return page(ctx, db, query, userID, before, beforeID)
}

func EndMatch(ctx context.Context, db DBTX, matchID string) error {
	const query = `UPDATE matches SET status='ended',ended_at=COALESCE(ended_at,now()) WHERE id=$1`
	_, err := db.Exec(ctx, query, matchID)
	return err
}
