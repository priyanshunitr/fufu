package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/admin"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/cloudinary/cloudinary-go/v2/logger"
)

// Cloudinary stores authenticated originals. Only the API sees signed download URLs.
type Cloudinary struct {
	client *cloudinary.Cloudinary
	http   *http.Client
	prefix string
}

var cloudPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var prefixPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+(/[a-zA-Z0-9_-]+)*/?$`)

func NewCloudinary(cloud, key, secret, prefix string) (*Cloudinary, error) {
	if !cloudPattern.MatchString(cloud) || key == "" || secret == "" || !prefixPattern.MatchString(prefix) {
		return nil, errors.New("set CLOUDINARY_CLOUD_NAME, CLOUDINARY_API_KEY, CLOUDINARY_API_SECRET and a dedicated CLOUDINARY_PREFIX")
	}
	c, err := cloudinary.NewFromParams(cloud, key, secret)
	if err != nil {
		return nil, errors.New("could not configure Cloudinary")
	}
	c.Logger.SetLevel(logger.NONE)
	c.Upload.Config.Cloud.SignatureAlgorithm = "sha256"
	h := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	c.Upload.Client = *h
	c.Admin.Client = *h
	return &Cloudinary{client: c, http: h, prefix: strings.TrimRight(prefix, "/") + "/"}, nil
}

func (s *Cloudinary) Check(ctx context.Context) error {
	res, err := s.client.Admin.Assets(ctx, admin.AssetsParams{AssetType: api.Image, DeliveryType: "authenticated", Prefix: s.prefix, MaxResults: 1})
	if err != nil || res == nil || res.Error.Message != "" {
		return errors.New("cannot access Cloudinary; check credentials and permission to list authenticated images")
	}
	return nil
}

func (s *Cloudinary) publicID(key string) string { return s.prefix + strings.TrimSuffix(key, ".jpg") }

func (s *Cloudinary) Put(ctx context.Context, key string, data []byte) error {
	if !validKey(key) {
		return ErrKey
	}
	res, err := s.client.Upload.Upload(ctx, bytes.NewReader(data), uploader.UploadParams{
		PublicID: s.publicID(key), ResourceType: "image", Type: api.Authenticated,
		Overwrite: api.Bool(false), UniqueFilename: api.Bool(false), Backup: api.Bool(false),
		AllowedFormats: api.CldAPIArray{"jpg"}, DiscardOriginalFilename: api.Bool(true),
	})
	if err != nil || res == nil || res.Error.Message != "" {
		return errors.New("Cloudinary photo upload failed")
	}
	// The SDK preserves fields not modeled in UploadResult in its raw Response.
	var raw struct {
		Existing bool `json:"existing"`
	}
	b, _ := json.Marshal(res.Response)
	_ = json.Unmarshal(b, &raw)
	if raw.Existing {
		return fs.ErrExist
	}
	if res.PublicID != s.publicID(key) || res.Type != "authenticated" || res.ResourceType != "image" || res.Format != "jpg" {
		return errors.New("Cloudinary returned unexpected photo storage settings")
	}
	return nil
}

func (s *Cloudinary) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if !validKey(key) {
		return nil, ErrKey
	}
	expiry := time.Now().Add(time.Minute)
	address, err := s.client.Upload.PrivateDownloadURL(uploader.PrivateDownloadURLParams{PublicID: s.publicID(key), Format: "jpg", ResourceType: api.Image, DeliveryType: "authenticated", ExpiresAt: &expiry})
	if err != nil {
		return nil, errors.New("could not authorize Cloudinary photo download")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, errors.New("could not create Cloudinary photo request")
	}
	res, err := s.http.Do(req)
	// Never return url.Error: it contains a signed URL and API key.
	if err != nil {
		return nil, errors.New("Cloudinary photo download failed")
	}
	if res.StatusCode == http.StatusNotFound {
		res.Body.Close()
		return nil, fs.ErrNotExist
	}
	if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "image/jpeg") {
		res.Body.Close()
		return nil, errors.New("Cloudinary photo is unavailable")
	}
	return res.Body, nil
}

func (s *Cloudinary) Delete(ctx context.Context, key string) error {
	if !validKey(key) {
		return ErrKey
	}
	res, err := s.client.Upload.Destroy(ctx, uploader.DestroyParams{PublicID: s.publicID(key), ResourceType: "image", Type: "authenticated", Invalidate: api.Bool(true)})
	if err != nil || res == nil || res.Error.Message != "" || (res.Result != "ok" && res.Result != "not found") {
		return errors.New("Cloudinary photo deletion failed")
	}
	return nil
}

func (s *Cloudinary) List(ctx context.Context, visit func(Object) error) error {
	cursor := ""
	for {
		res, err := s.client.Admin.Assets(ctx, admin.AssetsParams{AssetType: api.Image, DeliveryType: "authenticated", Prefix: s.prefix, MaxResults: 500, NextCursor: cursor})
		if err != nil || res == nil || res.Error.Message != "" {
			return errors.New("Cloudinary photo listing failed")
		}
		for _, item := range res.Assets {
			if !strings.HasPrefix(item.PublicID, s.prefix) || item.Type != "authenticated" || item.AssetType != "image" || item.Format != "jpg" || item.CreatedAt.IsZero() {
				continue
			}
			key := strings.TrimPrefix(item.PublicID, s.prefix) + ".jpg"
			if !validKey(key) {
				continue
			}
			if err := visit(Object{Key: key, Modified: item.CreatedAt}); err != nil {
				return err
			}
		}
		if res.NextCursor == "" {
			return nil
		}
		if res.NextCursor == cursor {
			return errors.New("Cloudinary repeated a pagination cursor")
		}
		cursor = res.NextCursor
	}
}
