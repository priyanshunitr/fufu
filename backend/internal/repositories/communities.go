package repositories

import (
	"context"
	"encoding/json"

	"fufu/backend/internal/models"
)

const unblocked = `NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=p.author_id) OR (b.target_id=$1 AND b.actor_id=p.author_id))`
const memberOfPost = `EXISTS(SELECT 1 FROM community_memberships cm WHERE cm.community_id=p.community_id AND cm.user_id=$1)`
const postJSON = `jsonb_build_object('id',p.id,'community_id',p.community_id,'community_name',c.name,'author_id',p.author_id,'author_name',cp.display_name,'title',p.title,'body',p.body,'created_at',p.created_at,'updated_at',p.updated_at,'is_owner',p.author_id=$1,'reacted',EXISTS(SELECT 1 FROM post_reactions pr WHERE pr.post_id=p.id AND pr.user_id=$1),'reaction_count',(SELECT count(*) FROM post_reactions pr WHERE pr.post_id=p.id),'comment_count',(SELECT count(*) FROM comments co JOIN users cu ON cu.id=co.author_id AND cu.status='active' WHERE co.post_id=p.id AND co.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id))))`
const postFrom = ` FROM posts p JOIN communities c ON c.id=p.community_id JOIN users u ON u.id=p.author_id AND u.status='active' JOIN community_profiles cp ON cp.user_id=p.author_id `
const visiblePost = `p.status='active' AND ` + memberOfPost + ` AND ` + unblocked
const communityJSON = `jsonb_build_object('id',c.id,'slug',c.slug,'name',c.name,'description',c.description,'icon',c.icon,'rules',c.rules,'status',c.status,'joined',EXISTS(SELECT 1 FROM community_memberships m WHERE m.community_id=c.id AND m.user_id=$1),'member_count',(SELECT count(*) FROM community_memberships m JOIN users u ON u.id=m.user_id AND u.status='active' WHERE m.community_id=c.id))`

func Communities(ctx context.Context, db DBTX, userID, role string) (*models.Page, error) {
	const query = `SELECT ` + communityJSON + ` FROM communities c WHERE c.status='active' OR $2::text='admin' OR EXISTS(SELECT 1 FROM community_memberships m WHERE m.community_id=c.id AND m.user_id=$1) ORDER BY c.name LIMIT 100`
	return list(ctx, db, query, userID, role)
}

func Community(ctx context.Context, db DBTX, userID, communityID string) (json.RawMessage, error) {
	const query = `SELECT ` + communityJSON + ` FROM communities c WHERE c.id=$2`
	return one[json.RawMessage](db.QueryRow(ctx, query, userID, communityID))
}

func CommunityStatus(ctx context.Context, db DBTX, communityID string) (string, error) {
	const query = `SELECT status FROM communities WHERE id=$1`
	return one[string](db.QueryRow(ctx, query, communityID))
}

func JoinCommunity(ctx context.Context, db DBTX, communityID, userID string) error {
	const query = `INSERT INTO community_memberships(community_id,user_id) SELECT id,$2 FROM communities WHERE id=$1 AND status='active' ON CONFLICT DO NOTHING`
	_, err := db.Exec(ctx, query, communityID, userID)
	return err
}

func LeaveCommunity(ctx context.Context, db DBTX, communityID, userID string) error {
	const query = `DELETE FROM community_memberships WHERE community_id=$1 AND user_id=$2`
	_, err := db.Exec(ctx, query, communityID, userID)
	return err
}

func MembershipStatus(ctx context.Context, db DBTX, communityID, userID string) (string, error) {
	const query = `SELECT c.status FROM communities c JOIN community_memberships m ON m.community_id=c.id WHERE c.id=$1 AND m.user_id=$2`
	return one[string](db.QueryRow(ctx, query, communityID, userID))
}

func Feed(ctx context.Context, db DBTX, userID, before, beforeID, communityID string) (*models.Page, error) {
	const query = `SELECT ` + postJSON + postFrom + ` WHERE ` + visiblePost + ` AND (p.created_at,p.id)<($2::timestamptz,$3::uuid) AND ($4='' OR p.community_id=NULLIF($4,'')::uuid) ORDER BY p.created_at DESC,p.id DESC LIMIT 31`
	return page(ctx, db, query, userID, before, beforeID, communityID)
}

func Post(ctx context.Context, db DBTX, userID, postID string) (json.RawMessage, error) {
	const query = `SELECT ` + postJSON + postFrom + ` WHERE p.id=$2 AND ` + visiblePost
	return one[json.RawMessage](db.QueryRow(ctx, query, userID, postID))
}

func OwnPosts(ctx context.Context, db DBTX, userID, before, beforeID string) (*models.Page, error) {
	const query = `SELECT ` + postJSON + postFrom + ` WHERE p.author_id=$1 AND p.status='active' AND (p.created_at,p.id)<($2::timestamptz,$3::uuid) ORDER BY p.created_at DESC,p.id DESC LIMIT 31`
	return page(ctx, db, query, userID, before, beforeID)
}

func InsertPost(ctx context.Context, db DBTX, communityID, userID, title, body, clientID string) (string, error) {
	const query = `INSERT INTO posts(community_id,author_id,title,body,client_id) SELECT c.id,$2,$3,$4,$5 FROM communities c JOIN community_memberships m ON m.community_id=c.id AND m.user_id=$2 WHERE c.id=$1 AND c.status='active' ON CONFLICT(author_id,client_id) DO UPDATE SET client_id=excluded.client_id WHERE posts.community_id=excluded.community_id AND posts.body=excluded.body AND posts.title=excluded.title RETURNING id`
	return one[string](db.QueryRow(ctx, query, communityID, userID, title, body, clientID))
}

func EditPost(ctx context.Context, db DBTX, postID, userID, title, body string) (int64, error) {
	const query = `UPDATE posts SET title=$3,body=$4,updated_at=now() WHERE id=$1 AND author_id=$2 AND status='active' AND EXISTS(SELECT 1 FROM communities c WHERE c.id=posts.community_id AND c.status='active')`
	result, err := db.Exec(ctx, query, postID, userID, title, body)
	return result.RowsAffected(), err
}

func DeletePost(ctx context.Context, db DBTX, postID, userID string) (int64, error) {
	const query = `UPDATE posts SET status='deleted',title='',body='',updated_at=now() WHERE id=$1 AND author_id=$2`
	result, err := db.Exec(ctx, query, postID, userID)
	return result.RowsAffected(), err
}

func VisiblePostStatus(ctx context.Context, db DBTX, userID, postID string) (string, error) {
	const query = `SELECT c.status ` + postFrom + ` WHERE p.id=$2 AND ` + visiblePost
	return one[string](db.QueryRow(ctx, query, userID, postID))
}

func AddReaction(ctx context.Context, db DBTX, postID, userID string) error {
	const query = `INSERT INTO post_reactions(post_id,user_id) VALUES($1,$2) ON CONFLICT DO NOTHING`
	_, err := db.Exec(ctx, query, postID, userID)
	return err
}

func RemoveReaction(ctx context.Context, db DBTX, postID, userID string) error {
	const query = `DELETE FROM post_reactions WHERE post_id=$1 AND user_id=$2`
	_, err := db.Exec(ctx, query, postID, userID)
	return err
}
