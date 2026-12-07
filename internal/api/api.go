package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/config"
	"github.com/M0-AR/haven/internal/crypto"
	"github.com/M0-AR/haven/internal/detect"
	"github.com/M0-AR/haven/internal/id"
	"github.com/M0-AR/haven/internal/policy"
	"github.com/M0-AR/haven/internal/store"
	"github.com/M0-AR/haven/internal/vault"
	"github.com/M0-AR/haven/web"
)

type Server struct {
	cfg     *config.Config
	store   *store.Store
	keyring *crypto.Keyring
	detect  *detect.Engine
	audit   *audit.Logger
	vault   *vault.Service
	policy  *policy.Engine
	ai      *Gateway
	mux     *http.ServeMux
	started time.Time
}

func New(cfg *config.Config, st *store.Store, k *crypto.Keyring, d *detect.Engine, a *audit.Logger, v *vault.Service, p *policy.Engine) *Server {
	s := &Server{
		cfg: cfg, store: st, keyring: k, detect: d, audit: a, vault: v, policy: p,
		mux: http.NewServeMux(), started: time.Now(),
	}
	if cfg.OpenAIKey != "" || cfg.AnthropicKey != "" {
		s.ai = NewGateway(cfg, d, a)
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.recoverer(s.cors(s.mux))
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /v1/packs", s.handlePacks)
	s.mux.HandleFunc("GET /v1/packs/{code}", s.handlePackDetail)

	s.mux.HandleFunc("POST /v1/tokenize", s.authed(s.handleTokenize))
	s.mux.HandleFunc("POST /v1/tokenize/text", s.authed(s.handleTokenizeText))
	s.mux.HandleFunc("POST /v1/detect", s.authed(s.handleDetect))
	s.mux.HandleFunc("POST /v1/detokenize", s.authed(s.handleReveal))
	s.mux.HandleFunc("POST /v1/values/query", s.authed(s.handleLookup))
	s.mux.HandleFunc("POST /v1/values/erase", s.authed(s.handleErase))
	s.mux.HandleFunc("GET /v1/values", s.authed(s.handleValues))
	s.mux.HandleFunc("GET /v1/audit", s.authed(s.handleAudit))
	s.mux.HandleFunc("GET /v1/audit/verify", s.authed(s.handleVerify))
	s.mux.HandleFunc("POST /v1/audit/checkpoint", s.authed(s.handleCheckpoint))
	s.mux.HandleFunc("GET /v1/policies", s.authed(s.handlePolicies))
	s.mux.HandleFunc("POST /v1/policies", s.authed(s.handlePolicies))
	s.mux.HandleFunc("DELETE /v1/policies/{id}", s.authed(s.handleDeletePolicy))
	s.mux.HandleFunc("GET /v1/stats", s.authed(s.handleStats))
	s.mux.HandleFunc("GET /v1/flows", s.authed(s.handleFlows))
	s.mux.HandleFunc("POST /v1/flows", s.authed(s.handleCreateFlow))
	s.mux.HandleFunc("POST /v1/policies/simulate", s.authed(s.handlePolicySimulate))
	s.mux.HandleFunc("POST /v1/logs/redact", s.authed(s.handleLogsRedact))
	s.mux.HandleFunc("GET /v1/subjects/{ref}", s.authed(s.handleSubject))
	s.mux.HandleFunc("POST /v1/subjects/{ref}/erase", s.authed(s.handleSubjectErase))
	s.mux.HandleFunc("GET /v1/subjects/{ref}/export", s.authed(s.handleSubjectExport))
	s.mux.HandleFunc("GET /v1/export", s.authed(s.handleExport))
	s.mux.HandleFunc("GET /v1/me", s.authed(s.handleMe))
	s.mux.HandleFunc("GET /v1/keys", s.authed(s.handleKeys))
	s.mux.HandleFunc("POST /v1/keys", s.authed(s.handleKeys))
	s.mux.HandleFunc("DELETE /v1/keys/{id}", s.authed(s.handleRevokeKey))
	s.mux.HandleFunc("POST /v1/ai/chat/completions", s.authed(s.handleAIChat))
	s.mux.HandleFunc("POST /v1/chat/completions", s.authed(s.handleAIChat))

	s.mux.HandleFunc("GET /", s.handleConsole)
}

func (s *Server) authed(h func(http.ResponseWriter, *http.Request, store.APIKey)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, err := s.authenticate(r)
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}
		h(w, r, key)
	}
}

