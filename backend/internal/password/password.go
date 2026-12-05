// Package password hashes passwords with bounded Argon2id work and random salts.
package password

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"golang.org/x/crypto/argon2"
	"strings"
	"unicode/utf8"
)

const prefix = "$argon2id$v=19$m=19456,t=2,p=1$"

var work = make(chan struct{}, 2)

func Valid(value string) bool {
	n := utf8.RuneCountInString(value)
	return utf8.ValidString(value) && n >= 12 && n <= 128 && len(value) <= 512
}

func derive(ctx context.Context, value string, salt []byte) ([]byte, error) {
	select {
	case work <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-work }()
	return argon2.IDKey([]byte(value), salt, 2, 19456, 1, 32), nil
}

func Hash(ctx context.Context, value string) (string, error) {
	if !Valid(value) {
		return "", errors.New("use a password with 12 to 128 characters")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash, err := derive(ctx, value, salt)
	if err != nil {
		return "", err
	}
	return prefix + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash), nil
}

func Verify(ctx context.Context, encoded, value string) (bool, error) {
	// Run the same bounded work for unknown users and legacy accounts without a hash.
	salt := make([]byte, 16)
	expected := make([]byte, 32)
	valid := false
	if strings.HasPrefix(encoded, prefix) {
		parts := strings.Split(strings.TrimPrefix(encoded, prefix), "$")
		if len(parts) == 2 {
			s, e1 := base64.RawStdEncoding.DecodeString(parts[0])
			h, e2 := base64.RawStdEncoding.DecodeString(parts[1])
			if e1 == nil && e2 == nil && len(s) == 16 && len(h) == 32 {
				salt = s
				expected = h
				valid = true
			}
		}
	}
	if len(value) > 512 {
		value = ""
		valid = false
	}
	actual, err := derive(ctx, value, salt)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(actual, expected) == 1 && valid, nil
}
