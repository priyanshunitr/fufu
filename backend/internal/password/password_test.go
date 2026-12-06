package password

import (
	"context"
	"strings"
	"testing"
)

func TestSaltedPasswordsAndInvalidHashes(t *testing.T) {
	ctx := context.Background()
	value := "a long password with spaces"
	a, e := Hash(ctx, value)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Hash(ctx, value)
	if e != nil {
		t.Fatal(e)
	}
	if a == b || strings.Contains(a, value) {
		t.Fatal("missing salt or plaintext retained")
	}
	for _, test := range []struct {
		hash, input string
		want        bool
	}{{a, value, true}, {a, "another long password", false}, {"", value, false}, {"$argon2id$v=19$m=999999999,t=200,p=99$xx$yy", value, false}, {a, strings.Repeat("x", 513), false}} {
		ok, err := Verify(ctx, test.hash, test.input)
		if err != nil || ok != test.want {
			t.Fatal("unexpected verification result")
		}
	}
	if _, err := Hash(ctx, "short"); err == nil {
		t.Fatal("weak password accepted")
	}
}

func TestPasswordLengthBoundaries(t *testing.T) {
	for _, test := range []struct {
		name, value string
		want        bool
	}{
		{"empty", "", false},
		{"five characters", "abcde", false},
		{"six characters", "abcdef", true},
		{"eleven characters", "abcdefghijk", true},
		{"five multibyte characters", strings.Repeat("界", 5), false},
		{"six multibyte characters", strings.Repeat("界", 6), true},
		{"maximum", strings.Repeat("x", 128), true},
		{"over maximum", strings.Repeat("x", 129), false},
		{"invalid UTF-8", "abcde\xff", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := Valid(test.value); got != test.want {
				t.Fatalf("Valid() = %v, want %v", got, test.want)
			}
		})
	}
	ctx := context.Background()
	hash, err := Hash(ctx, "abcdef")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := Verify(ctx, hash, "abcdef")
	if err != nil || !ok {
		t.Fatal("six-character password did not verify")
	}
}
