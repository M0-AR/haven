package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
}

type Tenant struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type APIKey struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	Name      string `json:"name"`
	KeyHash   string `json:"-"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
	RevokedAt string `json:"revoked_at,omitempty"`
}

type Vault struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	Name      string `json:"name"`
	Country   string `json:"country"`
	CreatedAt string `json:"created_at"`
}

type Value struct {
	ID         string `json:"id"`
	TenantID   string `json:"tenant_id"`
	VaultID    string `json:"vault_id"`
	Token      string `json:"token"`
	TokenHash  string `json:"-"`
	Field      string `json:"field"`
	SubjectRef string `json:"subject_ref"`
	Ciphertext string `json:"-"`
	KeyVersion int    `json:"key_version"`
	Masked     string `json:"masked"`
	CreatedAt  string `json:"created_at"`
	ExpiresAt  string `json:"expires_at,omitempty"`
	ErasedAt   string `json:"erased_at,omitempty"`
}

type AuditEvent struct {
	ID         string `json:"id"`
	TenantID   string `json:"tenant_id"`
	Seq        int64  `json:"seq"`
	TS         string `json:"ts"`
	Actor      string `json:"actor"`
	Action     string `json:"action"`
	SubjectRef string `json:"subject_ref,omitempty"`
	Token      string `json:"token,omitempty"`
	Decision   string `json:"decision"`
	Reason     string `json:"reason,omitempty"`
	IP         string `json:"ip,omitempty"`
	Metadata   string `json:"metadata,omitempty"`
	PrevHash   string `json:"prev_hash"`
	Hash       string `json:"hash"`
}

type Policy struct {
	ID         string   `json:"id"`
	TenantID   string   `json:"tenant_id"`
	VaultID    string   `json:"vault_id,omitempty"`
	Name       string   `json:"name"`
	Effect     string   `json:"effect"`
	Actions    []string `json:"actions"`
	Roles      []string `json:"roles"`
	Purposes   []string `json:"purposes"`
	Fields     []string `json:"fields"`
	Mask       string   `json:"mask"`
	MaxPerHour int      `json:"max_per_hour"`
	TimeStart  string   `json:"time_start,omitempty"`
	TimeEnd    string   `json:"time_end,omitempty"`
	Timezone   string   `json:"timezone,omitempty"`
	Networks   []string `json:"networks"`
	CreatedAt  string   `json:"created_at"`
}

type Flow struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	Name        string `json:"name"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Status      string `json:"status"`
	LastSeen    string `json:"last_seen,omitempty"`
	CreatedAt   string `json:"created_at"`
}

type Stats struct {
	Values   int64 `json:"values"`
	Reveals  int64 `json:"reveals"`
	Refusals int64 `json:"refusals"`
	Events   int64 `json:"events"`
	Flows    int64 `json:"flows"`
	Policies int64 `json:"policies"`
}

