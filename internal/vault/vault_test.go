package vault

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/crypto"
	"github.com/M0-AR/haven/internal/detect"
	"github.com/M0-AR/haven/internal/policy"
	"github.com/M0-AR/haven/internal/store"
)

func setup(t *testing.T) (*Service, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "vault.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.CreateTenant("t1", "Test"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateVault(store.Vault{ID: "v1", TenantID: "t1", Name: "Default", Country: "AE"}); err != nil {
		t.Fatal(err)
	}
	kr := crypto.New(bytes.Repeat([]byte{5}, 32))
	if err := st.CreatePolicy(store.Policy{
		ID: "p1", TenantID: "t1", Name: "owners", Effect: "allow",
		Actions: []string{"reveal"}, Roles: []string{"owner"}, Mask: "none",
	}); err != nil {
		t.Fatal(err)
	}
	svc := New(st, kr, detect.New(), audit.New(st, kr), policy.New(st))
	return svc, st
}

func TestTokenizeRevealErase(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()

	out, err := svc.Tokenize(ctx, TokenizeInput{
		TenantID: "t1", VaultID: "v1", Value: "sarah@example.com", Field: "email",
		SubjectRef: "cust_1", Actor: "owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Created || !strings.HasPrefix(out.Token, "tok_email_d_") {
		t.Fatalf("unexpected output: %+v", out)
	}

	again, err := svc.Tokenize(ctx, TokenizeInput{
		TenantID: "t1", VaultID: "v1", Value: "SARAH@example.com", Field: "email",
		SubjectRef: "cust_1", Actor: "owner",
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.Created || again.Token != out.Token {
		t.Fatalf("expected deterministic duplicate, got %+v", again)
	}

	rev, err := svc.Reveal(ctx, RevealInput{TenantID: "t1", Token: out.Token, Actor: "owner", Role: "owner", Purpose: "support"})
	if err != nil {
		t.Fatal(err)
	}
	if rev.Value != "sarah@example.com" {
		t.Fatalf("got %q", rev.Value)
	}

	found, err := svc.Lookup(ctx, "t1", "sarah@example.com", "owner", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("expected 1 lookup result, got %d", len(found))
	}

	if err := svc.Erase(ctx, "t1", out.Token, "owner", ""); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Reveal(ctx, RevealInput{TenantID: "t1", Token: out.Token, Actor: "owner", Role: "owner"})
	var denied *Denied
	if !errors.As(err, &denied) {
		t.Fatalf("expected denied after erase, got %v", err)
	}
}

func TestTokenizeText(t *testing.T) {
	svc, _ := setup(t)
	out, err := svc.TokenizeText(context.Background(), TextInput{
		TenantID: "t1", VaultID: "v1", Actor: "owner",
		Text: "Email sarah@example.com phone +971501234567",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Matches) != 2 {
		t.Fatalf("expected 2 matches, got %+v", out.Matches)
	}
	if strings.Contains(out.Text, "sarah@example.com") || strings.Contains(out.Text, "+971501234567") {
		t.Fatalf("plaintext leaked: %s", out.Text)
	}
}

func TestMemberDenied(t *testing.T) {
	svc, _ := setup(t)
	out, err := svc.Tokenize(context.Background(), TokenizeInput{
		TenantID: "t1", VaultID: "v1", Value: "a@b.com", Field: "email", Actor: "member",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Reveal(context.Background(), RevealInput{TenantID: "t1", Token: out.Token, Actor: "member", Role: "member"})
	var denied *Denied
	if !errors.As(err, &denied) {
		t.Fatalf("expected policy denial, got %v", err)
	}
}
