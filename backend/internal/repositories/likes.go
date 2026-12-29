package repositories

import (
	"context"

	"fufu/backend/internal/models"
)

func Likes(ctx context.Context, db DBTX, userID, filter, before, beforeID string) (*models.Page, error) {
	// The profile ID is the stable tiebreaker for each person's single like.
	join := ` JOIN dating_actions a ON a.actor_id=$1 AND a.target_id=u.id `
	status := ` AND (m.id IS NULL OR NOT m.mutual) `
	if filter == "received" {
		join = ` JOIN dating_actions a ON a.actor_id=u.id AND a.target_id=$1 `
		status += ` AND NOT EXISTS (SELECT 1 FROM dating_actions mine WHERE mine.actor_id=$1 AND mine.target_id=u.id AND mine.action='pass') `
	} else if filter == "matches" {
		status = ` AND m.mutual AND m.status='active' `
	}
	query := `SELECT jsonb_build_object(
		'id',u.id,'display_name',cp.display_name,'age',date_part('year',age(u.birth_date)),
		'photo_id',(SELECT id FROM media WHERE owner_id=u.id ORDER BY created_at LIMIT 1),
		'created_at',a.created_at,'conversation_id',m.id)` + datingFrom + join +
		` LEFT JOIN matches m ON ` + pairMatch +
		` WHERE a.action='like' AND ` + datingVisible + status +
		` AND (a.created_at,u.id)<($2::timestamptz,$3::uuid) ORDER BY a.created_at DESC,u.id DESC LIMIT 31`
	return page(ctx, db, query, userID, before, beforeID)
}

func UndoLike(ctx context.Context, db DBTX, userID, target string) error {
	// A sent introduction or match must be ended explicitly. Deleting and
	// re-liking must never let someone send a second unanswered introduction.
	const query = `DELETE FROM dating_actions WHERE actor_id=$1 AND target_id=$2 AND action='like'
		AND NOT EXISTS(SELECT FROM matches WHERE user_low=least($1::uuid,$2::uuid) AND user_high=greatest($1::uuid,$2::uuid))
		RETURNING target_id`
	_, err := one[string](db.QueryRow(ctx, query, userID, target))
	return err
}

// The caller holds the pair locks. Only create a thread along with its first
// message, and reuse that thread for retries or a concurrent mutual like.
func Introduction(ctx context.Context, db DBTX, userID, target string) (string, error) {
	const query = `INSERT INTO matches(user_low,user_high,mutual)
		SELECT least($1::uuid,$2::uuid),greatest($1::uuid,$2::uuid),false` + datingFrom +
		` WHERE u.id=$2 AND ` + datingVisible + `
		AND EXISTS(SELECT FROM dating_actions WHERE actor_id=$1 AND target_id=$2 AND action='like')
		AND NOT EXISTS(SELECT FROM dating_actions WHERE actor_id=$2 AND target_id=$1 AND action='pass')
		ON CONFLICT(user_low,user_high) DO UPDATE SET user_low=excluded.user_low WHERE matches.status='active' RETURNING id`
	return one[string](db.QueryRow(ctx, query, userID, target))
}