func (s *Server) authenticate(r *http.Request) (store.APIKey, error) {
	token := ""
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		token = strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if token == "" {
		token = strings.TrimSpace(r.Header.Get("X-API-Key"))
	}
	if token == "" {
		return store.APIKey{}, errors.New("missing API key")
	}
	if s.cfg.BootstrapToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.BootstrapToken)) == 1 {
		return store.APIKey{ID: "bootstrap", TenantID: s.cfg.TenantID, Name: "bootstrap", Role: "owner"}, nil
	}
	k, err := s.store.FindAPIKey(s.keyring.HashAPIKey(token))
	if err != nil {
		return store.APIKey{}, errors.New("invalid API key")
	}
	return k, nil
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "version": s.cfg.Version,
		"uptime_seconds": int(time.Since(s.started).Seconds()),
	})
}

func (s *Server) handlePacks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"packs": detect.Packs})
}

func (s *Server) handleTokenize(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Value      string `json:"value"`
		Field      string `json:"field"`
		SubjectRef string `json:"subject_ref"`
		VaultID    string `json:"vault_id"`
		ExpiresAt  string `json:"expires_at"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var exp time.Time
	if req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, req.ExpiresAt)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "expires_at must be RFC3339")
			return
		}
		exp = t
	}
	vaultID := req.VaultID
	if vaultID == "" {
		vaultID = s.cfg.VaultID
	}
	out, err := s.vault.Tokenize(r.Context(), vault.TokenizeInput{
		TenantID: key.TenantID, VaultID: vaultID, Value: req.Value, Field: req.Field,
		SubjectRef: req.SubjectRef, Actor: key.Name, IP: remoteIP(r), ExpiresAt: exp,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleTokenizeText(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Text       string `json:"text"`
		SubjectRef string `json:"subject_ref"`
		Country    string `json:"country"`
		VaultID    string `json:"vault_id"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeErr(w, http.StatusBadRequest, "text is required")
		return
	}
	country := req.Country
	if country == "" {
		country = s.cfg.Country
	}
	vaultID := req.VaultID
	if vaultID == "" {
		vaultID = s.cfg.VaultID
	}
	out, err := s.vault.TokenizeText(r.Context(), vault.TextInput{
		TenantID: key.TenantID, VaultID: vaultID, Text: req.Text,
		SubjectRef: req.SubjectRef, Country: country, Actor: key.Name, IP: remoteIP(r),
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"text": out.Text, "matches": out.Matches, "count": len(out.Matches),
	})
}

func (s *Server) handleDetect(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Text    string `json:"text"`
		Country string `json:"country"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	country := req.Country
	if country == "" {
		country = s.cfg.Country
	}
	matches := s.detect.Detect(req.Text, country)
	_, _ = s.audit.Append(key.TenantID, audit.Entry{
		Actor: key.Name, Action: "detect", Decision: "allow", IP: remoteIP(r),
		Metadata: map[string]any{"matches": len(matches), "country": country},
	})
	writeJSON(w, http.StatusOK, map[string]any{"matches": matches, "count": len(matches), "country": country})
}

func (s *Server) handleReveal(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Token   string `json:"token"`
		Purpose string `json:"purpose"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	out, err := s.vault.Reveal(r.Context(), vault.RevealInput{
		TenantID: key.TenantID, Token: req.Token, Actor: key.Name, Role: key.Role,
		Purpose: req.Purpose, IP: remoteIP(r),
	})
	if err != nil {
		var denied *vault.Denied
		if errors.As(err, &denied) {
			writeErr(w, http.StatusForbidden, denied.Reason)
			return
		}
		if errors.Is(err, vault.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "token not found")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"value": out.Value, "mask": out.Mask, "field": out.Field, "decision": "allow",
	})
}

func (s *Server) handleErase(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Token string `json:"token"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.vault.Erase(r.Context(), key.TenantID, req.Token, key.Name, remoteIP(r)); err != nil {
		if errors.Is(err, vault.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "token not found")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLookup(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Value string `json:"value"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	values, err := s.vault.Lookup(r.Context(), key.TenantID, req.Value, key.Name, remoteIP(r))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"values": values, "count": len(values)})
}