const schema = `
PRAGMA journal_mode=WAL;
PRAGMA foreign_keys=ON;

CREATE TABLE IF NOT EXISTS tenants (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS api_keys (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  name TEXT NOT NULL,
  key_hash TEXT NOT NULL UNIQUE,
  role TEXT NOT NULL DEFAULT 'member',
  created_at TEXT NOT NULL,
  revoked_at TEXT
);

CREATE TABLE IF NOT EXISTS vaults (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  name TEXT NOT NULL,
  country TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS vault_values (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  vault_id TEXT NOT NULL,
  token TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  field TEXT NOT NULL,
  subject_ref TEXT,
  ciphertext TEXT NOT NULL,
  key_version INTEGER NOT NULL DEFAULT 1,
  masked TEXT,
  created_at TEXT NOT NULL,
  expires_at TEXT,
  erased_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_values_subject ON vault_values(tenant_id, subject_ref);
CREATE INDEX IF NOT EXISTS idx_values_vault ON vault_values(tenant_id, vault_id);

CREATE TABLE IF NOT EXISTS blind_index (
  value_id TEXT NOT NULL,
  index_hash TEXT NOT NULL,
  PRIMARY KEY (value_id, index_hash)
);
CREATE INDEX IF NOT EXISTS idx_blind_hash ON blind_index(index_hash);

CREATE TABLE IF NOT EXISTS policies (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  vault_id TEXT,
  name TEXT NOT NULL,
  effect TEXT NOT NULL,
  actions TEXT NOT NULL,
  roles TEXT NOT NULL,
  purposes TEXT NOT NULL,
  fields TEXT NOT NULL,
  mask TEXT NOT NULL DEFAULT 'none',
  max_per_hour INTEGER NOT NULL DEFAULT 0,
  time_start TEXT,
  time_end TEXT,
  timezone TEXT,
  networks TEXT NOT NULL DEFAULT '[]',
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS audit_events (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  seq INTEGER NOT NULL,
  ts TEXT NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  subject_ref TEXT,
  token TEXT,
  decision TEXT NOT NULL,
  reason TEXT,
  ip TEXT,
  metadata TEXT,
  prev_hash TEXT NOT NULL,
  hash TEXT NOT NULL,
  UNIQUE(tenant_id, seq)
);
CREATE INDEX IF NOT EXISTS idx_audit_tenant_seq ON audit_events(tenant_id, seq);

CREATE TABLE IF NOT EXISTS reveal_counters (
  tenant_id TEXT NOT NULL,
  actor TEXT NOT NULL,
  hour_bucket TEXT NOT NULL,
  count INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (tenant_id, actor, hour_bucket)
);

CREATE TABLE IF NOT EXISTS flows (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  name TEXT NOT NULL,
  source TEXT NOT NULL,
  destination TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'unknown',
  last_seen TEXT,
  created_at TEXT NOT NULL
);
`

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (s *Store) CreateTenant(id, name string) error {
	_, err := s.db.Exec(`INSERT INTO tenants(id, name, created_at) VALUES(?,?,?)`, id, name, now())
	return err
}

func (s *Store) GetTenant(id string) (Tenant, error) {
	var t Tenant
	err := s.db.QueryRow(`SELECT id, name, created_at FROM tenants WHERE id=?`, id).Scan(&t.ID, &t.Name, &t.CreatedAt)
	return t, err
}

