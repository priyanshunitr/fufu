// Bootstrap one local administrator. Provisioning data is written only to a private file.
package main

import (
	"context"
	"flag"
	"fmt"
	"fufu/backend/internal/config"
	"fufu/backend/internal/database"
	"fufu/backend/internal/services"
	"github.com/joho/godotenv"
	"github.com/pquerna/otp/totp"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	email := flag.String("email", "", "Email of an already onboarded account")
	community := flag.String("community", "", "Optional community slug: provision only a scoped moderator")
	flag.Parse()
	_ = godotenv.Load(".env")
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.Environment != "development" {
		log.Fatal("Use an audited production administration procedure")
	}
	if len(cfg.AuthSecret) < 32 || strings.HasPrefix(cfg.AuthSecret, "replace-") || *email == "" {
		log.Fatal("Set AUTH_SECRET and supply --email")
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "fufu", AccountName: *email})
	if err != nil {
		log.Fatal(err)
	}
	encrypted, err := services.EncryptSecret(cfg.AuthSecret, key.Secret())
	if err != nil {
		log.Fatal(err)
	}
	var id string
	err = pool.QueryRow(ctx, `SELECT id FROM users WHERE email=$1 AND birth_date IS NOT NULL AND status='active' AND admin_totp IS NULL`, strings.ToLower(strings.TrimSpace(*email))).Scan(&id)
	if err != nil {
		log.Fatal("Account must be onboarded and not already provisioned")
	}
	if err = os.MkdirAll(".local", 0700); err != nil {
		log.Fatal(err)
	}
	path := filepath.Join(".local", "admin-"+id+".txt")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		log.Fatal(err)
	}
	_, err = fmt.Fprintln(f, key.URL())
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		log.Fatal("Could not save authenticator provisioning data")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)
	role := "admin"
	if *community != "" {
		role = "member"
		result, e := tx.Exec(ctx, `INSERT INTO community_memberships(community_id,user_id,role) SELECT id,$2,'moderator' FROM communities WHERE slug=$1 ON CONFLICT(community_id,user_id) DO UPDATE SET role='moderator'`, *community, id)
		if e != nil || result.RowsAffected() != 1 {
			log.Fatal("Community not found or assignment failed")
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE users SET role=$3,admin_totp=$2 WHERE id=$1 AND admin_totp IS NULL`, id, encrypted, role); err != nil {
		log.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	log.Printf("Admin enabled. Import the private otpauth URI from %s into your authenticator, then remove that file. Never commit or share it.", path)
}
