package media

import (
	"context"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestS3PrivateObjectsAndPagination(t *testing.T) {
	var photo []byte
	lists := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			t.Error("unsigned request")
		}
		if r.URL.Query().Has("list-type") {
			lists++
			if r.URL.Query().Get("prefix") != "fufu/photos/" {
				t.Error("listing outside prefix")
			}
			w.Header().Set("Content-Type", "application/xml")
			if lists == 1 {
				fmt.Fprint(w, `<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>page-2</NextContinuationToken><Contents><Key>fufu/photos/one.jpg</Key><LastModified>2026-01-01T00:00:00Z</LastModified></Contents></ListBucketResult>`)
			} else {
				if r.URL.Query().Get("continuation-token") != "page-2" {
					t.Error("lost cursor")
				}
				fmt.Fprint(w, `<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>fufu/photos/two.jpg</Key><LastModified>2026-01-01T00:00:00Z</LastModified></Contents><Contents><Key>fufu/photos/nested/ignore.jpg</Key><LastModified>2026-01-01T00:00:00Z</LastModified></Contents><Contents><Key>other/outside.jpg</Key><LastModified>2026-01-01T00:00:00Z</LastModified></Contents></ListBucketResult>`)
			}
			return
		}
		if r.URL.Path != "/test-bucket/fufu/photos/photo.jpg" {
			t.Errorf("unexpected object path %s", r.URL.Path)
		}
		switch r.Method {
		case "PUT":
			if r.Header.Get("Content-Type") != "image/jpeg" || r.Header.Get("Cache-Control") != "private, no-store" || r.Header.Get("If-None-Match") != "*" || r.Header.Get("X-Amz-Server-Side-Encryption") != "AES256" {
				t.Error("missing upload protection")
			}
			if r.Header.Get("X-Amz-Acl") != "" {
				t.Error("unexpected ACL")
			}
			photo, _ = io.ReadAll(r.Body)
		case "GET":
			if photo == nil {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(404)
				fmt.Fprint(w, `<Error><Code>NoSuchKey</Code></Error>`)
				return
			}
			w.Write(photo)
		case "DELETE":
			photo = nil
			w.WriteHeader(204)
		default:
			t.Error("unexpected method")
		}
	}))
	defer server.Close()
	client := s3.NewFromConfig(aws.Config{Region: "us-east-2", Credentials: credentials.NewStaticCredentialsProvider("test-key", "test-secret", ""), RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired}, func(o *s3.Options) { o.BaseEndpoint = aws.String(server.URL); o.UsePathStyle = true })
	s := &S3{client: client, bucket: "test-bucket", prefix: "fufu/photos/"}
	ctx := context.Background()
	if err := s.Put(ctx, "photo.jpg", []byte("image")); err != nil {
		t.Fatal(err)
	}
	f, err := s.Open(ctx, "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(f)
	f.Close()
	if string(body) != "image" {
		t.Fatal("wrong photo bytes")
	}
	if err = s.Delete(ctx, "photo.jpg"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Open(ctx, "photo.jpg"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("missing object not mapped")
	}
	var keys []string
	if err = s.List(ctx, func(o Object) error { keys = append(keys, o.Key); return nil }); err != nil {
		t.Fatal(err)
	}
	if strings.Join(keys, ",") != "one.jpg,two.jpg" || lists != 2 {
		t.Fatal("pagination or prefix isolation failed")
	}
}
