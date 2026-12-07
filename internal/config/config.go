package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const Version = "0.1.0"

type Config struct {
	Addr           string
	DataDir        string
	DBPath         string
	MasterKey      []byte
	BootstrapToken string
	UpstreamURL    string
	OpenAIKey      string
	AnthropicKey   string
	ProxyAllowlist []string
	TenantID       string
	VaultID        string
	Org            string
	Country        string
	Version        string
}

type FileConfig struct {
	TenantID       string `json:"tenant_id"`
	VaultID        string `json:"vault_id"`
	Org            string `json:"org"`
	Country        string `json:"country"`
	BootstrapToken string `json:"bootstrap_token"`
	CreatedAt      string `json:"created_at"`
}

func Load(dataDir string) (*Config, error) {
	if dataDir == "" {
		dataDir = "data"
	}
	key, err := EnsureMasterKey(dataDir)
	if err != nil {
		return nil, err
	}
	fc, _ := ReadFileConfig(dataDir)
	cfg := &Config{
		Addr:           env("HAVEN_ADDR", ":8080"),
		DataDir:        dataDir,
		DBPath:         filepath.Join(dataDir, "haven.db"),
		MasterKey:      key,
		BootstrapToken: env("HAVEN_BOOTSTRAP_TOKEN", fc.BootstrapToken),
		UpstreamURL:    env("HAVEN_UPSTREAM_URL", "https://api.openai.com"),
		OpenAIKey:      os.Getenv("OPENAI_API_KEY"),
		AnthropicKey:   os.Getenv("ANTHROPIC_API_KEY"),
		ProxyAllowlist: splitList(os.Getenv("HAVEN_PROXY_ALLOWLIST")),
		TenantID:       first(fc.TenantID, "default"),
		VaultID:        first(fc.VaultID, "default"),
		Org:            first(fc.Org, "Haven"),
		Country:        first(fc.Country, "AE"),
		Version:        Version,
	}
	return cfg, nil
}

func EnsureMasterKey(dataDir string) ([]byte, error) {
	if v := os.Getenv("HAVEN_MASTER_KEY"); v != "" {
		return decodeKey(v)
	}
	path := filepath.Join(dataDir, "master.key")
	if b, err := os.ReadFile(path); err == nil {
		return decodeKey(strings.TrimSpace(string(b)))
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(base64.StdEncoding.EncodeToString(key)), 0600); err != nil {
		return nil, err
	}
	return key, nil
}

func ReadFileConfig(dataDir string) (FileConfig, error) {
	var fc FileConfig
	b, err := os.ReadFile(filepath.Join(dataDir, "config.json"))
	if err != nil {
		return fc, err
	}
	err = json.Unmarshal(b, &fc)
	return fc, err
}

func WriteFileConfig(dataDir string, fc FileConfig) error {
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(fc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dataDir, "config.json"), b, 0600)
}

func NewBootstrapToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "boot_" + strings.ToLower(base64.RawURLEncoding.EncodeToString(b)), nil
}

func decodeKey(v string) ([]byte, error) {
	v = strings.TrimSpace(v)
	if len(v) == 64 {
		if b, err := hexDecode(v); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	b, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		b, err = base64.RawStdEncoding.DecodeString(v)
	}
	if err != nil {
		return nil, fmt.Errorf("master key must be base64 or 64-char hex: %w", err)
	}
	if len(b) != 32 {
		return nil, errors.New("master key must be 32 bytes")
	}
	return b, nil
}

func hexDecode(s string) ([]byte, error) {
	return hex.DecodeString(s)
}

func first(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
