package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/M0-AR/haven/internal/crypto"
	"github.com/M0-AR/haven/internal/id"
	"github.com/M0-AR/haven/internal/store"
)

type Logger struct {
	store   *store.Store
	keyring *crypto.Keyring
	mu      sync.Mutex
}

func New(s *store.Store, k *crypto.Keyring) *Logger {
	return &Logger{store: s, keyring: k}
}

type Entry struct {
	Actor      string
	Action     string
	SubjectRef string
	Token      string
	Decision   string
	Reason     string
	IP         string
	Metadata   map[string]any
}

type VerifyResult struct {
	OK       bool   `json:"ok"`
	Count    int    `json:"count"`
	BrokenAt int64  `json:"broken_at,omitempty"`
	Message  string `json:"message"`
}

type Checkpoint struct {
	TenantID  string `json:"tenant_id"`
	Seq       int64  `json:"seq"`
	Count     int    `json:"count"`
	Hash      string `json:"hash"`
	SignedAt  string `json:"signed_at"`
	Signature string `json:"signature"`
}

type payload struct {
	ID         string `json:"id"`
	TenantID   string `json:"tenant_id"`
	Seq        int64  `json:"seq"`
	TS         string `json:"ts"`
	Actor      string `json:"actor"`
	Action     string `json:"action"`
	SubjectRef string `json:"subject_ref"`
	Token      string `json:"token"`
	Decision   string `json:"decision"`
	Reason     string `json:"reason"`
	IP         string `json:"ip"`
	Metadata   string `json:"metadata"`
	PrevHash   string `json:"prev_hash"`
}

func Hash(e store.AuditEvent) string {
	p := payload{
		ID: e.ID, TenantID: e.TenantID, Seq: e.Seq, TS: e.TS, Actor: e.Actor,
		Action: e.Action, SubjectRef: e.SubjectRef, Token: e.Token,
		Decision: e.Decision, Reason: e.Reason, IP: e.IP, Metadata: e.Metadata,
		PrevHash: e.PrevHash,
	}
	b, _ := json.Marshal(p)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (l *Logger) Append(tenantID string, e Entry) (store.AuditEvent, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	seq, prev, err := l.store.LastAudit(tenantID)
	if err != nil {
		return store.AuditEvent{}, err
	}
	meta := ""
	if len(e.Metadata) > 0 {
		b, err := json.Marshal(e.Metadata)
		if err != nil {
			return store.AuditEvent{}, err
		}
		meta = string(b)
	}
	ev := store.AuditEvent{
		ID:         id.New(),
		TenantID:   tenantID,
		Seq:        seq + 1,
		TS:         time.Now().UTC().Format(time.RFC3339Nano),
		Actor:      e.Actor,
		Action:     e.Action,
		SubjectRef: e.SubjectRef,
		Token:      e.Token,
		Decision:   e.Decision,
		Reason:     e.Reason,
		IP:         e.IP,
		Metadata:   meta,
		PrevHash:   prev,
	}
	ev.Hash = Hash(ev)
	if err := l.store.InsertAudit(ev); err != nil {
		return store.AuditEvent{}, err
	}
	return ev, nil
}

func (l *Logger) Verify(tenantID string) (VerifyResult, error) {
	events, err := l.store.AllAudit(tenantID)
	if err != nil {
		return VerifyResult{}, err
	}
	prev := "0000000000000000000000000000000000000000000000000000000000000000"
	for i, e := range events {
		if e.PrevHash != prev {
			return VerifyResult{OK: false, Count: len(events), BrokenAt: e.Seq, Message: "previous hash mismatch"}, nil
		}
		if e.Seq != int64(i+1) {
			return VerifyResult{OK: false, Count: len(events), BrokenAt: e.Seq, Message: "sequence gap"}, nil
		}
		if Hash(e) != e.Hash {
			return VerifyResult{OK: false, Count: len(events), BrokenAt: e.Seq, Message: "event hash mismatch"}, nil
		}
		prev = e.Hash
	}
	return VerifyResult{OK: true, Count: len(events), Message: fmt.Sprintf("%d events verified", len(events))}, nil
}

func (l *Logger) Checkpoint(tenantID string) (Checkpoint, error) {
	seq, hash, err := l.store.LastAudit(tenantID)
	if err != nil {
		return Checkpoint{}, err
	}
	events, err := l.store.AllAudit(tenantID)
	if err != nil {
		return Checkpoint{}, err
	}
	cp := Checkpoint{
		TenantID: tenantID,
		Seq:      seq,
		Count:    len(events),
		Hash:     hash,
		SignedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	cp.Signature = l.keyring.Sign([]byte(checkpointMessage(cp)))
	return cp, nil
}

func (l *Logger) VerifyCheckpoint(cp Checkpoint) bool {
	return l.keyring.Sign([]byte(checkpointMessage(cp))) == cp.Signature
}

func checkpointMessage(cp Checkpoint) string {
	return cp.TenantID + "|" + strconv.FormatInt(cp.Seq, 10) + "|" + cp.Hash
}
