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
