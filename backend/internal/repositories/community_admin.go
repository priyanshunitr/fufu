package repositories

import (
	"context"
)

const reportScope = `($2::text<>'member' OR EXISTS(SELECT 1 FROM community_memberships cm WHERE cm.user_id=$1 AND cm.role='moderator' AND cm.community_id=COALESCE((SELECT community_id FROM posts WHERE id=r.post_id),(SELECT p.community_id FROM comments co JOIN posts p ON p.id=co.post_id WHERE co.id=r.comment_id))))`

func IsCommunityModerator(ctx context.Context, db DBTX, userID string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM community_memberships WHERE user_id=$1 AND role='moderator')`
	return one[bool](db.QueryRow(ctx, query, userID))
}

func CreateCommunity(ctx context.Context, db DBTX, slug, name, description, rules string) (string, error) {
	const query = `INSERT INTO communities(slug,name,description,rules,icon) VALUES($1,$2,$3,$4,'people-outline') RETURNING id`
	return one[string](db.QueryRow(ctx, query, slug, name, description, rules))
}

func LogCommunityCreation(ctx context.Context, db DBTX, actorID, note string) error {
	const query = `INSERT INTO moderation_actions(actor_id,action,note) VALUES($1,'community-created',$2)`
	_, err := db.Exec(ctx, query, actorID, note)
	return err
}

func EditCommunity(ctx context.Context, db DBTX, communityID, name, description, rules, status string) (int64, error) {
	const query = `UPDATE communities SET name=$2,description=$3,rules=$4,status=$5 WHERE id=$1`
	result, err := db.Exec(ctx, query, communityID, name, description, rules, status)
	return result.RowsAffected(), err
}

func LogCommunityEdit(ctx context.Context, db DBTX, actorID, note string) error {
	const query = `INSERT INTO moderation_actions(actor_id,action,note) VALUES($1,'community-update',$2)`
	_, err := db.Exec(ctx, query, actorID, note)
	return err
}
