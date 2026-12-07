package vault

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/crypto"
	"github.com/M0-AR/haven/internal/detect"
	"github.com/M0-AR/haven/internal/id"
	"github.com/M0-AR/haven/internal/policy"
	"github.com/M0-AR/haven/internal/store"
)

var (
	ErrNotFound = errors.New("token not found")
	ErrErased   = errors.New("value has been erased")
	ErrExpired  = errors.New("value has expired")
)

type Denied struct{ Reason string }

func (d *Denied) Error() string { return d.Reason }

type Service struct {
	store   *store.Store
	keyring *crypto.Keyring
	engine  *detect.Engine
	audit   *audit.Logger
	policy  *policy.Engine
}

func New(s *store.Store, k *crypto.Keyring, d *detect.Engine, a *audit.Logger, p *policy.Engine) *Service {
	return &Service{store: s, keyring: k, engine: d, audit: a, policy: p}
}

type TokenizeInput struct {
	TenantID   string
	VaultID    string
	Value      string
	Field      string
	SubjectRef string
	Actor      string
	IP         string
	ExpiresAt  time.Time
}

type TokenizeOutput struct {
	Token   string `json:"token"`
	Field   string `json:"field"`
	Masked  string `json:"masked"`
	Type    string `json:"type"`
	Created bool   `json:"created"`
}

type TextInput struct {
	TenantID   string
	VaultID    string
	Text       string
	SubjectRef string
	Country    string
	Actor      string
	IP         string
}

