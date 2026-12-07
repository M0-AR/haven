package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/detect"
	"github.com/M0-AR/haven/internal/id"
	"github.com/M0-AR/haven/internal/policy"
	"github.com/M0-AR/haven/internal/store"
	"github.com/M0-AR/haven/internal/vault"
)

// handleSubject returns every masked value and every audit event attached to a
// data subject. This is the read side of a DSAR without exposing plaintext.
func (s *Server) handleSubject(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	ref := strings.TrimSpace(r.PathValue("ref"))
	if ref == "" {
		writeErr(w, http.StatusBadRequest, "subject reference is required")
		return
	}
	values, err := s.store.ListValues(key.TenantID, ref, 500)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	events, err := s.store.ListAuditBySubject(key.TenantID, ref, 500)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"subject_ref": ref, "values": values, "count": len(values), "audit": events,
	})
}

// handleSubjectErase removes the ability to reveal every value for a subject.
// The audit chain keeps the evidence that the erasure happened.
func (s *Server) handleSubjectErase(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	ref := strings.TrimSpace(r.PathValue("ref"))
	if ref == "" {
		writeErr(w, http.StatusBadRequest, "subject reference is required")
		return
	}
	n, err := s.store.EraseSubject(key.TenantID, ref)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.audit.Append(key.TenantID, audit.Entry{
		Actor: key.Name, Action: "subject_erase", SubjectRef: ref, Decision: "allow",
		IP: remoteIP(r), Metadata: map[string]any{"values": n},
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "subject_ref": ref, "erased": n})
}

func (s *Server) handleSubjectExport(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	ref := strings.TrimSpace(r.PathValue("ref"))
	values, err := s.store.ListValues(key.TenantID, ref, 500)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	events, _ := s.store.ListAuditBySubject(key.TenantID, ref, 500)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="subject-`+safeName(ref)+`.json"`)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]any{
		"format": "haven.subject-export.v1", "exported_at": time.Now().UTC().Format(time.RFC3339),
		"subject_ref": ref, "values": values, "audit": events,
	})
}

// handleLogsRedact is the log egress path: every line is scanned and tokenized
// before a log processor or SIEM sees it.
func (s *Server) handleLogsRedact(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Lines      []string `json:"lines"`
		SubjectRef string   `json:"subject_ref"`
		Country    string   `json:"country"`
		VaultID    string   `json:"vault_id"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.Lines) == 0 {
		writeErr(w, http.StatusBadRequest, "lines is required")
		return
	}
	if len(req.Lines) > 1000 {
		writeErr(w, http.StatusBadRequest, "at most 1000 lines per request")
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
	out := make([]string, 0, len(req.Lines))
	total := 0
	for _, line := range req.Lines {
		res, err := s.vault.TokenizeText(r.Context(), vault.TextInput{
			TenantID: key.TenantID, VaultID: vaultID, Text: line,
			SubjectRef: req.SubjectRef, Country: country, Actor: key.Name, IP: remoteIP(r),
		})
		if err != nil {
			writeErr(w, http.StatusBadGateway, "redaction failed closed: "+err.Error())
			return
		}
		out = append(out, res.Text)
		total += len(res.Matches)
	}
	_, _ = s.audit.Append(key.TenantID, audit.Entry{
		Actor: key.Name, Action: "logs_redact", SubjectRef: req.SubjectRef, Decision: "allow",
		IP: remoteIP(r), Metadata: map[string]any{"lines": len(out), "matches": total},
	})
	writeJSON(w, http.StatusOK, map[string]any{"lines": out, "count": total, "line_count": len(out)})
}

func (s *Server) handleCreateFlow(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Name        string `json:"name"`
		Source      string `json:"source"`
		Destination string `json:"destination"`
		Status      string `json:"status"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" || req.Source == "" || req.Destination == "" {
		writeErr(w, http.StatusBadRequest, "name, source and destination are required")
		return
	}
	if req.Status == "" {
		req.Status = "unknown"
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	f := store.Flow{
		ID: id.New(), TenantID: key.TenantID, Name: req.Name, Source: req.Source,
		Destination: req.Destination, Status: req.Status, LastSeen: now, CreatedAt: now,
	}
	if err := s.store.CreateFlow(f); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.audit.Append(key.TenantID, audit.Entry{
		Actor: key.Name, Action: "flow_create", Decision: "allow", IP: remoteIP(r),
		Metadata: map[string]any{"flow": f.Name, "destination": f.Destination},
	})
	writeJSON(w, http.StatusCreated, f)
}

// handlePolicySimulate answers "would this be allowed?" without incrementing
// rate limits or touching the audit chain.
func (s *Server) handlePolicySimulate(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	var req struct {
		Action  string `json:"action"`
		Field   string `json:"field"`
		Role    string `json:"role"`
		Purpose string `json:"purpose"`
		IP      string `json:"ip"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Action == "" {
		req.Action = "reveal"
	}
	if req.Role == "" {
		req.Role = key.Role
	}
	if req.IP == "" {
		req.IP = remoteIP(r)
	}
	d, err := s.policy.Simulate(r.Context(), policy.Request{
		TenantID: key.TenantID, VaultID: s.cfg.VaultID, Actor: key.Name, Role: req.Role,
		Action: req.Action, Field: req.Field, Purpose: req.Purpose, IP: req.IP,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handlePacksDetail returns one pack by code.
func (s *Server) handlePackDetail(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	p, ok := detect.PackFor(code)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown country pack")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		return "subject"
	}
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}
