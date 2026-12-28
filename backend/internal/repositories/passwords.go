package repositories

import (
	"context"
)

func RegisterUser(ctx context.Context, db DBTX, email, hash string) (int64, error) {
	const query = `INSERT INTO users(email,password_hash) VALUES($1,$2) ON CONFLICT(email) DO NOTHING`
	result, err := db.Exec(ctx, query, email, hash)
	return result.RowsAffected(), err
}

func LoginHash(ctx context.Context, db DBTX, email string) (string, error) {
	const query = `SELECT COALESCE(password_hash,'') FROM users WHERE email=$1`
	return one[string](db.QueryRow(ctx, query, email))
}

func LockLoginHash(ctx context.Context, db DBTX, email string) (string, error) {
	const query = `SELECT COALESCE(password_hash,'') FROM users WHERE email=$1 FOR UPDATE`
	return one[string](db.QueryRow(ctx, query, email))
}

func PasswordHash(ctx context.Context, db DBTX, userID string) (string, error) {
	const query = `SELECT COALESCE(password_hash,'') FROM users WHERE id=$1`
	return one[string](db.QueryRow(ctx, query, userID))
}

func ChangePassword(ctx context.Context, db DBTX, hash, userID, oldHash string) (int64, error) {
	const query = `UPDATE users SET password_hash=$1 WHERE id=$2 AND password_hash=$3`
	result, err := db.Exec(ctx, query, hash, userID, oldHash)
	return result.RowsAffected(), err
}

func RevokeOtherSessions(ctx context.Context, db DBTX, userID, sessionID string) error {
	const query = `DELETE FROM sessions WHERE user_id=$1 AND id<>$2`
	_, err := db.Exec(ctx, query, userID, sessionID)
	return err
}
