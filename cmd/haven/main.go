package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/M0-AR/haven/internal/api"
	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/config"
	"github.com/M0-AR/haven/internal/crypto"
	"github.com/M0-AR/haven/internal/detect"
	"github.com/M0-AR/haven/internal/id"
	"github.com/M0-AR/haven/internal/policy"
	"github.com/M0-AR/haven/internal/store"
	"github.com/M0-AR/haven/internal/vault"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = cmdInit(os.Args[2:])
	case "serve":
		err = cmdServe(os.Args[2:])
	case "scan":
		err = cmdScan(os.Args[2:])
	case "doctor":
		err = cmdDoctor(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println("haven " + config.Version)
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`Haven - the data residency vault

Usage:
  haven init   --dir ./data --org "Acme" --country AE
  haven serve  --dir ./data --addr :8080
  haven scan   [--file input.txt] [--country AE]
  haven doctor --dir ./data
  haven version
`)
}

func cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	dir := fs.String("dir", "data", "data directory")
	org := fs.String("org", "Haven", "organization name")
	country := fs.String("country", "AE", "primary country code")
	_ = fs.Parse(args)

	configPath := filepath.Join(*dir, "config.json")
	if _, err := os.Stat(configPath); err == nil {
		return fmt.Errorf("haven is already initialized in %s (delete %s and %s to start over, or use a different --dir)", *dir, configPath, filepath.Join(*dir, "haven.db"))
	}

	key, err := config.EnsureMasterKey(*dir)
	if err != nil {
		return err
	}
	st, err := store.Open(filepath.Join(*dir, "haven.db"))
	if err != nil {
		return err
	}
	defer st.Close()

	if _, err := st.GetTenant("default"); err != nil {
		if err := st.CreateTenant("default", *org); err != nil {
			return err
		}
	}
	if _, err := st.GetVault("default", "default"); err != nil {
		if err := st.CreateVault(store.Vault{ID: "default", TenantID: "default", Name: "Default", Country: *country}); err != nil {
			return err
		}
	}

	boot, err := config.NewBootstrapToken()
	if err != nil {
		return err
	}
	rawKey, err := newAPIKey()
	if err != nil {
		return err
	}
	kr := crypto.New(key)
	if err := st.CreateAPIKey(store.APIKey{
		ID: id.New(), TenantID: "default", Name: "default",
		KeyHash: kr.HashAPIKey(rawKey), Role: "owner",
	}); err != nil {
		return err
	}

	policies, err := st.ListPolicies("default")
	if err != nil {
		return err
	}
	if len(policies) == 0 {
		if err := st.CreatePolicy(store.Policy{
			ID: id.New(), TenantID: "default", Name: "Owners can reveal",
			Effect: "allow", Actions: []string{"reveal", "detokenize"},
			Roles: []string{"owner"}, Mask: "none",
		}); err != nil {
			return err
		}
	}

	if err := config.WriteFileConfig(*dir, config.FileConfig{
		TenantID: "default", VaultID: "default", Org: *org, Country: *country,
		BootstrapToken: boot, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return err
	}

	fmt.Println("Haven initialized.")
	fmt.Println("  data dir:        ", *dir)
	fmt.Println("  country:         ", *country)
	fmt.Println("  console token:   ", boot)
	fmt.Println("  API key:         ", rawKey)
	fmt.Println()
	fmt.Println("Next: haven serve --dir", *dir)
	return nil
}

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	dir := fs.String("dir", "data", "data directory")
	addr := fs.String("addr", "", "listen address")
	_ = fs.Parse(args)

	cfg, err := config.Load(*dir)
	if err != nil {
		return err
	}
	if *addr != "" {
		cfg.Addr = *addr
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()

	n, err := st.CountTenants()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("no tenant found: run haven init first")
	}

	kr := crypto.New(cfg.MasterKey)
	engine := detect.New()
	auditLog := audit.New(st, kr)
	policyEngine := policy.New(st)
	vaultSvc := vault.New(st, kr, engine, auditLog, policyEngine)
	server := api.New(cfg, st, kr, engine, auditLog, vaultSvc, policyEngine)

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()

	log.Printf("Haven %s listening on %s (org=%s country=%s)", cfg.Version, cfg.Addr, cfg.Org, cfg.Country)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func cmdScan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	file := fs.String("file", "", "file to scan (default stdin)")
	country := fs.String("country", "AE", "country pack")
	_ = fs.Parse(args)

	var data []byte
	var err error
	if *file != "" {
		data, err = os.ReadFile(*file)
	} else {
		data, err = io.ReadAll(io.LimitReader(os.Stdin, 16<<20))
	}
	if err != nil {
		return err
	}
	engine := detect.New()
	matches := engine.Detect(string(data), *country)
	out := map[string]any{"matches": matches, "count": len(matches), "country": *country}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func cmdDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	dir := fs.String("dir", "data", "data directory")
	_ = fs.Parse(args)

	fmt.Println("Haven doctor")
	fmt.Println("  version:        ", config.Version)
	fmt.Println("  data dir:       ", *dir)

	fc, err := config.ReadFileConfig(*dir)
	if err != nil {
		fmt.Println("  config:          missing (run haven init)")
	} else {
		fmt.Printf("  config:          ok (org=%s country=%s)\n", fc.Org, fc.Country)
	}

	keyPath := filepath.Join(*dir, "master.key")
	if info, err := os.Stat(keyPath); err != nil {
		fmt.Println("  master key:      missing")
	} else {
		fmt.Printf("  master key:      ok (%d bytes file, mode %s)\n", info.Size(), info.Mode().Perm())
	}

	dbPath := filepath.Join(*dir, "haven.db")
	if _, err := os.Stat(dbPath); err != nil {
		fmt.Println("  database:        missing")
		return nil
	}
	st, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	n, _ := st.CountTenants()
	fmt.Printf("  database:        ok (%d tenant(s))\n", n)

	key, err := config.EnsureMasterKey(*dir)
	if err != nil {
		return err
	}
	kr := crypto.New(key)
	auditLog := audit.New(st, kr)
	res, err := auditLog.Verify("default")
	if err != nil {
		return err
	}
	if res.OK {
		fmt.Printf("  audit chain:     ok (%s)\n", res.Message)
	} else {
		fmt.Printf("  audit chain:     BROKEN at seq %d: %s\n", res.BrokenAt, res.Message)
	}
	if os.Getenv("OPENAI_API_KEY") != "" || os.Getenv("ANTHROPIC_API_KEY") != "" {
		fmt.Println("  AI gateway:      configured")
	} else {
		fmt.Println("  AI gateway:      off (set OPENAI_API_KEY or ANTHROPIC_API_KEY)")
	}
	fmt.Println("  packs:          ", len(detect.Packs), "countries")
	return nil
}

func newAPIKey() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "hv_" + base64.RawURLEncoding.EncodeToString(b), nil
}
