// Operator-only bootstrap/recovery. Requires database credentials, not an HTTP endpoint.
package main

import (
	"context"
	"flag"
	"fmt"
	"fufu/backend/internal/config"
	"fufu/backend/internal/database"
	"fufu/backend/internal/password"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	email := flag.String("email", "", "Existing account email, verified by the operator")
	file := flag.String("password-file", "", "Private file containing the new password; never put passwords in command arguments")
	flag.Parse()
	if err := run(*email, *file); err != nil {
		log.Fatal(err)
	}
}
func run(email, file string) error {
	if email == "" || file == "" {
		return fmt.Errorf("supply -email and -password-file after verifying account ownership")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("could not read password file")
	}
	value := strings.TrimRight(string(b), "\r\n")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	hash, err := password.Hash(ctx, value)
	if err != nil {
		return err
	}
	_ = godotenv.Load(".env")
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id string
	err = tx.QueryRow(ctx, `UPDATE users SET password_hash=$1 WHERE email=$2 AND status='active' RETURNING id`, hash, strings.ToLower(strings.TrimSpace(email))).Scan(&id)
	if err != nil {
		return fmt.Errorf("active account not found or password update failed")
	}
	if _, err = tx.Exec(ctx, `DELETE FROM sessions WHERE user_id=$1`, id); err != nil {
		return fmt.Errorf("session revocation failed")
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("password update did not commit")
	}
	fmt.Println("Password updated and all existing sessions revoked. Remove the private password file after use.")
	return nil
}
