package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/M0-AR/haven/internal/api"
	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/config"
	"github.com/M0-AR/haven/internal/crypto"
	"github.com/M0-AR/haven/internal/detect"
	"github.com/M0-AR/haven/internal/policy"
	"github.com/M0-AR/haven/internal/store"
	"github.com/M0-AR/haven/internal/vault"
)

func setup(t *testing.T) (*httptest.Server, *store.Store, *crypto.Keyring) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.CreateTenant("default", "Test"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateVault(store.Vault{ID: "default", TenantID: "default", Name: "Default", Country: "AE"}); err != nil {
		t.Fatal(err)
	}
	kr := crypto.New(bytes.Repeat([]byte{2}, 32))
	if err := st.CreatePolicy(store.Policy{
		ID: "p1", TenantID: "default", Name: "owners", Effect: "allow",
		Actions: []string{"reveal"}, Roles: []string{"owner"}, Mask: "none",
	}); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr: ":0", TenantID: "default", VaultID: "default", Org: "Test",
		Country: "AE", Version: "test", BootstrapToken: "boot_test",
	}
	engine := detect.New()
	auditLog := audit.New(st, kr)
	policyEngine := policy.New(st)
	vaultSvc := vault.New(st, kr, engine, auditLog, policyEngine)
	srv := httptest.NewServer(api.New(cfg, st, kr, engine, auditLog, vaultSvc, policyEngine).Handler())
	t.Cleanup(srv.Close)
	return srv, st, kr
}

func do(t *testing.T, srv *httptest.Server, method, path, body, token string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, b
}

func TestAuthAndTokenLifecycle(t *testing.T) {
	srv, _, _ := setup(t)

	status, _ := do(t, srv, "POST", "/v1/tokenize", `{"value":"a@b.com","field":"email"}`, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", status)
	}

	status, body := do(t, srv, "POST", "/v1/tokenize", `{"value":"sarah@example.com","field":"email","subject_ref":"c1"}`, "boot_test")
	if status != http.StatusOK {
		t.Fatalf("tokenize: %d %s", status, body)
	}
	var tok struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.Token == "" {
		t.Fatalf("bad token response: %s", body)
	}

	status, body = do(t, srv, "POST", "/v1/detokenize", `{"token":"`+tok.Token+`"}`, "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), "sarah@example.com") {
		t.Fatalf("reveal: %d %s", status, body)
	}

	status, body = do(t, srv, "GET", "/v1/audit/verify", "", "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("verify: %d %s", status, body)
	}

	status, body = do(t, srv, "POST", "/v1/detect", `{"text":"email a@b.com"}`, "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), "email") {
		t.Fatalf("detect: %d %s", status, body)
	}

	status, body = do(t, srv, "GET", "/v1/export", "", "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), "haven.export.v1") {
		t.Fatalf("export: %d %s", status, body)
	}
}

func TestMemberCannotReveal(t *testing.T) {
	srv, st, kr := setup(t)
	if err := st.CreateAPIKey(store.APIKey{
		ID: "k1", TenantID: "default", Name: "member", Role: "member",
		KeyHash: kr.HashAPIKey("hv_member"),
	}); err != nil {
		t.Fatal(err)
	}
	status, body := do(t, srv, "POST", "/v1/tokenize", `{"value":"a@b.com","field":"email"}`, "hv_member")
	if status != http.StatusOK {
		t.Fatalf("tokenize: %d %s", status, body)
	}
	var tok struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(body, &tok)
	status, body = do(t, srv, "POST", "/v1/detokenize", `{"token":"`+tok.Token+`"}`, "hv_member")
	if status != http.StatusForbidden {
		t.Fatalf("expected 403, got %d %s", status, body)
	}
}

func TestPublicEndpoints(t *testing.T) {
	srv, _, _ := setup(t)
	if status, _ := do(t, srv, "GET", "/healthz", "", ""); status != http.StatusOK {
		t.Fatalf("health: %d", status)
	}
	if status, _ := do(t, srv, "GET", "/v1/packs", "", ""); status != http.StatusOK {
		t.Fatalf("packs: %d", status)
	}
	status, body := do(t, srv, "GET", "/", "", "")
	if status != http.StatusOK || !strings.Contains(string(body), "Haven") {
		t.Fatalf("console: %d", status)
	}
}

func TestDSRLogsAndSimulation(t *testing.T) {
	srv, _, _ := setup(t)

	status, body := do(t, srv, "POST", "/v1/tokenize", `{"value":"dsr@example.com","field":"email","subject_ref":"c2"}`, "boot_test")
	if status != http.StatusOK {
		t.Fatalf("tokenize: %d %s", status, body)
	}

	status, body = do(t, srv, "GET", "/v1/subjects/c2", "", "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), `"count":1`) || strings.Contains(string(body), "dsr@example.com") {
		t.Fatalf("subject: %d %s", status, body)
	}

	status, body = do(t, srv, "POST", "/v1/logs/redact", `{"lines":["mail dsr@example.com"],"subject_ref":"c2"}`, "boot_test")
	if status != http.StatusOK || strings.Contains(string(body), "dsr@example.com") || !strings.Contains(string(body), "tok_email") {
		t.Fatalf("logs: %d %s", status, body)
	}

	status, body = do(t, srv, "POST", "/v1/policies/simulate", `{"action":"reveal","field":"email"}`, "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), `"allow":true`) {
		t.Fatalf("simulate: %d %s", status, body)
	}

	status, body = do(t, srv, "POST", "/v1/subjects/c2/erase", "", "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), `"erased":1`) {
		t.Fatalf("erase: %d %s", status, body)
	}
}

func TestAPIKeyManagement(t *testing.T) {
	srv, _, _ := setup(t)

	status, body := do(t, srv, "POST", "/v1/keys", `{"name":"ci","role":"member"}`, "boot_test")
	if status != http.StatusCreated {
		t.Fatalf("create key: %d %s", status, body)
	}
	var created struct {
		Key string `json:"key"`
		ID  string `json:"id"`
	}
	if err := json.Unmarshal(body, &created); err != nil || created.Key == "" || created.ID == "" {
		t.Fatalf("bad key response: %s", body)
	}

	status, body = do(t, srv, "GET", "/v1/keys", "", "boot_test")
	if status != http.StatusOK || !strings.Contains(string(body), created.ID) || strings.Contains(string(body), created.Key) {
		t.Fatalf("list keys: %d %s", status, body)
	}

	if status, _ = do(t, srv, "GET", "/v1/keys", "", created.Key); status != http.StatusForbidden {
		t.Fatalf("member list: expected 403, got %d", status)
	}

	if status, body = do(t, srv, "POST", "/v1/tokenize", `{"value":"a@b.com","field":"email"}`, created.Key); status != http.StatusOK {
		t.Fatalf("tokenize with new key: %d %s", status, body)
	}

	if status, _ = do(t, srv, "DELETE", "/v1/keys/"+created.ID, "", "boot_test"); status != http.StatusOK {
		t.Fatalf("revoke: %d", status)
	}

	if status, _ = do(t, srv, "POST", "/v1/tokenize", `{"value":"a@b.com","field":"email"}`, created.Key); status != http.StatusUnauthorized {
		t.Fatalf("revoked key: expected 401, got %d", status)
	}
}
