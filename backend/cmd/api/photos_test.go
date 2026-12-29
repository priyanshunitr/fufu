package main

import (
	"bytes"
	"encoding/base64"
	"image/jpeg"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func TestPNGUploadServesPrivateJPEG(t *testing.T) {
	a, m := fixture(t)
	session, _ := member(t, a, m, "png@example.test", "Test Person")

	// Use a 3x2 PNG fixture so the test itself doesn't register the PNG decoder.
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAMAAAACCAIAAAASFvFNAAAAC0lEQVR4nGNgwAQAABQAAX3+Hu4AAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("photo", "test.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("POST", "/api/v1/me/photos", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+session)
	rr := httptest.NewRecorder()
	a.ServeHTTP(rr, req)
	id := expect(t, rr, 201)["id"].(string)
	got := request(t, a, "GET", "/api/v1/media/"+id, session, nil)
	if got.Code != 200 || got.Header().Get("Content-Type") != "image/jpeg" || got.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("unexpected photo response %d %v", got.Code, got.Header())
	}
	photo, err := jpeg.Decode(got.Body)
	if err != nil {
		t.Fatal(err)
	}
	if b := photo.Bounds(); b.Dx() != 3 || b.Dy() != 2 {
		t.Fatalf("unexpected photo bounds %v", b)
	}
}
