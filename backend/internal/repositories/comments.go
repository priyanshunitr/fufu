package repositories

import (
	"context"

	"fufu/backend/internal/models"
)

func Comments(ctx context.Context, db DBTX, userID, postID, before, beforeID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',co.id,'post_id',co.post_id,'parent_id',co.parent_id,'parent_preview',(SELECT jsonb_build_object('author_name',pp.display_name,'body',left(parent.body,120)) FROM comments parent JOIN users pu ON pu.id=parent.author_id AND pu.status='active' JOIN community_profiles pp ON pp.user_id=parent.author_id WHERE parent.id=co.parent_id AND parent.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=parent.author_id) OR (b.target_id=$1 AND b.actor_id=parent.author_id))),'author_id',CASE WHEN co.status='active' THEN co.author_id END,'author_name',CASE WHEN co.status='active' THEN cp.display_name ELSE 'Removed comment' END,'body',CASE WHEN co.status='active' THEN co.body ELSE '' END,'status',co.status,'created_at',co.created_at,'updated_at',co.updated_at,'is_owner',co.author_id=$1) FROM comments co LEFT JOIN community_profiles cp ON cp.user_id=co.author_id LEFT JOIN users u ON u.id=co.author_id WHERE co.post_id=$2 AND (co.author_id IS NULL OR u.status='active') AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id)) AND (co.created_at,co.id)<($3::timestamptz,$4::uuid) ORDER BY co.created_at DESC,co.id DESC LIMIT 31`
	return page(ctx, db, query, userID, postID, before, beforeID)
}

func OwnComments(ctx context.Context, db DBTX, userID, before, beforeID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',co.id,'post_id',co.post_id,'body',co.body,'created_at',co.created_at) FROM comments co WHERE co.author_id=$1 AND co.status='active' AND (co.created_at,co.id)<($2::timestamptz,$3::uuid) ORDER BY co.created_at DESC,co.id DESC LIMIT 31`
	return page(ctx, db, query, userID, before, beforeID)
}

func ParentAuthor(ctx context.Context, db DBTX, userID, parentID, postID string) (string, error) {
	const query = `SELECT author_id FROM comments co WHERE id=$2 AND post_id=$3 AND parent_id IS NULL AND status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id))`
	return one[string](db.QueryRow(ctx, query, userID, parentID, postID))
}

func PostAuthor(ctx context.Context, db DBTX, postID string) (string, error) {
	const query = `SELECT author_id FROM posts WHERE id=$1`
	return one[string](db.QueryRow(ctx, query, postID))
}

func InsertComment(ctx context.Context, db DBTX, postID, authorID, parentID, body, clientID string) (string, error) {
	const query = `INSERT INTO comments(post_id,author_id,parent_id,body,client_id) VALUES($1,$2,NULLIF($3,'')::uuid,$4,$5) ON CONFLICT(author_id,client_id) DO UPDATE SET client_id=excluded.client_id WHERE comments.post_id=excluded.post_id AND comments.parent_id IS NOT DISTINCT FROM excluded.parent_id AND comments.body=excluded.body RETURNING id`
	return one[string](db.QueryRow(ctx, query, postID, authorID, parentID, body, clientID))
}

func NotifyReply(ctx context.Context, db DBTX, recipient, actorID, postID, commentID string) error {
	const query = `INSERT INTO notifications(user_id,actor_id,kind,post_id,comment_id,dedupe_key) SELECT $1,$2,'reply',$3,$4,'reply:'||($4::uuid)::text FROM users u WHERE u.id=$1 AND u.status='active' AND COALESCE((SELECT community FROM notification_preferences WHERE user_id=$1),true) AND EXISTS(SELECT 1 FROM posts p JOIN community_memberships cm ON cm.community_id=p.community_id WHERE p.id=$3 AND cm.user_id=$1) AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=$2) OR (b.target_id=$1 AND b.actor_id=$2)) ON CONFLICT(dedupe_key) DO NOTHING`
	_, err := db.Exec(ctx, query, recipient, actorID, postID, commentID)
	return err
}

func EditComment(ctx context.Context, db DBTX, commentID, authorID, body string) (int64, error) {
	const query = `UPDATE comments SET body=$3,updated_at=now() WHERE id=$1 AND author_id=$2 AND status='active' AND EXISTS(SELECT 1 FROM posts p JOIN communities c ON c.id=p.community_id WHERE p.id=comments.post_id AND p.status='active' AND c.status='active')`
	result, err := db.Exec(ctx, query, commentID, authorID, body)
	return result.RowsAffected(), err
}

func DeleteComment(ctx context.Context, db DBTX, commentID, authorID string) (int64, error) {
	const query = `UPDATE comments SET body='',status='deleted',updated_at=now() WHERE id=$1 AND author_id=$2`
	result, err := db.Exec(ctx, query, commentID, authorID)
	return result.RowsAffected(), err
}

func Notifications(ctx context.Context, db DBTX, userID, before, beforeID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',n.id,'kind',n.kind,'post_id',n.post_id,'match_id',n.match_id,'read',n.read_at IS NOT NULL,'created_at',n.created_at) FROM notifications n WHERE n.user_id=$1 AND (n.match_id IS NULL OR EXISTS(SELECT 1 FROM matches m WHERE m.id=n.match_id AND m.status='active')) AND (n.created_at,n.id)<($2::timestamptz,$3::uuid) AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=n.actor_id) OR (b.target_id=$1 AND b.actor_id=n.actor_id)) AND (n.actor_id IS NULL OR EXISTS(SELECT 1 FROM users u WHERE u.id=n.actor_id AND u.status='active')) AND (n.post_id IS NULL OR EXISTS(SELECT 1 FROM posts p JOIN community_memberships cm ON cm.community_id=p.community_id WHERE p.id=n.post_id AND p.status='active' AND cm.user_id=$1 AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=p.author_id) OR (b.target_id=$1 AND b.actor_id=p.author_id)))) AND (n.comment_id IS NULL OR EXISTS(SELECT 1 FROM comments co WHERE co.id=n.comment_id AND co.status='active')) ORDER BY n.created_at DESC,n.id DESC LIMIT 31`
	return page(ctx, db, query, userID, before, beforeID)
}

func ReadNotification(ctx context.Context, db DBTX, notificationID, userID string) error {
	const query = `UPDATE notifications SET read_at=COALESCE(read_at,now()) WHERE id=$1 AND user_id=$2`
	_, err := db.Exec(ctx, query, notificationID, userID)
	return err
}
