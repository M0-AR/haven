package audit

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/M0-AR/haven/internal/crypto"
	"github.com/M0-AR/haven/internal/store"

	_ "modernc.org/sqlite"
)

func TestAppendVerifyAndTamper(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.CreateTenant("t1", "Test"); err != nil {
		t.Fatal(err)
	}
	logger := New(st, crypto.New(bytes.Repeat([]byte{3}, 32)))

	for i := 0; i < 3; i++ {
		if _, err := logger.Append("t1", Entry{Actor: "a", Action: "tokenize", Decision: "allow"}); err != nil {
			t.Fatal(err)
		}
	}
	res, err := logger.Verify("t1")
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Count != 3 {
		t.Fatalf("verify failed: %+v", res)
	}

	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE audit_events SET reason='tampered' WHERE tenant_id='t1' AND seq=2`); err != nil {
		t.Fatal(err)
	}
	res, err = logger.Verify("t1")
	if err != nil {
		t.Fatal(err)
	}
	if res.OK {
		t.Fatal("tampered chain verified as ok")
	}
}

func TestCheckpointSignature(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "cp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	_ = st.CreateTenant("t1", "Test")
	logger := New(st, crypto.New(bytes.Repeat([]byte{9}, 32)))
	if _, err := logger.Append("t1", Entry{Actor: "a", Action: "tokenize", Decision: "allow"}); err != nil {
		t.Fatal(err)
	}
	cp, err := logger.Checkpoint("t1")
	if err != nil {
		t.Fatal(err)
	}
	if !logger.VerifyCheckpoint(cp) {
		t.Fatal("checkpoint signature invalid")
	}
	cp.Hash = "00"
	if logger.VerifyCheckpoint(cp) {
		t.Fatal("tampered checkpoint verified")
	}
}
