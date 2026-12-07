# Haven architecture

## Goals

1. Keep regulated plaintext inside a chosen jurisdiction.
2. Let applications and AI providers use stable, reversible references.
3. Make every reveal a policy decision with evidence.
4. Ship as one binary that a small team can run.
5. Be understandable enough to audit.

## Non-goals (v0.1)

- Replacing a full DLP or data catalog.
- Being a general-purpose secrets manager.
- Terminating TLS or acting as an internet-facing WAF.
- Multi-region active-active storage.

## Components

```
┌──────────────────────────────────────────────────────────────┐
│                         Haven binary                          │
│                                                               │
│  HTTP API ──► auth ──► policy ──► vault ──► crypto ──► SQLite │
│      │                         │                              │
│      │                         └──► audit hash chain          │
│      ├──► detector (19 packs)                                 │
│      ├──► DSR (subject export / erase)                        │
│      ├──► log redaction                                       │
│      ├──► AI gateway ──► OpenAI / Anthropic                   │
│      └──► embedded console                                    │
└──────────────────────────────────────────────────────────────┘
```

| Package | Responsibility |
| --- | --- |
| `internal/detect` | Regex packs, validators, Arabic normalization, confidence |
| `internal/crypto` | Master key, envelope encryption, blind index, token derivation |
| `internal/vault` | Tokenize, reveal, erase, text redaction, blind lookup |
| `internal/policy` | Rule store, evaluation, rate counters |
| `internal/audit` | Append-only events, hash chain, checkpoints |
| `internal/store` | SQLite schema, tenants, keys, values, policies, flows |
| `internal/api` | Routing, auth, DSR, log redaction, AI gateway |
| `web` | Embedded single-page console |

## Request flows

### Tokenize one value

1. Authenticate the bearer token to a tenant and role.
2. Normalize the value and derive the blind index.
3. Reuse the existing token if the blind index matches; otherwise derive a deterministic token.
4. Encrypt with AES-256-GCM and insert ciphertext, masked preview, and token.
5. Append `tokenize` to the audit chain.
6. Return the token and mask. Plaintext is never returned.

### Reveal

1. Authenticate and evaluate policy (`reveal`, field, role, purpose, IP, hour, rate).
2. If denied, append a denial and return 403.
3. If allowed with `mask=partial|full`, return the mask and never decrypt.
4. If allowed with `mask=none`, decrypt and return plaintext.
5. Append `reveal` with policy id, mask, and token.

### Tokenize text

1. Run the detector over the text.
2. Replace each match with a token, reusing tokens per value.
3. Store each unique value once (subject to field and subject reference).
4. Append one `tokenize_text` event with the match count.
5. Return redacted text and match metadata.

### AI gateway

1. Authenticate the Haven key.
2. Walk `messages` (string or content-part arrays).
3. Detect and replace entities with ephemeral tokens scoped to this request.
4. Call the upstream with the redacted body.
5. Replace ephemeral tokens in the response with plaintext.
6. Append `ai_redact` with provider, model, redaction count, and status.

Ephemeral AI tokens are intentionally not stored in the vault; they exist only for the life of one request. The vault-backed tokenize path is for data that must be re-identified later.

## Data model

| Table | Purpose |
| --- | --- |
| `tenants` | Tenant identity and country |
| `vaults` | Named vaults per tenant |
| `api_keys` | HMAC-SHA-256 key hashes, role, revocation |
| `vault_values` | Ciphertext, token, field, subject, blind index, mask |
| `policies` | Rule JSON, version |
| `audit_events` | Sequence, actor, action, decision, prev hash, hash |
| `audit_checkpoints` | Chain head, signature |
| `flows` | Source → destination inventory |
| `rate_counters` | Hourly reveal counters |

SQLite runs with a single writer connection. This is deliberate for a single-node deployment; the store interface is the seam for Postgres later.

## Cryptography

- **Master key:** 32 bytes, base64 or hex, from `HAVEN_MASTER_KEY` or `<data>/master.key`.
- **Envelope encryption:** AES-256-GCM. Associated data binds tenant, vault, field, and value.
- **Deterministic token:** HMAC-SHA-256 over tenant, vault, field, and value, truncated.
- **Blind index:** HMAC-SHA-256 over tenant, field, and normalized value. Equality lookup without decryption.
- **API keys:** random `hv_...`; only an HMAC-SHA-256 hash is stored.
- **Audit:** SHA-256 chain; checkpoint signature is HMAC-SHA-256 with a key derived from the master key.
- **Randomness:** `crypto/rand` for keys, tokens, IDs, and salts.

Rotating the master key is not implemented. That is a hardening priority.

## Policy evaluation

Order:

1. Explicit deny rules (deny overrides).
2. Explicit allow rules.
3. Default deny.

Within a rule: action, role, field, purpose, network, time window, then rate limit. Masking is applied after allow. Rate limits only count `reveal` and `detokenize`; `simulate` never increments counters.

## Threat model

| Threat | Mitigation | Residual risk |
| --- | --- | --- |
| Database stolen | AES-256-GCM ciphertext, masked previews | Master key on same disk in default mode |
| Malicious insider reveals data | Deny-by-default, purpose, rate, audit | Owner/bootstrap can reveal |
| Tampered audit log | Hash chain, HMAC checkpoints | Attacker with master key can forge |
| Token correlation | Deterministic tokens leak equality | Use per-subject vaults for stronger isolation |
| Prompt injection asks model to leak | Provider only sees tokens | Model can still infer from context |
| Redaction bypass | Fail closed on detector/gateway errors | Novel entity formats may be missed |
| Key loss | Backups | No recovery without key |
| Replay of API key | TLS + rotation | No per-request signing in v0.1 |

## Deployment

- Single binary behind a TLS reverse proxy.
- Data directory on encrypted disk.
- Master key from environment or KMS sidecar in production.
- Back up `haven.db`, `config.json`, and `master.key` together.
- Health check: `GET /healthz`.

## Scale path

1. Postgres store implementation.
2. Master key from KMS/HSM with key versions.
3. Stateless API replicas + shared store.
4. Regional cells with tenant pinning.
5. Async audit anchoring to an external transparency log.
6. True streaming AI gateway.
