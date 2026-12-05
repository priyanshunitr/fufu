package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"io/fs"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

// Explicit opt-in: uploads only a generated test image, then removes it.
func TestCloudinaryLive(t *testing.T) {
	if os.Getenv("CLOUDINARY_TEST_LIVE") != "true" {
		t.Skip("set CLOUDINARY_TEST_LIVE=true to check the configured Cloudinary account")
	}
	_ = godotenv.Load("../../.env")
	prefix := os.Getenv("CLOUDINARY_PREFIX")
	if prefix == "" {
		prefix = "fufu/photos/"
	}
	s, err := NewCloudinary(os.Getenv("CLOUDINARY_CLOUD_NAME"), os.Getenv("CLOUDINARY_API_KEY"), os.Getenv("CLOUDINARY_API_SECRET"), prefix)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err = s.Check(ctx); err != nil {
		t.Fatal(err)
	}
	key := "storage-check-" + uuid.NewString() + ".jpg"
	picture := image.NewRGBA(image.Rect(0, 0, 8, 8))
	picture.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err = jpeg.Encode(&buf, picture, nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanCtx, stop := context.WithTimeout(context.Background(), 20*time.Second)
		defer stop()
		if e := s.Delete(cleanCtx, key); e != nil {
			t.Error("test photo cleanup failed")
		}
	})
	if err = s.Put(ctx, key, buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	f, err := s.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(f)
	f.Close()
	if err != nil || !bytes.Equal(data, buf.Bytes()) {
		t.Fatal("Cloudinary original differs from the uploaded JPEG")
	}
	for _, delivery := range []string{"image/authenticated/", "image/authenticated/w_100/", "image/upload/"} {
		address := "https://res.cloudinary.com/" + s.client.Config.Cloud.CloudName + "/" + delivery + s.publicID(key) + ".jpg"
		req, _ := http.NewRequestWithContext(ctx, "GET", address, nil)
		res, e := s.http.Do(req)
		if e != nil {
			t.Fatal("could not check unauthenticated Cloudinary access")
		}
		res.Body.Close()
		if res.StatusCode != 401 && res.StatusCode != 403 && res.StatusCode != 404 {
			t.Fatalf("unexpected unauthenticated delivery status: %d", res.StatusCode)
		}
	}
	if err = s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Open(ctx, key); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("deleted Cloudinary photo did not return not-found")
	}
	t.Log("Upload, byte-for-byte private download, denied public original/transform, and deletion verified")
}
