// Package media stores private profile photos independently of the database.
package media

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

type Object struct {
	Key      string
	Modified time.Time
}

type Store interface {
	Put(context.Context, string, []byte) error
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
	List(context.Context, func(Object) error) error
}

type Settings struct{ Driver, LocalDir, CloudName, APIKey, APISecret, Prefix string }

func NewStore(ctx context.Context, settings Settings) (Store, error) {
	if settings.Driver == "local" {
		return Local{Dir: settings.LocalDir}, nil
	}
	if settings.Driver != "cloudinary" {
		return nil, errors.New("MEDIA_STORAGE must be local or cloudinary")
	}
	store, err := NewCloudinary(settings.CloudName, settings.APIKey, settings.APISecret, settings.Prefix)
	if err != nil {
		return nil, err
	}
	if err = store.Check(ctx); err != nil {
		return nil, err
	}
	return store, nil
}

var keyPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,190}\.jpg$`)

func validKey(key string) bool { return keyPattern.MatchString(key) }

var ErrKey = errors.New("invalid media key")

type Local struct{ Dir string }

func (s Local) Put(ctx context.Context, key string, data []byte) error {
	if !validKey(key) {
		return ErrKey
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(s.Dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(s.Dir, key)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		return errors.Join(writeErr, closeErr)
	}
	return nil
}

func (s Local) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if !validKey(key) {
		return nil, ErrKey
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.Open(filepath.Join(s.Dir, key))
}

func (s Local) Delete(ctx context.Context, key string) error {
	if !validKey(key) {
		return ErrKey
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := os.Remove(filepath.Join(s.Dir, key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s Local) List(ctx context.Context, visit func(Object) error) error {
	files, err := os.ReadDir(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if f.IsDir() || !validKey(f.Name()) {
			continue
		}
		info, err := f.Info()
		if err != nil {
			return err
		}
		if err = visit(Object{Key: f.Name(), Modified: info.ModTime()}); err != nil {
			return err
		}
	}
	return nil
}
