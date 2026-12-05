package media

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cloudinary/cloudinary-go/v2/api"
)

func TestCloudinaryPrivateStorageAndPagination(t *testing.T) {
	var photo []byte
	var lists int
	checkSignature := func(q url.Values) {
		t.Helper()
		signature := q.Get("signature")
		if q.Get("api_key") != "123456" {
			t.Error("wrong API key")
		}
		q.Del("api_key")
		q.Del("signature")
		q.Del("file")
		q.Del("resource_type")
		want, err := api.SignParametersUsingAlgoAndVersion(q, "test-secret", "sha256", 2)
		if err != nil || signature != want {
			t.Error("invalid request signature")
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/upload"):
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
				return
			}
			defer r.MultipartForm.RemoveAll()
			q := url.Values(r.MultipartForm.Value)
			checkSignature(q)
			if q.Get("public_id") != "fufu/photos/photo" || q.Get("type") != "authenticated" || q.Get("overwrite") != "false" || q.Get("backup") != "false" {
				t.Error("unsafe upload options")
			}
			existing := photo != nil
			if !existing {
				f, _, err := r.FormFile("file")
				if err != nil {
					t.Error(err)
					return
				}
				photo, _ = io.ReadAll(f)
				f.Close()
			}
			json.NewEncoder(w).Encode(map[string]any{"public_id": "fufu/photos/photo", "resource_type": "image", "type": "authenticated", "format": "jpg", "existing": existing})
		case strings.HasSuffix(r.URL.Path, "/download"):
			q := r.URL.Query()
			expiry, _ := strconv.ParseInt(q.Get("expires_at"), 10, 64)
			if q.Get("type") != "authenticated" || q.Get("public_id") != "fufu/photos/photo" || q.Get("format") != "jpg" || time.Until(time.Unix(expiry, 0)) <= 0 || time.Until(time.Unix(expiry, 0)) > time.Minute {
				t.Error("unsafe download options")
			}
			checkSignature(q)
			if photo == nil {
				w.WriteHeader(404)
				return
			}
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write(photo)
		case strings.HasSuffix(r.URL.Path, "/destroy"):
			body, _ := io.ReadAll(r.Body)
			q, _ := url.ParseQuery(string(body))
			checkSignature(q)
			if q.Get("type") != "authenticated" || q.Get("invalidate") != "true" || q.Get("public_id") != "fufu/photos/photo" {
				t.Error("unsafe deletion")
			}
			result := "ok"
			if photo == nil {
				result = "not found"
			}
			photo = nil
			json.NewEncoder(w).Encode(map[string]string{"result": result})
		case strings.HasSuffix(r.URL.Path, "/resources/image/authenticated"):
			user, pass, ok := r.BasicAuth()
			if !ok || user != "123456" || pass != "test-secret" {
				t.Error("missing Admin API authentication")
			}
			if r.URL.Query().Get("prefix") != "fufu/photos/" {
				t.Error("unscoped listing")
			}
			if r.URL.Query().Get("max_results") == "1" {
				fmt.Fprint(w, `{"resources":[]}`)
				return
			}
			lists++
			if lists == 1 {
				fmt.Fprint(w, `{"resources":[{"public_id":"fufu/photos/one","resource_type":"image","type":"authenticated","format":"jpg","created_at":"2026-01-01T00:00:00Z"}],"next_cursor":"page2"}`)
			} else {
				if r.URL.Query().Get("next_cursor") != "page2" {
					t.Error("missing next cursor")
				}
				fmt.Fprint(w, `{"resources":[{"public_id":"fufu/photos/two","resource_type":"image","type":"authenticated","format":"jpg","created_at":"2026-01-01T00:00:00Z"},{"public_id":"outside/photo","resource_type":"image","type":"authenticated","format":"jpg","created_at":"2026-01-01T00:00:00Z"},{"public_id":"fufu/photos/nested/photo","resource_type":"image","type":"authenticated","format":"jpg","created_at":"2026-01-01T00:00:00Z"}]}`)
			}
		default:
			t.Error("unexpected Cloudinary endpoint")
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	s, err := NewCloudinary("test-cloud", "123456", "test-secret", "fufu/photos/")
	if err != nil {
		t.Fatal(err)
	}
	s.client.Upload.Config.API.UploadPrefix = server.URL
	s.client.Admin.Config.API.UploadPrefix = server.URL
	ctx := context.Background()
	if err = s.Check(ctx); err != nil {
		t.Fatal(err)
	}
	if err = s.Put(ctx, "photo.jpg", []byte("jpeg-bytes")); err != nil {
		t.Fatal(err)
	}
	if err = s.Put(ctx, "photo.jpg", []byte("replacement")); !errors.Is(err, fs.ErrExist) {
		t.Fatal("existing image was accepted")
	}
	f, err := s.Open(ctx, "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(f)
	f.Close()
	if string(body) != "jpeg-bytes" {
		t.Fatal("photo changed")
	}
	var found []string
	if err = s.List(ctx, func(o Object) error { found = append(found, o.Key); return nil }); err != nil {
		t.Fatal(err)
	}
	if strings.Join(found, ",") != "one.jpg,two.jpg" || lists != 2 {
		t.Fatal("listing isolation/pagination failed")
	}
	for range 2 {
		if err = s.Delete(ctx, "photo.jpg"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.Open(ctx, "photo.jpg"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("missing image not mapped")
	}
	if err = s.Put(ctx, "../bad.jpg", nil); !errors.Is(err, ErrKey) {
		t.Fatal("unsafe key accepted")
	}
}

func TestCloudinaryFailureIsNotSuccessOrCredentialLeak(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		fmt.Fprint(w, `{"error":{"message":"sensitive provider detail"}}`)
	}))
	defer server.Close()
	s, _ := NewCloudinary("test", "123456", "test-secret", "fufu/photos")
	s.client.Upload.Config.API.UploadPrefix = server.URL
	s.client.Admin.Config.API.UploadPrefix = server.URL
	ctx := context.Background()
	for _, err := range []error{s.Check(ctx), s.Put(ctx, "test.jpg", nil), s.Delete(ctx, "test.jpg"), s.List(ctx, func(Object) error { return nil })} {
		if err == nil || strings.Contains(err.Error(), "sensitive") || strings.Contains(err.Error(), "test-secret") {
			t.Fatal("unsafe provider error handling")
		}
	}
	server.Close()
	if _, err := s.Open(ctx, "test.jpg"); err == nil || strings.Contains(err.Error(), "signature") || strings.Contains(err.Error(), "123456") {
		t.Fatal("signed URL leaked")
	}
}