type MatchOut struct {
	Type    string `json:"type"`
	Token   string `json:"token"`
	Masked  string `json:"masked"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Created bool   `json:"created"`
}

type TextOutput struct {
	Text    string     `json:"text"`
	Matches []MatchOut `json:"matches"`
}

type RevealInput struct {
	TenantID string
	Token    string
	Actor    string
	Role     string
	Purpose  string
	IP       string
}

type RevealOutput struct {
	Value string `json:"value"`
	Mask  string `json:"mask"`
	Field string `json:"field"`
}

func (s *Service) Tokenize(ctx context.Context, in TokenizeInput) (TokenizeOutput, error) {
	if strings.TrimSpace(in.Value) == "" {
		return TokenizeOutput{}, errors.New("value is required")
	}
	out, err := s.tokenize(in)
	if err != nil {
		return out, err
	}
	_, _ = s.audit.Append(in.TenantID, audit.Entry{
		Actor: in.Actor, Action: "tokenize", SubjectRef: in.SubjectRef, Token: out.Token,
		Decision: "allow", IP: in.IP,
		Metadata: map[string]any{"type": out.Type, "created": out.Created},
	})
	return out, nil
}

func (s *Service) tokenize(in TokenizeInput) (TokenizeOutput, error) {
	field := strings.TrimSpace(in.Field)
	if field == "" {
		field = "unknown"
	}
	token := s.keyring.DeterministicToken(in.TenantID, field, in.Value)
	masked := crypto.MaskForField(field, in.Value)
	ciphertext, err := s.keyring.Seal([]byte(in.Value), aad(in.TenantID, in.VaultID, field, token))
	if err != nil {
		return TokenizeOutput{}, err
	}
	expires := ""
	if !in.ExpiresAt.IsZero() {
		expires = in.ExpiresAt.UTC().Format(time.RFC3339)
	}
	v := store.Value{
		ID:         id.New(),
		TenantID:   in.TenantID,
		VaultID:    in.VaultID,
		Token:      token,
		TokenHash:  s.keyring.HashAPIKey(token),
		Field:      field,
		SubjectRef: in.SubjectRef,
		Ciphertext: ciphertext,
		KeyVersion: 1,
		Masked:     masked,
		ExpiresAt:  expires,
	}
	created, isNew, err := s.store.CreateValue(v)
	if err != nil {
		return TokenizeOutput{}, err
	}
	if isNew {
		_ = s.store.AddBlindIndex(created.ID, s.keyring.BlindIndex(in.TenantID, in.Value))
	}
	return TokenizeOutput{Token: created.Token, Field: field, Masked: created.Masked, Type: field, Created: isNew}, nil
}

func (s *Service) TokenizeText(ctx context.Context, in TextInput) (TextOutput, error) {
	matches := s.engine.Detect(in.Text, in.Country)
	if len(matches) == 0 {
		return TextOutput{Text: in.Text, Matches: []MatchOut{}}, nil
	}
	var b strings.Builder
	last := 0
	out := make([]MatchOut, 0, len(matches))
	for _, m := range matches {
		b.WriteString(in.Text[last:m.Start])
		t, err := s.tokenize(TokenizeInput{
			TenantID: in.TenantID, VaultID: in.VaultID, Value: m.Value,
			Field: m.Type, SubjectRef: in.SubjectRef,
		})
		if err != nil {
			return TextOutput{}, err
		}
		b.WriteString(t.Token)
		last = m.End
		out = append(out, MatchOut{
			Type: m.Type, Token: t.Token, Masked: t.Masked,
			Start: m.Start, End: m.End, Created: t.Created,
		})
	}
	b.WriteString(in.Text[last:])

	_, _ = s.audit.Append(in.TenantID, audit.Entry{
		Actor: in.Actor, Action: "tokenize_text", SubjectRef: in.SubjectRef,
		Decision: "allow", IP: in.IP,
		Metadata: map[string]any{"matches": len(out)},
	})
	return TextOutput{Text: b.String(), Matches: out}, nil
}

func (s *Service) Detect(text, country string) []detect.Match {
	return s.engine.Detect(text, country)
}

func (s *Service) Reveal(ctx context.Context, in RevealInput) (RevealOutput, error) {
	hash := s.keyring.HashAPIKey(in.Token)
	v, err := s.store.GetValueByTokenHash(in.TenantID, hash)
	if err != nil {
		return RevealOutput{}, ErrNotFound
	}
	deny := func(reason string) (RevealOutput, error) {
		_, _ = s.audit.Append(in.TenantID, audit.Entry{
			Actor: in.Actor, Action: "reveal", SubjectRef: v.SubjectRef, Token: in.Token,
			Decision: "deny", Reason: reason, IP: in.IP,
		})
		return RevealOutput{}, &Denied{Reason: reason}
	}
	if v.ErasedAt != "" {
		return deny("value erased")
	}
	if v.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, v.ExpiresAt); err == nil && time.Now().After(t) {
			return deny("value expired")
		}
	}
	decision, err := s.policy.Evaluate(ctx, policy.Request{
		TenantID: in.TenantID, VaultID: v.VaultID, Actor: in.Actor, Role: in.Role,
		Action: "reveal", Field: v.Field, Purpose: in.Purpose, IP: in.IP,
	})
	if err != nil {
		return RevealOutput{}, err
	}
	if !decision.Allow {
		return deny(decision.Reason)
	}
	plainBytes, err := s.keyring.Open(v.Ciphertext, aad(v.TenantID, v.VaultID, v.Field, v.Token))
	if err != nil {
		return RevealOutput{}, fmt.Errorf("decrypt: %w", err)
	}
	plain := string(plainBytes)
	value := plain
	mask := decision.Mask
	switch decision.Mask {
	case "none":
		value = plain
	case "full":
		value = strings.Repeat("•", len([]rune(plain)))
	default:
		value = crypto.Mask(plain, decision.Mask)
	}
	_, _ = s.audit.Append(in.TenantID, audit.Entry{
		Actor: in.Actor, Action: "reveal", SubjectRef: v.SubjectRef, Token: in.Token,
		Decision: "allow", Reason: decision.Reason, IP: in.IP,
		Metadata: map[string]any{"mask": decision.Mask, "policy": decision.RuleID},
	})
	return RevealOutput{Value: value, Mask: mask, Field: v.Field}, nil
}

func (s *Service) Erase(ctx context.Context, tenantID, token, actor, ip string) error {
	hash := s.keyring.HashAPIKey(token)
	if err := s.store.EraseValue(tenantID, hash); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	_, _ = s.audit.Append(tenantID, audit.Entry{
		Actor: actor, Action: "erase", Token: token, Decision: "allow", IP: ip,
	})
	return nil
}

func (s *Service) Lookup(ctx context.Context, tenantID, value, actor, ip string) ([]store.Value, error) {
	values, err := s.store.FindByBlindIndex(tenantID, s.keyring.BlindIndex(tenantID, value), 20)
	if err != nil {
		return nil, err
	}
	_, _ = s.audit.Append(tenantID, audit.Entry{
		Actor: actor, Action: "lookup", Decision: "allow", IP: ip,
		Metadata: map[string]any{"results": len(values)},
	})
	return values, nil
}

func (s *Service) ListValues(tenantID, subjectRef string, limit int) ([]store.Value, error) {
	return s.store.ListValues(tenantID, subjectRef, limit)
}

func (s *Service) Stats(tenantID string) (store.Stats, error) {
	return s.store.Stats(tenantID)
}

func aad(tenantID, vaultID, field, token string) []byte {
	return []byte(tenantID + "|" + vaultID + "|" + field + "|" + token)
}
