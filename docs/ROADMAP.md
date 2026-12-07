# Haven roadmap

## Phase 0 — Foundation (done)

- [x] Country packs and bilingual detection
- [x] Deterministic tokens, envelope encryption, blind index
- [x] Policy engine with deny-overrides, masks, rate, time, CIDR
- [x] Hash-chained audit and signed checkpoints
- [x] AI gateway with redaction and restoration
- [x] DSR export/erase
- [x] Log redaction
- [x] Embedded console
- [x] TypeScript and Python SDKs
- [x] Docker image and Compose stack

## Phase 1 — Production hardening (next)

- [ ] True token-by-token SSE streaming for OpenAI and Anthropic
- [ ] Master key from KMS/HSM; key versioning and rotation
- [ ] Postgres store implementation
- [ ] TLS guidance and hardened reverse-proxy example
- [ ] API key scopes and per-route permissions
- [ ] Request size limits, structured logs, metrics endpoint
- [ ] Backups, restore drill, and data-retention policy
- [ ] Fuzz tests for detectors and parsers
- [ ] Load test: tokenize/reveal p95 and AI gateway overhead

## Phase 2 — Integrations

- [ ] HTTP egress proxy with allowlist and per-route policy
- [ ] File redaction: CSV, JSONL, PDF text, DOCX
- [ ] Connector SDK
- [ ] Zendesk / Intercom connector
- [ ] Snowflake / BigQuery connector
- [ ] OpenTelemetry log processor
- [ ] Webhook and batch APIs

## Phase 3 — Console and evidence

- [ ] Data-subject timeline and DSR workflow
- [ ] Visual policy builder and diff-based review
- [ ] Signed evidence PDF
- [ ] Flow map with residency gaps
- [ ] Webhooks for audit events
- [ ] Role-based console views

## Phase 4 — Managed cloud

- [ ] UAE cell (primary), KSA cell (next)
- [ ] Tenant provisioning and billing
- [ ] Regional replication and disaster recovery
- [ ] Uptime SLOs, status page, incident runbooks
- [ ] Independent penetration test
- [ ] SOC 2 Type I readiness

## Success metrics

- Detection precision ≥ 99% on the benchmark corpus; recall ≥ 95% for high-risk types.
- p95 tokenize ≤ 15 ms; p95 reveal ≤ 25 ms at 1,000 rps per cell.
- AI gateway overhead ≤ 20 ms plus upstream latency.
- Zero plaintext in provider request logs (verified by canary tests).
- 100% of reveals covered by an allow policy and an audit event.
- Time-to-first-tokenized-request ≤ 10 minutes for a new developer.
