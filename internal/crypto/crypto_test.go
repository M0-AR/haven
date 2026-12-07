package crypto

import (
	"bytes"
	"strings"
	"testing"
)

func testKeyring() *Keyring {
	return New(bytes.Repeat([]byte{7}, 32))
}

func TestSealOpen(t *testing.T) {
	k := testKeyring()
	sealed, err := k.Seal([]byte("secret value"), []byte("tenant|vault|email|tok"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := k.Open(sealed, []byte("tenant|vault|email|tok"))
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "secret value" {
		t.Fatalf("got %q", plain)
	}
	if _, err := k.Open(sealed, []byte("wrong")); err == nil {
		t.Fatal("open with wrong aad should fail")
	}
}

func TestDeterministicToken(t *testing.T) {
	k := testKeyring()
	a := k.DeterministicToken("t1", "email", "A@B.com")
	b := k.DeterministicToken("t1", "email", "a@b.com")
	c := k.DeterministicToken("t2", "email", "a@b.com")
	if a != b {
		t.Fatalf("token should be case-insensitive: %s %s", a, b)
	}
	if a == c {
		t.Fatal("tokens should differ per tenant")
	}
	if !strings.HasPrefix(a, "tok_email_d_") {
		t.Fatalf("unexpected token format: %s", a)
	}
}

func TestBlindIndex(t *testing.T) {
	k := testKeyring()
	a := k.BlindIndex("t1", "A@B.com")
	b := k.BlindIndex("t1", "a@b.com")
	c := k.BlindIndex("t2", "a@b.com")
	if a != b {
		t.Fatal("blind index should be normalized")
	}
	if a == c {
		t.Fatal("blind index should differ per tenant")
	}
}

func TestMask(t *testing.T) {
	if got := Mask("4111111111111111", "last4"); !strings.HasSuffix(got, "1111") {
		t.Fatalf("got %q", got)
	}
	if got := Mask("a@b.com", "email"); got != "a***@b.com" {
		t.Fatalf("got %q", got)
	}
}

func TestHashAPIKeyStable(t *testing.T) {
	k := testKeyring()
	if k.HashAPIKey("hv_test") != k.HashAPIKey("hv_test") {
		t.Fatal("hash should be stable")
	}
}
