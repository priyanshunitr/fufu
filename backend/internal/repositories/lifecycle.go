package repositories

import (
	"context"

	"fufu/backend/internal/models"
)

func ScheduleDeletion(ctx context.Context, db DBTX, userID string) error {
	for _, query := range []string{
		`DELETE FROM sessions WHERE user_id=$1`,
		`UPDATE dating_profiles SET discoverable=false WHERE user_id=$1`,
		`UPDATE matches SET status='ended',ended_at=COALESCE(ended_at,now()) WHERE user_low=$1 OR user_high=$1`,
		`INSERT INTO deletion_jobs(user_id) VALUES($1) ON CONFLICT DO NOTHING`,
	} {
		if _, err := db.Exec(ctx, query, userID); err != nil {
			return err
		}
	}
	return nil
}

func MySupport(ctx context.Context, db DBTX, userID string) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',id,'category',category,'body',body,'status',status,'response',response,'created_at',created_at) FROM support_tickets WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`
	return list(ctx, db, query, userID)
}

func AdminSupport(ctx context.Context, db DBTX) (*models.Page, error) {
	const query = `SELECT jsonb_build_object('id',id,'user_id',user_id,'email',email,'category',category,'body',body,'status',status,'response',response,'created_at',created_at) FROM support_tickets ORDER BY (status='open') DESC,created_at DESC LIMIT 100`
	return list(ctx, db, query)
}

func AccountEmail(ctx context.Context, db DBTX, userID string) (string, error) {
	const query = `SELECT email FROM users WHERE id=$1`
	return one[string](db.QueryRow(ctx, query, userID))
}

func DeletionPassword(ctx context.Context, db DBTX, userID string) (string, error) {
	const query = `SELECT COALESCE(password_hash,'') FROM users WHERE id=$1 FOR UPDATE`
	return one[string](db.QueryRow(ctx, query, userID))
}

func AttemptDeletionChallenge(ctx context.Context, db DBTX, email string) ([]byte, error) {
	const query = `UPDATE verification_challenges SET attempts=attempts+1 WHERE email=$1 AND consumed=false AND attempts<5 AND expires_at>now() RETURNING digest`
	return one[[]byte](db.QueryRow(ctx, query, email))
}

func MarkDeleting(ctx context.Context, db DBTX, userID string) error {
	const query = `UPDATE users SET status='deleting' WHERE id=$1`
	_, err := db.Exec(ctx, query, userID)
	return err
}

func InvalidateChallenges(ctx context.Context, db DBTX, email string) error {
	const query = `UPDATE verification_challenges SET consumed=true WHERE email=$1`
	_, err := db.Exec(ctx, query, email)
	return err
}

func CreateTicket(ctx context.Context, db DBTX, userID, category, body string) (string, error) {
	const query = `INSERT INTO support_tickets(user_id,email,category,body) SELECT id,email,$2,$3 FROM users WHERE id=$1 RETURNING id`
	return one[string](db.QueryRow(ctx, query, userID, category, body))
}

func CreateAppeal(ctx context.Context, db DBTX, email, body string) error {
	const query = `INSERT INTO support_tickets(email,category,body) VALUES($1,'appeal',$2)`
	_, err := db.Exec(ctx, query, email, body)
	return err
}

func ResolveTicket(ctx context.Context, db DBTX, ticketID, response string) (string, error) {
	const query = `UPDATE support_tickets SET response=$2,status='resolved' WHERE id=$1 RETURNING email`
	return one[string](db.QueryRow(ctx, query, ticketID, response))
}

func RestoreAccount(ctx context.Context, db DBTX, email string) error {
	const query = `UPDATE users SET status='active' WHERE email=$1 AND status='suspended' AND role='member'`
	_, err := db.Exec(ctx, query, email)
	return err
}

func LogResolution(ctx context.Context, db DBTX, actorID, action, note string) error {
	const query = `INSERT INTO moderation_actions(actor_id,action,note) VALUES($1,$2,$3)`
	_, err := db.Exec(ctx, query, actorID, action, note)
	return err
}