func (s *Store) CountTenants() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM tenants`).Scan(&n)
	return n, err
}

func (s *Store) CreateAPIKey(k APIKey) error {
	_, err := s.db.Exec(`INSERT INTO api_keys(id, tenant_id, name, key_hash, role, created_at) VALUES(?,?,?,?,?,?)`,
		k.ID, k.TenantID, k.Name, k.KeyHash, k.Role, now())
	return err
}

func (s *Store) FindAPIKey(hash string) (APIKey, error) {
	var k APIKey
	var revoked sql.NullString
	err := s.db.QueryRow(`SELECT id, tenant_id, name, key_hash, role, created_at, revoked_at FROM api_keys WHERE key_hash=?`, hash).
		Scan(&k.ID, &k.TenantID, &k.Name, &k.KeyHash, &k.Role, &k.CreatedAt, &revoked)
	if err != nil {
		return k, err
	}
	if revoked.Valid {
		return k, errors.New("api key revoked")
	}
	return k, nil
}

func (s *Store) ListAPIKeys(tenantID string) ([]APIKey, error) {
	rows, err := s.db.Query(`SELECT id, tenant_id, name, role, created_at, COALESCE(revoked_at,'') FROM api_keys WHERE tenant_id=? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []APIKey
	for rows.Next() {
		var k APIKey
		if err := rows.Scan(&k.ID, &k.TenantID, &k.Name, &k.Role, &k.CreatedAt, &k.RevokedAt); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (s *Store) RevokeAPIKey(tenantID, id string) (bool, error) {
	res, err := s.db.Exec(`UPDATE api_keys SET revoked_at=? WHERE id=? AND tenant_id=? AND revoked_at IS NULL`, now(), id, tenantID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) CreateVault(v Vault) error {
	_, err := s.db.Exec(`INSERT INTO vaults(id, tenant_id, name, country, created_at) VALUES(?,?,?,?,?)`,
		v.ID, v.TenantID, v.Name, v.Country, now())
	return err
}

func (s *Store) GetVault(tenantID, id string) (Vault, error) {
	var v Vault
	err := s.db.QueryRow(`SELECT id, tenant_id, name, country, created_at FROM vaults WHERE tenant_id=? AND id=?`, tenantID, id).
		Scan(&v.ID, &v.TenantID, &v.Name, &v.Country, &v.CreatedAt)
	return v, err
}

func (s *Store) ListVaults(tenantID string) ([]Vault, error) {
	rows, err := s.db.Query(`SELECT id, tenant_id, name, country, created_at FROM vaults WHERE tenant_id=? ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Vault
	for rows.Next() {
		var v Vault
		if err := rows.Scan(&v.ID, &v.TenantID, &v.Name, &v.Country, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) CreateValue(v Value) (Value, bool, error) {
	expires := nullable(v.ExpiresAt)
	res, err := s.db.Exec(`INSERT OR IGNORE INTO vault_values
		(id, tenant_id, vault_id, token, token_hash, field, subject_ref, ciphertext, key_version, masked, created_at, expires_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		v.ID, v.TenantID, v.VaultID, v.Token, v.TokenHash, v.Field, v.SubjectRef, v.Ciphertext, v.KeyVersion, v.Masked, now(), expires)
	if err != nil {
		return v, false, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		existing, err := s.GetValueByTokenHash(v.TenantID, v.TokenHash)
		return existing, false, err
	}
	return v, true, nil
}

func (s *Store) GetValueByTokenHash(tenantID, hash string) (Value, error) {
	var v Value
	var expires, erased sql.NullString
	err := s.db.QueryRow(`SELECT id, tenant_id, vault_id, token, token_hash, field, COALESCE(subject_ref,''), ciphertext,
		key_version, COALESCE(masked,''), created_at, expires_at, erased_at
		FROM vault_values WHERE tenant_id=? AND token_hash=?`, tenantID, hash).
		Scan(&v.ID, &v.TenantID, &v.VaultID, &v.Token, &v.TokenHash, &v.Field, &v.SubjectRef, &v.Ciphertext,
			&v.KeyVersion, &v.Masked, &v.CreatedAt, &expires, &erased)
	if expires.Valid {
		v.ExpiresAt = expires.String
	}
	if erased.Valid {
		v.ErasedAt = erased.String
	}
	return v, err
}

func (s *Store) ListValues(tenantID, subjectRef string, limit int) ([]Value, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	q := `SELECT id, tenant_id, vault_id, token, token_hash, field, COALESCE(subject_ref,''), key_version,
		COALESCE(masked,''), created_at, expires_at, erased_at FROM vault_values WHERE tenant_id=?`
	args := []any{tenantID}
	if subjectRef != "" {
		q += ` AND subject_ref=?`
		args = append(args, subjectRef)
	}
	q += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Value
	for rows.Next() {
		var v Value
		var expires, erased sql.NullString
		if err := rows.Scan(&v.ID, &v.TenantID, &v.VaultID, &v.Token, &v.TokenHash, &v.Field, &v.SubjectRef,
			&v.KeyVersion, &v.Masked, &v.CreatedAt, &expires, &erased); err != nil {
			return nil, err
		}
		if expires.Valid {
			v.ExpiresAt = expires.String
		}
		if erased.Valid {
			v.ErasedAt = erased.String
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) EraseSubject(tenantID, subjectRef string) (int64, error) {
	res, err := s.db.Exec(`UPDATE vault_values SET erased_at=?, ciphertext='' WHERE tenant_id=? AND subject_ref=? AND erased_at IS NULL`,
		now(), tenantID, subjectRef)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) ListAuditBySubject(tenantID, subjectRef string, limit int) ([]AuditEvent, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.Query(`SELECT id, tenant_id, seq, ts, actor, action, COALESCE(subject_ref,''), COALESCE(token,''),
		decision, COALESCE(reason,''), COALESCE(ip,''), COALESCE(metadata,''), prev_hash, hash
		FROM audit_events WHERE tenant_id=? AND subject_ref=? ORDER BY seq DESC LIMIT ?`, tenantID, subjectRef, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEvent
	for rows.Next() {
		var e AuditEvent
		if err := rows.Scan(&e.ID, &e.TenantID, &e.Seq, &e.TS, &e.Actor, &e.Action, &e.SubjectRef, &e.Token,
			&e.Decision, &e.Reason, &e.IP, &e.Metadata, &e.PrevHash, &e.Hash); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) AllValues(tenantID string) ([]Value, error) {
	rows, err := s.db.Query(`SELECT id, tenant_id, vault_id, token, token_hash, field, COALESCE(subject_ref,''), key_version,
		COALESCE(masked,''), created_at, expires_at, erased_at FROM vault_values WHERE tenant_id=? ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Value
	for rows.Next() {
		var v Value
		var expires, erased sql.NullString
		if err := rows.Scan(&v.ID, &v.TenantID, &v.VaultID, &v.Token, &v.TokenHash, &v.Field, &v.SubjectRef,
			&v.KeyVersion, &v.Masked, &v.CreatedAt, &expires, &erased); err != nil {
			return nil, err
		}
		if expires.Valid {
			v.ExpiresAt = expires.String
		}
		if erased.Valid {
			v.ErasedAt = erased.String
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) EraseValue(tenantID, tokenHash string) error {
	res, err := s.db.Exec(`UPDATE vault_values SET erased_at=?, ciphertext='' WHERE tenant_id=? AND token_hash=? AND erased_at IS NULL`,
		now(), tenantID, tokenHash)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) AddBlindIndex(valueID, hash string) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO blind_index(value_id, index_hash) VALUES(?,?)`, valueID, hash)
	return err
}

func (s *Store) FindByBlindIndex(tenantID, hash string, limit int) ([]Value, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.db.Query(`SELECT v.id, v.tenant_id, v.vault_id, v.token, v.token_hash, v.field, COALESCE(v.subject_ref,''),
		v.key_version, COALESCE(v.masked,''), v.created_at, v.expires_at, v.erased_at
		FROM vault_values v JOIN blind_index b ON b.value_id=v.id
		WHERE v.tenant_id=? AND b.index_hash=? AND v.erased_at IS NULL ORDER BY v.created_at DESC LIMIT ?`, tenantID, hash, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Value
	for rows.Next() {
		var v Value
		var expires, erased sql.NullString
		if err := rows.Scan(&v.ID, &v.TenantID, &v.VaultID, &v.Token, &v.TokenHash, &v.Field, &v.SubjectRef,
			&v.KeyVersion, &v.Masked, &v.CreatedAt, &expires, &erased); err != nil {
			return nil, err
		}
		if expires.Valid {
			v.ExpiresAt = expires.String
		}
		if erased.Valid {
			v.ErasedAt = erased.String
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) LastAudit(tenantID string) (int64, string, error) {
	var seq int64
	var hash string
	err := s.db.QueryRow(`SELECT seq, hash FROM audit_events WHERE tenant_id=? ORDER BY seq DESC LIMIT 1`, tenantID).Scan(&seq, &hash)
	if err == sql.ErrNoRows {
		return 0, strings.Repeat("0", 64), nil
	}
	return seq, hash, err
}

func (s *Store) InsertAudit(e AuditEvent) error {
	_, err := s.db.Exec(`INSERT INTO audit_events
		(id, tenant_id, seq, ts, actor, action, subject_ref, token, decision, reason, ip, metadata, prev_hash, hash)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		e.ID, e.TenantID, e.Seq, e.TS, e.Actor, e.Action, e.SubjectRef, e.Token, e.Decision, e.Reason, e.IP, e.Metadata, e.PrevHash, e.Hash)
	return err
}

func (s *Store) ListAudit(tenantID string, limit int) ([]AuditEvent, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id, tenant_id, seq, ts, actor, action, COALESCE(subject_ref,''), COALESCE(token,''),
		decision, COALESCE(reason,''), COALESCE(ip,''), COALESCE(metadata,''), prev_hash, hash
		FROM audit_events WHERE tenant_id=? ORDER BY seq DESC LIMIT ?`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEvent
	for rows.Next() {
		var e AuditEvent
		if err := rows.Scan(&e.ID, &e.TenantID, &e.Seq, &e.TS, &e.Actor, &e.Action, &e.SubjectRef, &e.Token,
			&e.Decision, &e.Reason, &e.IP, &e.Metadata, &e.PrevHash, &e.Hash); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) AllAudit(tenantID string) ([]AuditEvent, error) {
	rows, err := s.db.Query(`SELECT id, tenant_id, seq, ts, actor, action, COALESCE(subject_ref,''), COALESCE(token,''),
		decision, COALESCE(reason,''), COALESCE(ip,''), COALESCE(metadata,''), prev_hash, hash
		FROM audit_events WHERE tenant_id=? ORDER BY seq ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEvent
	for rows.Next() {
		var e AuditEvent
		if err := rows.Scan(&e.ID, &e.TenantID, &e.Seq, &e.TS, &e.Actor, &e.Action, &e.SubjectRef, &e.Token,
			&e.Decision, &e.Reason, &e.IP, &e.Metadata, &e.PrevHash, &e.Hash); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) ListPolicies(tenantID string) ([]Policy, error) {
	rows, err := s.db.Query(`SELECT id, tenant_id, COALESCE(vault_id,''), name, effect, actions, roles, purposes, fields,
		mask, max_per_hour, COALESCE(time_start,''), COALESCE(time_end,''), COALESCE(timezone,''), networks, created_at
		FROM policies WHERE tenant_id=? ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Policy
	for rows.Next() {
		var p Policy
		var actions, roles, purposes, fields, networks string
		if err := rows.Scan(&p.ID, &p.TenantID, &p.VaultID, &p.Name, &p.Effect, &actions, &roles, &purposes, &fields,
			&p.Mask, &p.MaxPerHour, &p.TimeStart, &p.TimeEnd, &p.Timezone, &networks, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.Actions = parseList(actions)
		p.Roles = parseList(roles)
		p.Purposes = parseList(purposes)
		p.Fields = parseList(fields)
		p.Networks = parseList(networks)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CreatePolicy(p Policy) error {
	_, err := s.db.Exec(`INSERT INTO policies(id, tenant_id, vault_id, name, effect, actions, roles, purposes, fields,
		mask, max_per_hour, time_start, time_end, timezone, networks, created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.ID, p.TenantID, p.VaultID, p.Name, p.Effect, jsonList(p.Actions), jsonList(p.Roles), jsonList(p.Purposes),
		jsonList(p.Fields), p.Mask, p.MaxPerHour, p.TimeStart, p.TimeEnd, p.Timezone, jsonList(p.Networks), now())
	return err
}

func (s *Store) DeletePolicy(tenantID, id string) error {
	res, err := s.db.Exec(`DELETE FROM policies WHERE tenant_id=? AND id=?`, tenantID, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) IncrementCounter(tenantID, actor, hour string) (int, error) {
	_, err := s.db.Exec(`INSERT INTO reveal_counters(tenant_id, actor, hour_bucket, count) VALUES(?,?,?,1)
		ON CONFLICT(tenant_id, actor, hour_bucket) DO UPDATE SET count=count+1`, tenantID, actor, hour)
	if err != nil {
		return 0, err
	}
	var n int
	err = s.db.QueryRow(`SELECT count FROM reveal_counters WHERE tenant_id=? AND actor=? AND hour_bucket=?`, tenantID, actor, hour).Scan(&n)
	return n, err
}

func (s *Store) CreateFlow(f Flow) error {
	_, err := s.db.Exec(`INSERT INTO flows(id, tenant_id, name, source, destination, status, last_seen, created_at) VALUES(?,?,?,?,?,?,?,?)`,
		f.ID, f.TenantID, f.Name, f.Source, f.Destination, f.Status, f.LastSeen, now())
	return err
}

func (s *Store) ListFlows(tenantID string) ([]Flow, error) {
	rows, err := s.db.Query(`SELECT id, tenant_id, name, source, destination, status, COALESCE(last_seen,''), created_at
		FROM flows WHERE tenant_id=? ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Flow
	for rows.Next() {
		var f Flow
		if err := rows.Scan(&f.ID, &f.TenantID, &f.Name, &f.Source, &f.Destination, &f.Status, &f.LastSeen, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) Stats(tenantID string) (Stats, error) {
	var st Stats
	err := s.db.QueryRow(`SELECT
		(SELECT COUNT(*) FROM vault_values WHERE tenant_id=? AND erased_at IS NULL),
		(SELECT COUNT(*) FROM audit_events WHERE tenant_id=? AND action='reveal' AND decision IN ('allow','masked')),
		(SELECT COUNT(*) FROM audit_events WHERE tenant_id=? AND action='reveal' AND decision='deny'),
		(SELECT COUNT(*) FROM audit_events WHERE tenant_id=?),
		(SELECT COUNT(*) FROM flows WHERE tenant_id=?),
		(SELECT COUNT(*) FROM policies WHERE tenant_id=?)`,
		tenantID, tenantID, tenantID, tenantID, tenantID, tenantID).
		Scan(&st.Values, &st.Reveals, &st.Refusals, &st.Events, &st.Flows, &st.Policies)
	return st, err
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func jsonList(v []string) string {
	if v == nil {
		v = []string{}
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func parseList(s string) []string {
	var out []string
	_ = json.Unmarshal([]byte(s), &out)
	if out == nil {
		out = []string{}
	}
	return out
}
