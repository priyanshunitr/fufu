// Copy existing local photos to Cloudinary without changing photo IDs or deleting source files.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"fufu/backend/internal/config"
	"fufu/backend/internal/database"
	"fufu/backend/internal/media"
	"github.com/joho/godotenv"
	"io"
	"io/fs"
	"log"
	"time"
)

func main() {
	verifyOnly := flag.Bool("verify-only", false, "Verify existing Cloudinary copies without uploading missing objects")
	flag.Parse()
	if err := run(*verifyOnly); err != nil {
		log.Fatal(err)
	}
}

func run(verifyOnly bool) error {
	_ = godotenv.Load(".env")
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	destination, err := media.NewCloudinary(cfg.CloudinaryCloudName, cfg.CloudinaryAPIKey, cfg.CloudinaryAPISecret, cfg.CloudinaryPrefix)
	if err != nil {
		return err
	}
	if err = destination.Check(ctx); err != nil {
		return err
	}
	source := media.Local{Dir: cfg.MediaDir}
	rows, err := db.Query(ctx, `SELECT file_key FROM media ORDER BY id`)
	if err != nil {
		return err
	}
	var keys []string
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}
		keys = append(keys, key)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for i, key := range keys {
		f, err := source.Open(ctx, key)
		if err != nil {
			return fmt.Errorf("source photo %d is unavailable", i+1)
		}
		data, err := io.ReadAll(io.LimitReader(f, 20<<20+1))
		_ = f.Close()
		if err != nil || len(data) > 20<<20 {
			return fmt.Errorf("source photo %d cannot be read", i+1)
		}
		remote, err := destination.Open(ctx, key)
		if errors.Is(err, fs.ErrNotExist) && !verifyOnly {
			if err = destination.Put(ctx, key, data); err != nil {
				return fmt.Errorf("Cloudinary upload failed for photo %d; check access and retry", i+1)
			}
			remote, err = destination.Open(ctx, key)
		}
		if err != nil {
			return fmt.Errorf("Cloudinary photo %d is unavailable", i+1)
		}
		copy, err := io.ReadAll(io.LimitReader(remote, int64(len(data))+1))
		_ = remote.Close()
		if err != nil || !bytes.Equal(data, copy) {
			return fmt.Errorf("Cloudinary photo %d differs from the source; nothing was overwritten", i+1)
		}
		fmt.Printf("Verified photo %d/%d\n", i+1, len(keys))
	}
	fmt.Printf("Verified %d Cloudinary photos. Local originals and database IDs were preserved.\n", len(keys))
	return nil
}
