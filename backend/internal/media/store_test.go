package media

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalStoreIsolationAndRetries(t *testing.T) {
	ctx := context.Background()
	s := Local{Dir: t.TempDir()}
	for _, key := range []string{"../escape.jpg", "nested/photo.jpg", `nested\photo.jpg`, ".worker-heartbeat"} {
		if err := s.Put(ctx, key, []byte("bad")); !errors.Is(err, ErrKey) {
			t.Fatal("accepted unsafe key")
		}
	}
	if err := s.Put(ctx, "photo.jpg", []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(ctx, "photo.jpg", []byte("replacement")); err == nil {
		t.Fatal("overwrote an existing image")
	}
	f, err := s.Open(ctx, "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(f)
	f.Close()
	if string(body) != "first" {
		t.Fatal("image changed")
	}
	old := time.Now().Add(-25 * time.Hour)
	if err = os.Chtimes(filepath.Join(s.Dir, "photo.jpg"), old, old); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(s.Dir, ".worker-heartbeat"), nil, 0600)
	count := 0
	if err = s.List(ctx, func(o Object) error {
		count++
		if o.Key != "photo.jpg" || time.Since(o.Modified) < 24*time.Hour {
			t.Fatal("wrong object metadata")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("listed unrelated files")
	}
	if err = s.Delete(ctx, "photo.jpg"); err != nil {
		t.Fatal(err)
	}
	if err = s.Delete(ctx, "photo.jpg"); err != nil {
		t.Fatal("delete not retryable")
	}
	if _, err = s.Open(ctx, "photo.jpg"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("deleted photo available")
	}
}
