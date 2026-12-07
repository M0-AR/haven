package api

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/id"
	"github.com/M0-AR/haven/internal/store"
)

var rolePattern = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

func (s *Server) handleKeys(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	if key.Role != "owner" {
		writeErr(w, http.StatusForbidden, "owner role required")
		return
	}
	switch r.Method {
	case http.MethodGet:
		keys, err := s.store.ListAPIKeys(key.TenantID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"keys": keys, "count": len(keys)})
	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
			Role string `json:"role"`
		}
		if err := decode(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		req.Role = strings.ToLower(strings.TrimSpace(req.Role))
		if req.Name == "" {
			req.Name = "api key"
		}
		if req.Role == "" {
			req.Role = "member"
		}
		if !rolePattern.MatchString(req.Role) {
			writeErr(w, http.StatusBadRequest, "role must match [a-z0-9_-]{1,32}")
			return
		}
		raw, err := newAPIKey()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "cannot generate key")
			return
		}
		k := store.APIKey{
			ID: id.New(), TenantID: key.TenantID, Name: req.Name, Role: req.Role,
			KeyHash: s.keyring.HashAPIKey(raw), CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		}
		if err := s.store.CreateAPIKey(k); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		_, _ = s.audit.Append(key.TenantID, audit.Entry{
			Actor: key.Name, Action: "key_create", Decision: "allow", IP: remoteIP(r),
			Metadata: map[string]any{"key_id": k.ID, "role": k.Role, "name": k.Name},
		})
		writeJSON(w, http.StatusCreated, map[string]any{
			"key": raw, "id": k.ID, "name": k.Name, "role": k.Role, "created_at": k.CreatedAt,
		})
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleRevokeKey(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	if key.Role != "owner" {
		writeErr(w, http.StatusForbidden, "owner role required")
		return
	}
	keyID := strings.TrimSpace(r.PathValue("id"))
	if keyID == "" {
		writeErr(w, http.StatusBadRequest, "key id is required")
		return
	}
	ok, err := s.store.RevokeAPIKey(key.TenantID, keyID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "key not found")
		return
	}
	_, _ = s.audit.Append(key.TenantID, audit.Entry{
		Actor: key.Name, Action: "key_revoke", Decision: "allow", IP: remoteIP(r),
		Metadata: map[string]any{"key_id": keyID},
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": keyID})
}

func newAPIKey() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "hv_" + base64.RawURLEncoding.EncodeToString(b), nil
}