func (s *Server) handleValues(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	values, err := s.store.ListValues(key.TenantID, q.Get("subject_ref"), limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"values": values, "count": len(values)})
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	events, err := s.store.ListAudit(key.TenantID, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events, "count": len(events)})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	res, err := s.audit.Verify(key.TenantID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleCheckpoint(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	cp, err := s.audit.Checkpoint(key.TenantID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cp)
}

type policyReq struct {
	Name       string   `json:"name"`
	Effect     string   `json:"effect"`
	VaultID    string   `json:"vault_id"`
	Actions    []string `json:"actions"`
	Roles      []string `json:"roles"`
	Purposes   []string `json:"purposes"`
	Fields     []string `json:"fields"`
	Mask       string   `json:"mask"`
	MaxPerHour int      `json:"max_per_hour"`
	TimeStart  string   `json:"time_start"`
	TimeEnd    string   `json:"time_end"`
	Timezone   string   `json:"timezone"`
	Networks   []string `json:"networks"`
}

func (s *Server) handlePolicies(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	switch r.Method {
	case http.MethodGet:
		list, err := s.store.ListPolicies(key.TenantID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"policies": list, "count": len(list)})
	case http.MethodPost:
		var req policyReq
		if err := decode(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.Effect != "allow" && req.Effect != "deny" {
			writeErr(w, http.StatusBadRequest, "effect must be allow or deny")
			return
		}
		if req.Name == "" {
			req.Name = "policy"
		}
		if req.Mask == "" {
			req.Mask = "none"
		}
		p := store.Policy{
			ID: id.New(), TenantID: key.TenantID, VaultID: req.VaultID, Name: req.Name,
			Effect: req.Effect, Actions: req.Actions, Roles: req.Roles, Purposes: req.Purposes,
			Fields: req.Fields, Mask: req.Mask, MaxPerHour: req.MaxPerHour,
			TimeStart: req.TimeStart, TimeEnd: req.TimeEnd, Timezone: req.Timezone,
			Networks: req.Networks, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		}
		if err := s.store.CreatePolicy(p); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		_, _ = s.audit.Append(key.TenantID, audit.Entry{
			Actor: key.Name, Action: "policy_create", Decision: "allow", IP: remoteIP(r),
			Metadata: map[string]any{"policy": p.Name, "effect": p.Effect},
		})
		writeJSON(w, http.StatusCreated, p)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleDeletePolicy(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	pid := r.PathValue("id")
	if err := s.store.DeletePolicy(key.TenantID, pid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "policy not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.audit.Append(key.TenantID, audit.Entry{
		Actor: key.Name, Action: "policy_delete", Decision: "allow", IP: remoteIP(r),
		Metadata: map[string]any{"policy_id": pid},
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	st, err := s.vault.Stats(key.TenantID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"values": st.Values, "reveals": st.Reveals, "refusals": st.Refusals,
		"events": st.Events, "flows": st.Flows, "policies": st.Policies,
		"version": s.cfg.Version, "country": s.cfg.Country, "org": s.cfg.Org,
	})
}

func (s *Server) handleFlows(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	flows, err := s.store.ListFlows(key.TenantID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if flows == nil {
		flows = []store.Flow{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"flows": flows, "count": len(flows)})
}

type exportBundle struct {
	Format     string             `json:"format"`
	ExportedAt string             `json:"exported_at"`
	Tenant     store.Tenant       `json:"tenant"`
	Vaults     []store.Vault      `json:"vaults"`
	Values     []store.Value      `json:"values"`
	Policies   []store.Policy     `json:"policies"`
	Flows      []store.Flow       `json:"flows"`
	Audit      []store.AuditEvent `json:"audit"`
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	tenant, _ := s.store.GetTenant(key.TenantID)
	vaults, _ := s.store.ListVaults(key.TenantID)
	values, err := s.store.AllValues(key.TenantID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	policies, _ := s.store.ListPolicies(key.TenantID)
	flows, _ := s.store.ListFlows(key.TenantID)
	events, _ := s.store.AllAudit(key.TenantID)
	bundle := exportBundle{
		Format: "haven.export.v1", ExportedAt: time.Now().UTC().Format(time.RFC3339),
		Tenant: tenant, Vaults: vaults, Values: values, Policies: policies, Flows: flows, Audit: events,
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="haven-export.json"`)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(bundle)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	tenant, err := s.store.GetTenant(key.TenantID)
	if err != nil {
		tenant = store.Tenant{ID: key.TenantID, Name: s.cfg.Org}
	}
	pack, _ := detect.PackFor(s.cfg.Country)
	writeJSON(w, http.StatusOK, map[string]any{
		"tenant": tenant, "org": s.cfg.Org, "country": s.cfg.Country,
		"vault_id": s.cfg.VaultID, "pack": pack,
		"key":     map[string]any{"id": key.ID, "name": key.Name, "role": key.Role},
		"version": s.cfg.Version,
	})
}

func (s *Server) handleAIChat(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	if s.ai == nil {
		writeErr(w, http.StatusServiceUnavailable, "AI gateway not configured: set OPENAI_API_KEY or ANTHROPIC_API_KEY")
		return
	}
	s.ai.Chat(w, r, key)
}

func (s *Server) handleConsole(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(web.Index)
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-API-Key")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeErr(w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func remoteIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
