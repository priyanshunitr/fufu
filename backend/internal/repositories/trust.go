package repositories

import (
	"context"

	"fufu/backend/internal/models"
)

func Blocks(ctx context.Context, db DBTX, userID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',b.target_id,'display_name',p.display_name) FROM blocks b JOIN community_profiles p ON p.user_id=b.target_id WHERE b.actor_id=$1 ORDER BY b.created_at DESC LIMIT 100`
	return list(ctx, db, query, userID)
}

func Reports(ctx context.Context, db DBTX, userID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',id,'category',category,'status',status,'created_at',created_at) FROM reports WHERE reporter_id=$1 ORDER BY created_at DESC LIMIT 100`
	return list(ctx, db, query, userID)
}

func Block(ctx context.Context, db DBTX, userID, targetID string) error {
	const query = `INSERT INTO blocks(actor_id,target_id) SELECT $1,id FROM users WHERE id=$2 ON CONFLICT DO NOTHING`
	_, err := db.Exec(ctx, query, userID, targetID)
	return err
}

func EndBlockedMatches(ctx context.Context, db DBTX, userID, targetID string) error {
	const query = `UPDATE matches SET status='ended',ended_at=COALESCE(ended_at,now()) WHERE user_low=LEAST($1::uuid,$2::uuid) AND user_high=GREATEST($1::uuid,$2::uuid)`
	_, err := db.Exec(ctx, query, userID, targetID)
	return err
}

func Unblock(ctx context.Context, db DBTX, userID, targetID string) error {
	const query = `DELETE FROM blocks WHERE actor_id=$1 AND target_id=$2`
	_, err := db.Exec(ctx, query, userID, targetID)
	return err
}

func CommunityEvidence(ctx context.Context, db DBTX, userID string) ([]byte, error) {
	const query = `SELECT jsonb_build_object('display_name',display_name,'body',bio) FROM community_profiles WHERE user_id=$1`
	return one[[]byte](db.QueryRow(ctx, query, userID))
}

func DatingEvidence(ctx context.Context, db DBTX, userID string) ([]byte, error) {
	const query = `SELECT jsonb_build_object('display_name',cp.display_name,'body',d.bio,'prompt',d.prompt,'intention',d.intention) FROM dating_profiles d JOIN community_profiles cp ON cp.user_id=d.user_id WHERE d.user_id=$1`
	return one[[]byte](db.QueryRow(ctx, query, userID))
}

func MessageEvidence(ctx context.Context, db DBTX, messageID string) (string, string, []byte, error) {
	const query = `SELECT match_id,sender_id,jsonb_build_object('body',body) FROM messages WHERE id=$1`
	var matchID string
	var authorID string
	var evidence []byte
	err := db.QueryRow(ctx, query, messageID).Scan(&matchID, &authorID, &evidence)
	return matchID, authorID, evidence, err
}

func PostEvidence(ctx context.Context, db DBTX, postID string) (string, []byte, error) {
	const query = `SELECT author_id,jsonb_build_object('title',title,'body',body) FROM posts WHERE id=$1`
	var authorID string
	var evidence []byte
	err := db.QueryRow(ctx, query, postID).Scan(&authorID, &evidence)
	return authorID, evidence, err
}

func CommentEvidence(ctx context.Context, db DBTX, userID, commentID string) (string, string, []byte, error) {
	const query = `SELECT co.post_id,co.author_id,jsonb_build_object('body',co.body) FROM comments co WHERE co.id=$2 AND co.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id))`
	var postID string
	var authorID string
	var evidence []byte
	err := db.QueryRow(ctx, query, userID, commentID).Scan(&postID, &authorID, &evidence)
	return postID, authorID, evidence, err
}

func CreateReport(ctx context.Context, db DBTX, reporterID, targetID, category, details, postID, commentID string, evidence []byte, messageID string) (string, error) {
	const query = `INSERT INTO reports(reporter_id,target_user_id,category,details,post_id,comment_id,evidence,message_id) SELECT $1,id,$3,$4,NULLIF($5,'')::uuid,NULLIF($6,'')::uuid,$7::jsonb,NULLIF($8,'')::uuid FROM users WHERE id=$2 RETURNING id`
	return one[string](db.QueryRow(ctx, query, reporterID, targetID, category, details, postID, commentID, evidence, messageID))
}

