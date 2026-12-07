package policy

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/M0-AR/haven/internal/store"
)

type Request struct {
	TenantID string
	VaultID  string
	Actor    string
	Role     string
	Action   string
	Field    string
	Purpose  string
	IP       string
	Now      time.Time
}

type Decision struct {
	Allow  bool   `json:"allow"`
	Mask   string `json:"mask"`
	Reason string `json:"reason"`
	RuleID string `json:"rule_id,omitempty"`
}

type Engine struct {
	store *store.Store
}

func New(s *store.Store) *Engine { return &Engine{store: s} }

func (e *Engine) Evaluate(ctx context.Context, r Request) (Decision, error) {
	return e.evaluate(r, false)
}

func (e *Engine) Simulate(ctx context.Context, r Request) (Decision, error) {
	return e.evaluate(r, true)
}

func (e *Engine) evaluate(r Request, dryRun bool) (Decision, error) {
	if r.Now.IsZero() {
		r.Now = time.Now()
	}
	policies, err := e.store.ListPolicies(r.TenantID)
	if err != nil {
		return Decision{}, err
	}

	defaultAllow := r.Action == "tokenize" || r.Action == "detect" || r.Action == "lookup" || r.Action == "erase"
	allow := defaultAllow
	mask := "none"
	maxPerHour := 0
	ruleID := ""
	reason := "default allow for service action"
	if !defaultAllow {
		reason = "default deny: no matching allow policy"
	}

	for _, p := range policies {
		if p.VaultID != "" && p.VaultID != r.VaultID {
			continue
		}
		if !matches(p, r) {
			continue
		}
		if p.Effect == "deny" {
			return Decision{Allow: false, Mask: "none", Reason: "denied by policy " + p.Name, RuleID: p.ID}, nil
		}
		if p.Effect == "allow" {
			allow = true
			mask = p.Mask
			ruleID = p.ID
			reason = "allowed by policy " + p.Name
			if p.MaxPerHour > 0 && (maxPerHour == 0 || p.MaxPerHour < maxPerHour) {
				maxPerHour = p.MaxPerHour
			}
		}
	}

	if !allow {
		return Decision{Allow: false, Mask: "none", Reason: reason}, nil
	}

	if !dryRun && maxPerHour > 0 && (r.Action == "reveal" || r.Action == "detokenize") {
		hour := r.Now.UTC().Format("2006-01-02T15")
		n, err := e.store.IncrementCounter(r.TenantID, r.Actor, hour)
		if err != nil {
			return Decision{}, err
		}
		if n > maxPerHour {
			return Decision{Allow: false, Mask: "none", Reason: "reveal limit exceeded for this hour", RuleID: ruleID}, nil
		}
	}

	if mask == "" {
		mask = "none"
	}
	return Decision{Allow: true, Mask: mask, Reason: reason, RuleID: ruleID}, nil
}

func matches(p store.Policy, r Request) bool {
	if !matchAny(p.Actions, r.Action) {
		return false
	}
	if !matchAny(p.Roles, r.Role) {
		return false
	}
	if !matchAny(p.Purposes, r.Purpose) {
		return false
	}
	if !matchAny(p.Fields, r.Field) {
		return false
	}
	if len(p.Networks) > 0 && !matchNetwork(p.Networks, r.IP) {
		return false
	}
	if !matchTime(p, r.Now) {
		return false
	}
	return true
}

func matchAny(list []string, value string) bool {
	if len(list) == 0 {
		return true
	}
	v := strings.ToLower(strings.TrimSpace(value))
	for _, x := range list {
		x = strings.ToLower(strings.TrimSpace(x))
		if x == "*" || x == v {
			return true
		}
	}
	return false
}

func matchNetwork(networks []string, ip string) bool {
	host := ip
	if h, _, err := net.SplitHostPort(ip); err == nil {
		host = h
	}
	parsed := net.ParseIP(host)
	if parsed == nil {
		return false
	}
	for _, n := range networks {
		if _, cidr, err := net.ParseCIDR(n); err == nil {
			if cidr.Contains(parsed) {
				return true
			}
			continue
		}
		if other := net.ParseIP(n); other != nil && other.Equal(parsed) {
			return true
		}
	}
	return false
}

func matchTime(p store.Policy, now time.Time) bool {
	if p.TimeStart == "" && p.TimeEnd == "" {
		return true
	}
	loc := time.UTC
	if p.Timezone != "" {
		if l, err := time.LoadLocation(p.Timezone); err == nil {
			loc = l
		}
	}
	local := now.In(loc)
	cur := local.Hour()*60 + local.Minute()
	start, err1 := parseClock(p.TimeStart)
	end, err2 := parseClock(p.TimeEnd)
	if err1 != nil || err2 != nil {
		return true
	}
	if start <= end {
		return cur >= start && cur <= end
	}
	return cur >= start || cur <= end
}

func parseClock(s string) (int, error) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return 0, err
	}
	return t.Hour()*60 + t.Minute(), nil
}
