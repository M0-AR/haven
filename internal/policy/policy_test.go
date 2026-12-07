package policy

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/M0-AR/haven/internal/store"
)

func setup(t *testing.T) (*Engine, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "policy.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.CreateTenant("t1", "Test"); err != nil {
		t.Fatal(err)
	}
	return New(st), st
}

func TestDefaultDeny(t *testing.T) {
	e, _ := setup(t)
	d, err := e.Evaluate(context.Background(), Request{TenantID: "t1", Actor: "u", Role: "owner", Action: "reveal"})
	if err != nil {
		t.Fatal(err)
	}
	if d.Allow {
		t.Fatal("expected default deny")
	}
}

func TestAllowMaskAndRateLimit(t *testing.T) {
	e, st := setup(t)
	err := st.CreatePolicy(store.Policy{
		ID: "p1", TenantID: "t1", Name: "owners", Effect: "allow",
		Actions: []string{"reveal"}, Roles: []string{"owner"}, Mask: "last4", MaxPerHour: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 2; i++ {
		d, err := e.Evaluate(context.Background(), Request{TenantID: "t1", Actor: "u", Role: "owner", Action: "reveal", Now: now})
		if err != nil {
			t.Fatal(err)
		}
		if !d.Allow || d.Mask != "last4" {
			t.Fatalf("expected allow last4, got %+v", d)
		}
	}
	d, err := e.Evaluate(context.Background(), Request{TenantID: "t1", Actor: "u", Role: "owner", Action: "reveal", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if d.Allow {
		t.Fatal("expected rate limit denial")
	}
}

func TestDenyOverridesAllow(t *testing.T) {
	e, st := setup(t)
	_ = st.CreatePolicy(store.Policy{ID: "p1", TenantID: "t1", Name: "allow", Effect: "allow", Actions: []string{"reveal"}, Roles: []string{"owner"}})
	_ = st.CreatePolicy(store.Policy{ID: "p2", TenantID: "t1", Name: "deny", Effect: "deny", Actions: []string{"reveal"}, Roles: []string{"owner"}})
	d, err := e.Evaluate(context.Background(), Request{TenantID: "t1", Actor: "u", Role: "owner", Action: "reveal"})
	if err != nil {
		t.Fatal(err)
	}
	if d.Allow {
		t.Fatal("deny should override allow")
	}
}

func TestTimeWindow(t *testing.T) {
	e, st := setup(t)
	err := st.CreatePolicy(store.Policy{
		ID: "p1", TenantID: "t1", Name: "hours", Effect: "allow",
		Actions: []string{"reveal"}, Roles: []string{"owner"},
		TimeStart: "09:00", TimeEnd: "17:00", Timezone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	inside, _ := e.Evaluate(context.Background(), Request{TenantID: "t1", Actor: "u", Role: "owner", Action: "reveal", Now: time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)})
	if !inside.Allow {
		t.Fatal("expected allow inside window")
	}
	outside, _ := e.Evaluate(context.Background(), Request{TenantID: "t1", Actor: "u", Role: "owner", Action: "reveal", Now: time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)})
	if outside.Allow {
		t.Fatal("expected deny outside window")
	}
}
