package repositories

import (
	"context"
	"encoding/json"
	"time"

	"fufu/backend/internal/models"
)

const meQuery = `SELECT jsonb_build_object('id',u.id,'email',u.email,'display_name',p.display_name,'bio',p.bio,'interests',p.interests,'birth_date',u.birth_date,'onboarded',u.birth_date IS NOT NULL,'role',u.role,'community_moderator',EXISTS(SELECT 1 FROM community_memberships cm WHERE cm.user_id=u.id AND cm.role='moderator'),'csrf_token',$2::text) FROM users u JOIN community_profiles p ON p.user_id=u.id WHERE u.id=$1`

func Interests(ctx context.Context, db DBTX) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',id,'name',name) FROM interests ORDER BY name`
	return list(ctx, db, query)
}

func StartChallenge(ctx context.Context, db DBTX, email string, codeHash []byte) (int64, error) {
	const query = `INSERT INTO verification_challenges(email,digest,expires_at) VALUES($1,$2,now()+INTERVAL '10 minutes') ON CONFLICT(email) DO UPDATE SET digest=excluded.digest,created_at=now(),expires_at=excluded.expires_at,attempts=0,consumed=false WHERE verification_challenges.created_at<now()-INTERVAL '60 seconds'`
	result, err := db.Exec(ctx, query, email, codeHash)
	return result.RowsAffected(), err
}

func DiscardChallenge(ctx context.Context, db DBTX, email string, codeHash []byte) error {
	const query = `DELETE FROM verification_challenges WHERE email=$1 AND digest=$2`
	_, err := db.Exec(ctx, query, email, codeHash)
	return err
}

func AttemptChallenge(ctx context.Context, db DBTX, email string) ([]byte, bool, error) {
	const query = `UPDATE verification_challenges SET attempts=attempts+1 WHERE email=$1 AND attempts<5 AND consumed=false AND expires_at>now() RETURNING digest,true`
	var stored []byte
	var valid bool
	err := db.QueryRow(ctx, query, email).Scan(&stored, &valid)
	return stored, valid, err
}

func ConsumeChallenge(ctx context.Context, db DBTX, email string) error {
	const query = `UPDATE verification_challenges SET consumed=true WHERE email=$1`
	_, err := db.Exec(ctx, query, email)
	return err
}

func EnsureUser(ctx context.Context, db DBTX, email string) (string, string, error) {
	const query = `INSERT INTO users(email) VALUES($1) ON CONFLICT(email) DO UPDATE SET email=excluded.email RETURNING id,status`
	var userID string
	var status string
	err := db.QueryRow(ctx, query, email).Scan(&userID, &status)
	return userID, status, err
}

func EnsureProfile(ctx context.Context, db DBTX, userID string) error {
	const query = `INSERT INTO community_profiles(user_id) VALUES($1) ON CONFLICT DO NOTHING;`
	_, err := db.Exec(ctx, query, userID)
	return err
}

func CreateSession(ctx context.Context, db DBTX, tokenHash []byte, userID, csrf, label string) error {
	const query = `INSERT INTO sessions(token_hash,user_id,csrf_token,label,expires_at) VALUES($1,$2,$3,$4,now()+INTERVAL '7 days')`
	_, err := db.Exec(ctx, query, tokenHash, userID, csrf, label)
	return err
}

func CurrentUser(ctx context.Context, db DBTX, userID, csrf string) (json.RawMessage, error) {
	const query = meQuery
	return one[json.RawMessage](db.QueryRow(ctx, query, userID, csrf))
}

func SetBirthDate(ctx context.Context, db DBTX, userID string, birth time.Time) (int64, error) {
	const query = `UPDATE users SET birth_date=$2 WHERE id=$1 AND birth_date IS NULL`
	result, err := db.Exec(ctx, query, userID, birth)
	return result.RowsAffected(), err
}

func SetDisplayName(ctx context.Context, db DBTX, userID, name string) error {
	const query = `UPDATE community_profiles SET display_name=$2 WHERE user_id=$1`
	_, err := db.Exec(ctx, query, userID, name)
	return err
}

func CountInterests(ctx context.Context, db DBTX, interests []string) (int, error) {
	const query = `SELECT count(*) FROM interests WHERE id=ANY($1::text[])`
	return one[int](db.QueryRow(ctx, query, interests))
}

func UpdateProfile(ctx context.Context, db DBTX, userID, name, bio string, interests []string) error {
	const query = `UPDATE community_profiles SET display_name=$2,bio=$3,interests=$4 WHERE user_id=$1`
	_, err := db.Exec(ctx, query, userID, name, bio, interests)
	return err
}

func DeleteSession(ctx context.Context, db DBTX, sessionID string) error {
	const query = `DELETE FROM sessions WHERE id=$1`
	_, err := db.Exec(ctx, query, sessionID)
	return err
}

func Sessions(ctx context.Context, db DBTX, userID, sessionID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',id,'label',label,'created_at',created_at,'expires_at',expires_at,'current',id=$2) FROM sessions WHERE user_id=$1 AND expires_at>now() ORDER BY created_at DESC LIMIT 50`
	return list(ctx, db, query, userID, sessionID)
}

func RevokeSession(ctx context.Context, db DBTX, sessionID, userID string) error {
	const query = `DELETE FROM sessions WHERE id=$1 AND user_id=$2`
	_, err := db.Exec(ctx, query, sessionID, userID)
	return err
}