func AuthenticatorSecret(ctx context.Context, db DBTX, userID string) ([]byte, error) {
	const query = `SELECT admin_totp FROM users WHERE id=$1`
	return one[[]byte](db.QueryRow(ctx, query, userID))
}

func RecordAuthenticatorStep(ctx context.Context, db DBTX, userID string, step int64) (int64, error) {
	const query = `INSERT INTO admin_totp_steps(user_id,step) VALUES($1,$2) ON CONFLICT DO NOTHING`
	result, err := db.Exec(ctx, query, userID, step)
	return result.RowsAffected(), err
}

func ElevateSession(ctx context.Context, db DBTX, sessionID string) error {
	const query = `UPDATE sessions SET admin_until=now()+INTERVAL '10 minutes' WHERE id=$1`
	_, err := db.Exec(ctx, query, sessionID)
	return err
}

func AdminReports(ctx context.Context, db DBTX, userID, role string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',r.id,'target_user_id',target_user_id,'post_id',post_id,'comment_id',comment_id,'message_id',message_id,'evidence',evidence,'category',category,'details',details,'status',status,'assigned_to',assigned_to,'created_at',created_at) FROM reports r WHERE ` + reportScope + ` ORDER BY (status='open') DESC,created_at DESC LIMIT 100`
	return list(ctx, db, query, userID, role)
}

func LockReport(ctx context.Context, db DBTX, userID, role, reportID string) (string, string, string, string, error) {
	const query = `SELECT target_user_id,COALESCE(post_id::text,''),COALESCE(comment_id::text,''),COALESCE(message_id::text,'') FROM reports r WHERE r.id=$3 AND ` + reportScope + ` FOR UPDATE`
	var target string
	var postID string
	var commentID string
	var messageID string
	err := db.QueryRow(ctx, query, userID, role, reportID).Scan(&target, &postID, &commentID, &messageID)
	return target, postID, commentID, messageID, err
}

func SuspendMember(ctx context.Context, db DBTX, targetID string) (int64, error) {
	const query = `UPDATE users SET status='suspended' WHERE id=$1 AND role='member'`
	result, err := db.Exec(ctx, query, targetID)
	return result.RowsAffected(), err
}

func RevokeAllSessions(ctx context.Context, db DBTX, userID string) error {
	const query = `DELETE FROM sessions WHERE user_id=$1`
	_, err := db.Exec(ctx, query, userID)
	return err
}

func RemovePost(ctx context.Context, db DBTX, postID string) error {
	const query = `UPDATE posts SET status='removed',title='',body='',updated_at=now() WHERE id=$1`
	_, err := db.Exec(ctx, query, postID)
	return err
}

func RemoveComment(ctx context.Context, db DBTX, commentID string) error {
	const query = `UPDATE comments SET status='removed',body='',updated_at=now() WHERE id=$1`
	_, err := db.Exec(ctx, query, commentID)
	return err
}

func RemoveMessage(ctx context.Context, db DBTX, messageID string) error {
	const query = `UPDATE messages SET body='[Removed by moderator]' WHERE id=$1`
	_, err := db.Exec(ctx, query, messageID)
	return err
}

func WarnUser(ctx context.Context, db DBTX, targetID, key string) error {
	const query = `INSERT INTO notifications(user_id,kind,dedupe_key) VALUES($1,'warning',$2) ON CONFLICT DO NOTHING`
	_, err := db.Exec(ctx, query, targetID, key)
	return err
}

func ResolveReport(ctx context.Context, db DBTX, reportID, status, note, actorID string) error {
	const query = `UPDATE reports SET status=$2,resolution=$3,assigned_to=$4 WHERE id=$1`
	_, err := db.Exec(ctx, query, reportID, status, note, actorID)
	return err
}

func LogReportAction(ctx context.Context, db DBTX, actorID, reportID, action, note string) error {
	const query = `INSERT INTO moderation_actions(actor_id,report_id,action,note) VALUES($1,$2,$3,$4)`
	_, err := db.Exec(ctx, query, actorID, reportID, action, note)
	return err
}
