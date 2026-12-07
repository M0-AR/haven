<div align="center">
  <img src="docs/media/mark.png" width="76" height="76" alt="Haven mark">
  <h1>🌱 Haven</h1>
  <p><strong>Keep the data. Use the model.</strong><br>
  The data residency vault for AI. Tokenize sensitive data in-region and let providers see only reversible tokens.</p>
  <p>
    <a href="https://m0-ar.github.io/haven/"><img src="https://img.shields.io/badge/website-live-dcff8c?style=flat-square&labelColor=08120e" alt="Website"></a>
    <img src="https://img.shields.io/badge/status-v0.1%20developer%20preview-dcff8c?style=flat-square&labelColor=08120e" alt="Status: v0.1 developer preview">
    <img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26">
    <img src="https://img.shields.io/badge/license-proprietary-c26342?style=flat-square" alt="Proprietary license">
  </p>
  <p>
    <a href="https://m0-ar.github.io/haven/live/">Live demo</a> ·
    <a href="https://m0-ar.github.io/haven/preview.html">Guided preview</a> ·
    <a href="https://m0-ar.github.io/haven/play/">Play the game</a> ·
    <a href="#quickstart">Quickstart</a> ·
    <a href="docs/openapi.yaml">API reference</a>
  </p>
  <img src="docs/media/home.webp" width="920" alt="Haven home page: Keep the data. Use the model.">
</div>

> **Status: v0.1.0 developer preview.** The core vault, policy, audit, AI gateway, DSR and log-redaction paths work and are tested. Haven is not yet production-hardened and is not a certified compliance product. Read the [limitations](#limitations) before using it with real data.

Haven is a single Go binary with an embedded console, SQLite storage, 19 country packs, policy-enforced reveals, a tamper-evident audit chain and an OpenAI-compatible AI gateway. It is built for teams that want frontier AI without sending regulated plaintext offshore.

The application talks to Haven. Haven detects personal data, replaces it with stable tokens, checks policy, writes evidence and forwards only tokens to the model. The plaintext stays encrypted in your environment. When the response comes back, Haven restores the values inside your boundary.

```
your app ──► Haven ──► AI provider
              │  detect
              │  tokenize
              │  policy + audit
              └──► encrypted vault (SQLite)
```

The provider sees `tok_email_d_7f3k...` instead of `sara@example.ae`.

---

## Contents

- [What Haven does](#what-haven-does)
- [See it in action](#see-it-in-action)
- [Capabilities](#capabilities)
- [Who it is for](#who-it-is-for)
- [Quickstart](#quickstart)
- [Architecture](#architecture)
- [Country packs](#country-packs)
- [The request path](#the-request-path)
- [Policies](#policies)
- [AI gateway](#ai-gateway)
- [Audit and evidence](#audit-and-evidence)
- [Data subject requests](#data-subject-requests)
- [API](#api)
- [SDKs](#sdks)
- [CLI](#cli)
- [Security model](#security-model)
- [Testing](#testing)
- [Limitations](#limitations)
- [Beginner guide](#beginner-guide)
- [Repo tour](#repo-tour)
- [Deploy](#deploy)
- [Contributing](#contributing)
- [License](#license)

---

## What Haven does

Most AI privacy tools redact text and hope the model still works. Haven takes the opposite approach: it keeps a reversible vault and gives the model stable references.

- **Detect** personal data with country-aware patterns and validators: names, emails, phones, IBANs, card numbers, national IDs, addresses, dates of birth and amounts.
- **Tokenize** each value into a deterministic reference. The same value gets the same token, so joins, deduplication and retrieval still work.
- **Decide** whether a reveal is allowed using deny-overrides policy: role, action, field, purpose, network, time window and hourly rate.
- **Record** every decision in a hash-chained audit log, with HMAC-signed checkpoints you can verify later.
- **Forward** tokenized prompts through an OpenAI-compatible gateway. Raw values are restored only on the way back, inside your environment.

That combination is the product: a data residency boundary that is useful to the model, testable by the platform team and provable to an auditor.

### What makes it different

- **Arabic-first detection.** Arabic names, Gulf identifiers and bilingual address cues are first-class. Arabic-Indic digits are not normalized in v0.1.
- **19 country packs.** Law, timezone, currency and identifier formats are data, not code branches. See the [pack table](#country-packs).
- **Default-deny reveals.** Reveal is a separate, policy-checked, rate-limited and audited action.
- **Evidence, not claims.** Every decision is hash-chained. A checkpoint signs the chain head at a point in time.
- **One binary.** No Node build, no Postgres, no Redis, no sidecars. SQLite and embedded assets ship inside the binary.
- **Boring to run.** `make init`, `make run`, one bootstrap token, one data directory.

---

## See it in action

### The console

<p align="center">
  <a href="https://m0-ar.github.io/haven/live/">
    <img src="docs/media/console.gif" width="820" alt="Haven console: overview, playground, policies and audit">
  </a>
</p>

The live console is a static, seeded demo. No signup, no server and no data leaves the page. It covers overview, playground, values, policies, audit, residency and settings.

### The boundary, the game and the guided preview

<table>
  <tr>
    <td align="center" width="33%">
      <a href="https://m0-ar.github.io/haven/#boundary"><img src="docs/media/boundary.webp" width="280" alt="3D boundary scene: raw data stops, tokens cross"></a><br>
      <strong>The boundary</strong><br>
      <sub>Raw data stops here. Tokens go through.</sub>
    </td>
    <td align="center" width="33%">
      <a href="https://m0-ar.github.io/haven/play/"><img src="docs/media/game.webp" width="280" alt="Boundary Guardian game"></a><br>
      <strong>Boundary Guardian</strong><br>
      <sub>Tokenize, deny, allow. Five minutes.</sub>
    </td>
    <td align="center" width="33%">
      <a href="https://m0-ar.github.io/haven/preview.html"><img src="docs/media/preview.webp" width="280" alt="Guided preview and quiz"></a><br>
      <strong>Guided preview</strong><br>
      <sub>Five decisions, ten questions, one learning path.</sub>
    </td>
  </tr>
</table>

<p align="center">
  <img src="docs/media/game.gif" width="760" alt="Boundary Guardian gameplay">
</p>

The website lives in [`website/`](website/) and deploys to GitHub Pages from the generated `gh-pages` branch via [`scripts/deploy_pages.sh`](scripts/deploy_pages.sh). The demo console is a static build of the real console with a mock API shim; the production console is embedded in the Go binary.

---

## Capabilities

| Area | What you get |
| --- | --- |
| Detection | 16 entity types, 19 country packs, Arabic names and bilingual cues, check-digit validators, overlap resolution |
| Vault | AES-256-GCM envelope encryption, deterministic tokens, blind-index lookup, masked previews |
| Policy | Deny-overrides, roles, actions, fields, purposes, mask modes, hourly limits, time windows, CIDR networks, simulation |
| Audit | Append-only hash chain, verify endpoint, HMAC-signed checkpoints, tenant evidence export |
| AI gateway | OpenAI-compatible `/v1/chat/completions`, Anthropic Messages translation, token restore, fail-closed redaction |
| Log redaction | Redact up to 1,000 log lines per request, batch tokenization, audit event |
| DSR | Subject export, subject erase, per-value erase, subject record with audit trail |
| Console | Embedded single-page console, no build step, setup wizard, playground, policies, audit, residency |
| SDKs | Zero-dependency TypeScript and Python clients covering the full API |
| Deployment | Single binary, Docker image, Compose file, environment-based configuration, SQLite storage |

---

## Who it is for

- **Support and operations teams** that paste customer tickets into AI tools and cannot send names, emails, phone numbers or national IDs offshore.
- **Fintech and healthcare platforms** that need a reversible boundary, not a one-way redaction that destroys the ability to reply.
- **Platform and security teams** that need policy simulation, rate limits, an audit trail and a small operational surface.
- **MENA-first organizations** that need Gulf identifiers, Arabic names, in-region storage and country-aware policy windows.
- **Researchers and reviewers** who want a small, readable implementation of tokenization, policy and evidence to study or benchmark.

Haven is not a DLP suite, a secrets manager, a WAF or a compliance certificate. It is the boundary between your application and a model.

---

## Quickstart

Requires **Go 1.26+**. Docker is optional.

```bash
git clone https://github.com/M0-AR/haven.git
cd haven

make init          # creates ./data, prints the bootstrap token once
make run           # http://127.0.0.1:8080
```

Open <http://127.0.0.1:8080>, paste the bootstrap token, and use the Playground. `make init` also creates an owner API key (`hv_...`). The raw key is shown once.

Or drive the API directly:

```bash
TOKEN=boot_...

curl -s http://127.0.0.1:8080/v1/detect \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text":"Sara Al Mansoori, sara@example.ae, +971 50 123 4567. Emirates ID 784-1985-1234567-3.","country":"AE"}'

curl -s http://127.0.0.1:8080/v1/tokenize \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"value":"sara@example.ae","field":"email","subject_ref":"cust_1042"}'
```

Reveal is denied by default unless a policy allows it:

```bash
curl -s http://127.0.0.1:8080/v1/detokenize \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"token":"tok_email_d_...","purpose":"support_ticket_1042"}'
```

Create a scoped key for an application:

```bash
curl -s http://127.0.0.1:8080/v1/keys \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"support-bot","role":"member"}'
```

The bootstrap token is a break-glass owner credential. Store it safely; use scoped keys for applications.

### Docker

```bash
cp .env.example .env
docker compose up --build
docker compose logs haven | grep -A3 "Bootstrap token"
```

The container initializes `/data` on first boot. The volume contains `haven.db`, `config.json` and `master.key`.

> **Back up `master.key`.** Without it, encrypted values cannot be revealed. Back up the key separately from the database.

---

## Architecture

```mermaid
flowchart LR
  App[Your application] -->|raw text| API[Haven HTTP API]
  subgraph H[Haven binary · your environment]
    API --> Auth[Auth + tenant]
    Auth --> Detect[Detector · 19 packs]
    Detect --> Policy[Policy engine]
    Policy --> Vault[Vault + crypto]
    Vault --> DB[(SQLite)]
    Vault --> Audit[Hash-chained audit]
    Policy --> Gateway[AI gateway]
  end
  Gateway -->|tokens only| Provider[OpenAI-compatible provider]
  Provider -->|tokens| Gateway
  Gateway -->|restored response| App
```

The real path is deliberately linear:

1. Authenticate the bearer token to a tenant and role.
2. Detect entities in the text using the tenant's country pack.
3. Tokenize each match; reuse the existing token for the same value.
4. Evaluate policy for any reveal, mask or egress decision.
5. Append an audit event; forward only tokens upstream.

The detector and vault run in-process. There is no external service to secure, and no plaintext path around the policy engine.

### Components

| Package | Responsibility |
| --- | --- |
| `cmd/haven` | CLI: init, serve, scan, doctor |
| `internal/detect` | Packs, regexes, validators, Arabic name patterns, overlap resolution |
| `internal/crypto` | Master key, AES-256-GCM, deterministic tokens, blind index, masks |
| `internal/vault` | Tokenize, reveal, erase, text tokenization, blind lookup |
| `internal/policy` | Rule store, deny-overrides evaluation, rate counters |
| `internal/audit` | Append-only events, hash chain, HMAC checkpoints, verification |
| `internal/store` | SQLite schema, tenants, keys, values, policies, flows |
| `internal/api` | Routing, auth, DSR, log redaction, AI gateway |
| `web` | Embedded console |
| `sdk/typescript`, `sdk/python` | Zero-dependency clients |
| `website` | Static marketing site and browser demos |

See [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for the data model, request flows and threat model.

### Token model

- Token: `tok_<field>_d_<hash>` (deterministic per tenant, vault, field and value).
- Blind index: HMAC of tenant + field + normalized value. Enables equality lookup without decrypting.
- Ciphertext: AES-256-GCM with tenant, vault, field and value as associated data.
- Master key: 32 bytes, base64 or hex, from `HAVEN_MASTER_KEY` or `<data>/master.key`.
- Masking: `none`, `partial` or `full`, applied after policy allows a reveal.

Deterministic tokens preserve equality: the same email always maps to the same token. That is useful for joins and retrieval, and it is also a deliberate privacy tradeoff. See [Limitations](#limitations).

---

## Country packs

Every pack carries a law summary, timezone, currency and identifier set. All packs also cover the universal types: `email`, `phone`, `credit_card`, `iban`, `name`, `address`, `date_of_birth` and `amount`.

| Code | Country | Specific identifier | Law | Time zone · currency |
| --- | --- | --- | --- | --- |
| AE | United Arab Emirates | `emirates_id` | UAE Personal Data Protection Law (Decree-Law 45 of 2021) | Asia/Dubai · AED |
| SA | Saudi Arabia | `saudi_id` | Saudi Personal Data Protection Law (SDAIA) | Asia/Riyadh · SAR |
| QA | Qatar | `qatar_id` | Qatar Personal Data Privacy Protection Law (Law 13 of 2016) | Asia/Qatar · QAR |
| EG | Egypt | `egypt_id` | Egypt Personal Data Protection Law (Law 151 of 2020) | Africa/Cairo · EGP |
| GB | United Kingdom | `uk_nino` | UK GDPR and Data Protection Act 2018 | Europe/London · GBP |
| US | United States | `us_ssn` | State privacy laws and sector rules (HIPAA, GLBA, CCPA/CPRA) | America/New_York · USD |
| DE | Germany | — | EU GDPR | Europe/Berlin · EUR |
| FR | France | — | EU GDPR | Europe/Paris · EUR |
| IE | Ireland | — | EU GDPR | Europe/Dublin · EUR |
| NL | Netherlands | — | EU GDPR | Europe/Amsterdam · EUR |
| IN | India | `aadhaar` | Digital Personal Data Protection Act 2023 | Asia/Kolkata · INR |
| BR | Brazil | `cpf` | Lei Geral de Proteção de Dados (LGPD) | America/Sao_Paulo · BRL |
| CA | Canada | — | PIPEDA and provincial privacy laws | America/Toronto · CAD |
| AU | Australia | — | Privacy Act 1988 and Australian Privacy Principles | Australia/Sydney · AUD |
| SG | Singapore | — | Personal Data Protection Act 2012 | Asia/Singapore · SGD |
| NG | Nigeria | — | Nigeria Data Protection Act 2023 | Africa/Lagos · NGN |
| KE | Kenya | — | Kenya Data Protection Act 2019 | Africa/Nairobi · KES |
| GH | Ghana | — | Ghana Data Protection Act 2012 (Act 843) | Africa/Accra · GHS |
| ZA | South Africa | — | Protection of Personal Information Act 2013 (POPIA) | Africa/Johannesburg · ZAR |

The law strings are summaries, not legal advice. Packs are data: adding a country is a code review, not a rewrite.

```bash
curl -s http://127.0.0.1:8080/v1/packs | jq .
curl -s http://127.0.0.1:8080/v1/packs/AE | jq .
```

---

## The request path

### 1. Detect

The detector returns matches with type, value, UTF-8 byte offsets and confidence. It resolves overlaps by specificity, so a Luhn-valid Emirates ID is labeled `emirates_id`, not `credit_card`.

```bash
curl -s http://127.0.0.1:8080/v1/detect \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text":"Call +971 50 123 4567 or email sara@example.ae","country":"AE"}' | jq .
```

Offsets are **UTF-8 byte offsets**, not JavaScript character indices. Use the returned `value` for display.

### 2. Tokenize

```bash
curl -s http://127.0.0.1:8080/v1/tokenize/text \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text":"Email sara@example.ae about ticket 8842","subject_ref":"cust_1042","country":"AE"}' | jq .
```

The response contains redacted text, match metadata and a count. Each unique value is stored once per field and subject reference.

### 3. Decide

Reveal is not a property of the token. It is a policy decision:

```bash
curl -s -X POST http://127.0.0.1:8080/v1/policies/simulate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"action":"reveal","field":"email","purpose":"support_ticket","role":"support"}' | jq .
```

Simulation never increments rate counters and never writes an audit event. Use it before deploying a rule.

### 4. Record

Every tokenize, reveal, refusal, policy change and egress decision appends to the hash chain. The verify endpoint walks the chain; a checkpoint signs the head with an HMAC derived from the master key.

---

## Policies

A policy is JSON. Rules are **deny-overrides**: an explicit deny wins over any allow, regardless of order.

```json
{
  "name": "Support can reveal email for tickets",
  "effect": "allow",
  "roles": ["support"],
  "actions": ["reveal"],
  "fields": ["email", "phone"],
  "purposes": ["support_ticket"],
  "mask": "partial",
  "max_per_hour": 100,
  "time_start": "07:00",
  "time_end": "20:00",
  "networks": ["10.0.0.0/8"]
}
```

- `mask`: `none` returns plaintext, `partial` and `full` return masks without decrypting.
- Time windows use the country pack's timezone.
- `networks` accepts CIDR ranges.
- `max_per_hour` counts reveals and detokenizations; simulation does not consume budget.
- The default is deny. A member key cannot reveal unless a rule covers the request.

```bash
curl -s http://127.0.0.1:8080/v1/policies -H "Authorization: Bearer $TOKEN" | jq .
curl -s -X DELETE http://127.0.0.1:8080/v1/policies/<id> -H "Authorization: Bearer $TOKEN"
```

---

## AI gateway

Haven is an OpenAI-compatible gateway. Point an existing OpenAI SDK at it, or call it directly:

```bash
OPENAI_API_KEY=sk-... haven serve --dir ./data --addr :8080

curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o-mini",
    "messages": [{"role":"user","content":"Summarize this ticket for sara@example.ae"}]
  }'
```

- Set `OPENAI_API_KEY` for an OpenAI-compatible upstream.
- Set `HAVEN_UPSTREAM_URL` to use a regional or self-hosted gateway.
- Set `ANTHROPIC_API_KEY` (with no OpenAI key) to translate the request to Anthropic's Messages API.
- Prompts are tokenized before egress; tokens in the response are restored before returning to the caller.
- If redaction fails, the request is rejected. Haven fails closed.
- Streaming requests return SSE, but the current implementation buffers the upstream completion and synthesizes the stream. True token-by-token streaming is on the roadmap.

Ephemeral AI tokens are scoped to one request and are not stored in the vault. Vault-backed tokens are for data that must be re-identified later.

---

## Audit and evidence

```bash
# Recent events
curl -s http://127.0.0.1:8080/v1/audit -H "Authorization: Bearer $TOKEN" | jq .

# Verify the hash chain
curl -s http://127.0.0.1:8080/v1/audit/verify -H "Authorization: Bearer $TOKEN" | jq .

# Sign the current chain head
curl -s -X POST http://127.0.0.1:8080/v1/audit/checkpoint -H "Authorization: Bearer $TOKEN" | jq .

# Tenant evidence bundle
curl -s http://127.0.0.1:8080/v1/export -H "Authorization: Bearer $TOKEN" -o evidence.json
```

Each event stores `prev_hash` and `hash = SHA-256(prev_hash || canonical(event))`. Verification detects edits, insertions and reordering. A checkpoint is an HMAC signature over the chain head; store checkpoints somewhere separate from the database if you need independent evidence.

---

## Data subject requests

```bash
# Export one subject (masked values + audit trail)
curl -s http://127.0.0.1:8080/v1/subjects/cust_1042/export \
  -H "Authorization: Bearer $TOKEN" -o subject-1042.json

# Erase every value for a subject
curl -s -X POST http://127.0.0.1:8080/v1/subjects/cust_1042/erase \
  -H "Authorization: Bearer $TOKEN" | jq .

# Erase one token
curl -s -X POST http://127.0.0.1:8080/v1/values/erase \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"token":"tok_email_d_..."}' | jq .
```

Erasure destroys ciphertext and records an audit event. DSR is API-only in v0.1; there is no dedicated web UI.

---

## API

All authenticated routes accept `Authorization: Bearer <bootstrap-token-or-hv-key>` or `X-API-Key`.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/healthz` | Liveness and version |
| GET | `/v1/packs` | List country packs |
| GET | `/v1/packs/{code}` | One pack |
| POST | `/v1/detect` | Detect entities in text |
| POST | `/v1/tokenize` | Tokenize one value |
| POST | `/v1/tokenize/text` | Detect and tokenize a document |
| POST | `/v1/detokenize` | Policy-checked reveal |
| POST | `/v1/values/query` | Blind-index lookup |
| GET | `/v1/values` | List masked values |
| POST | `/v1/values/erase` | Erase one token |
| GET | `/v1/subjects/{ref}` | Masked subject record and audit |
| GET | `/v1/subjects/{ref}/export` | Subject access export |
| POST | `/v1/subjects/{ref}/erase` | Erase a subject |
| POST | `/v1/logs/redact` | Redact up to 1,000 log lines |
| GET/POST | `/v1/flows` | List or register data flows |
| GET/POST | `/v1/policies` | List or create policies |
| DELETE | `/v1/policies/{id}` | Delete a policy |
| POST | `/v1/policies/simulate` | Test a decision without side effects |
| GET | `/v1/audit` | Audit events |
| GET | `/v1/audit/verify` | Verify the hash chain |
| POST | `/v1/audit/checkpoint` | Sign the current chain head |
| GET | `/v1/stats` | Dashboard counters |
| GET | `/v1/export` | Tenant evidence bundle |
| GET | `/v1/me` | Current tenant, role and pack |
| GET/POST | `/v1/keys` | List or create scoped API keys (owner only) |
| DELETE | `/v1/keys/{id}` | Revoke an API key (owner only) |
| POST | `/v1/chat/completions` | OpenAI-compatible AI gateway |

`POST /v1/ai/chat/completions` is an alias. The machine-readable spec is [`docs/openapi.yaml`](docs/openapi.yaml).

Notes:

- Detection offsets are **UTF-8 byte offsets**.
- Tokens are deterministic per tenant, vault, field and value.
- `POST /v1/tokenize/text` stores every match and returns redacted text.
- The bootstrap token has owner role; scoped keys can be `owner` or `member`.

---

## SDKs

### TypeScript

```ts
import { HavenClient } from "@havenhq/sdk";

const haven = new HavenClient({
  baseUrl: "http://127.0.0.1:8080",
  token: process.env.HAVEN_TOKEN!,
});

const result = await haven.tokenizeText("Email sara@example.ae", {
  subjectRef: "cust_1042",
});
console.log(result.text); // Email tok_email_d_...
```

### Python

```python
from haven import HavenClient

haven = HavenClient(token="boot_...", base_url="http://127.0.0.1:8080")
result = haven.tokenize_text("Email sara@example.ae", subject_ref="cust_1042")
print(result["text"])  # Email tok_email_d_...
```

Both clients cover detection, tokenization, reveal, values, subjects, audit, policies, simulation, log redaction, flows and AI chat. They have no runtime dependencies.

---

## CLI

```bash
haven init   --dir ./data --org "Acme" --country AE
haven serve  --dir ./data --addr :8080
haven scan   --country AE --file ./ticket.txt
haven doctor --dir ./data
haven version
```

`haven scan` detects and prints matches without storing anything. It reads stdin when `--file` is omitted. `haven doctor` checks the data directory, database, master key and tenant count.

---

## Security model

- **Encryption at rest:** AES-256-GCM; associated data binds tenant, vault, field and value.
- **Deterministic tokens:** HMAC-SHA-256 over tenant, vault, field and value, truncated.
- **Blind index:** HMAC-SHA-256 over tenant, field and normalized value. Equality lookup without decryption.
- **API keys:** `hv_...` random keys; only an HMAC-SHA-256 hash is stored.
- **Audit:** SHA-256 hash chain; checkpoints signed with an HMAC-derived key.
- **Randomness:** `crypto/rand` for keys, tokens, IDs and salts.
- **Fail closed:** redaction failure rejects the request; policy default is deny.
- **Tenant isolation:** every authenticated request is scoped to a tenant; vault reads and writes are tenant-bound.
- **Reveal controls:** role, field, purpose, network, time window, mask and hourly rate.

Operational requirements:

- Run Haven behind TLS. It does not terminate TLS itself.
- Move the master key to a KMS/HSM for production. Key rotation is not implemented.
- Back up the master key separately from the database.
- Treat the bootstrap token as break-glass. Create scoped API keys for applications.
- The current SQLite and local-key setup is single-node. Postgres, HA and multi-region replication are roadmap items.

See [`SECURITY.md`](SECURITY.md) for reporting and [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for the threat model.

---

## Testing

```bash
go test ./...
go vet ./...
gofmt -l cmd internal web

# The static site must work under the GitHub Pages subpath:
python3 scripts/check_site.py

# Against a running server:
HAVEN_TOKEN=boot_... BASE_URL=http://127.0.0.1:8080 ./tests/smoke.sh
```

The suite covers crypto vectors, detection (including Arabic), Emirates ID precedence, policy precedence and rate limits, time windows, audit tamper detection, vault lifecycle, DSR, log redaction and end-to-end API flows. The website check verifies every internal link under `/haven/`.

Continuous integration runs the Go tests, vet, formatting check, site link check and SDK checks. See [`.github/workflows/ci.yml`](.github/workflows/ci.yml).

---

## Limitations

Haven is a developer preview. These are the real gaps:

- **No built-in TLS.** Terminate TLS in front of Haven.
- **Local master key, no rotation.** The key lives on disk; KMS/HSM integration and rotation are not implemented.
- **SQLite, single node.** No Postgres, no high availability, no multi-region replication.
- **Buffered AI streaming.** SSE is synthesized after the upstream completion; it is not true token-by-token streaming.
- **No HTTP proxy or file redaction.** Log redaction and the AI gateway are the first integration paths.
- **No vendor connectors.** Zendesk, Salesforce, Snowflake and similar integrations are not built.
- **No DSR web UI.** Export and erase are API-only.
- **Equality is visible.** Deterministic tokens reveal when two records share the same value.
- **Arabic-Indic digits are not normalized in v0.1.** Arabic names and Gulf identifiers are supported; digit normalization is not.
- **Pack laws are summaries, not legal advice.** Haven is not certified against any compliance framework.
- **No production hardening claim.** Review the code, threat model and limitations before using real data.

---

## Beginner guide

### 🌱 Beginner guide — read this and you are a professional

You will know more than most interview candidates.

This section assumes you have never built a privacy system. Read it once and you will be able to explain Haven, and the space around it, without hand-waving.

#### The one-sentence version

Haven replaces sensitive values with stable references before they leave your environment, decides separately whether anyone may reverse those references, and records every decision in a tamper-evident log.

That is it. Everything else is engineering.

#### The five nouns

| Noun | Plain meaning | In Haven |
| --- | --- | --- |
| **Detector** | Finds personal data in text | 16 entity types across 19 country packs |
| **Token** | A stable stand-in for a value | `tok_email_d_7f3k...` |
| **Vault** | The encrypted store that can map back | AES-256-GCM + blind index |
| **Policy** | The rule that decides who may reverse a token | Deny-overrides, roles, purpose, time, network, rate |
| **Audit** | Evidence of what happened | Hash chain + signed checkpoints |

#### Tokenization is not encryption

Encryption hides content but preserves the ciphertext. Tokenization replaces the value with a reference that the model can still use.

| Property | Encryption | Tokenization |
| --- | --- | --- |
| Hides the value | Yes | Yes |
| Model can reason about format | Not directly | Yes, via tokens and metadata |
| Same value maps to same reference | Depends on mode | Yes, by design |
| Reversible without the vault | Yes, with the key | No |
| Leaks equality | Usually no | Yes, for deterministic tokens |

The last row is the tradeoff. Deterministic tokens let you join records and retrieve by value. They also tell an observer that two records share the same email. Haven chooses determinism because the alternative breaks most support and analytics workflows. If you need unlinkability, use a different token mode or a different product.

#### Why a blind index

You often need to ask, "Do I already have this email?" without decrypting every row. A blind index is an HMAC of the normalized value. It supports equality lookup while the ciphertext stays encrypted. Haven stores the blind index, never the plaintext.

#### Why deny-overrides

A support agent may need to reveal an email for a ticket. A finance analyst may need salary amounts. A broad allow rule can accidentally cover both. Deny-overrides makes the restrictive rule win: if any matching deny exists, the request is refused, regardless of allow rules or their order. This is how you prevent a well-meaning allow from becoming a data leak.

#### Walk through one request

1. A support ticket contains `sara@example.ae` and `+971 50 123 4567`.
2. The detector matches `email` and `phone`.
3. The vault replaces them with `tok_email_d_...` and `tok_phone_d_...`.
4. The AI gateway sends only the tokens upstream.
5. The provider answers using the tokens.
6. Haven restores the real values in the response, but only inside your environment.
7. The audit chain records what was detected, tokenized, revealed or refused.

A reveal is a separate request. It needs a policy that allows the role, field and purpose. It is rate-limited, time-windowed, network-scoped and audited.

#### What the audit can and cannot prove

It can prove that the stored events form an unbroken chain from the point you trust, and that a checkpoint signed the head at a point in time. It cannot prove that every possible action was logged, that the host was uncompromised, or that a regulator will accept it. Evidence is necessary, not sufficient.

#### The five questions you can now answer

1. **Where does detection run?** In your environment, before egress, inside the Haven process.
2. **Why not just encrypt everything?** Encryption hides content but not equality or format; tokens keep the model useful while the vault holds the plaintext.
3. **What stops a rogue reveal?** Deny-by-default policy, role/field/purpose checks, time and network windows, rate limits and audit.
4. **What does a checkpoint prove?** That the chain head had a specific value and signature at a specific time.
5. **What is not solved?** TLS, key rotation/KMS, HA, true streaming, vendor connectors, HTTP proxy, Arabic-Indic digit normalization and legal certification.

#### Glossary

| Term | Meaning |
| --- | --- |
| **PII** | Personally identifiable information; data that can identify a person directly or indirectly |
| **Token** | A stable reference that replaces a sensitive value |
| **Vault** | The encrypted store and mapping between tokens and values |
| **Blind index** | A keyed hash that allows equality lookup without decryption |
| **Policy** | A rule that decides whether an action is allowed or denied |
| **Deny-overrides** | If any rule denies, the request is denied, even if another rule allows |
| **DSR** | Data subject request: access, export, correction or erasure |
| **Audit chain** | A sequence of events where each hash covers the previous hash |
| **Checkpoint** | A signed statement about the chain head at a point in time |
| **SSE** | Server-sent events, the streaming format used by chat APIs |
| **CIDR** | A compact notation for an IP network range, such as `10.0.0.0/8` |
| **KMS** | Key management service; a secure home for encryption keys |
| **DLP** | Data loss prevention; a broader class of monitoring and blocking tools |

#### If you remember one thing

The model does not need the name. It needs a stable reference, the surrounding context and a way to restore the answer inside your boundary. That is the whole design.

---

## Repo tour

```
cmd/haven              CLI: init, serve, scan, doctor
internal/detect        19 packs, regexes, validators, Arabic names
internal/crypto        AES-256-GCM, tokens, blind index, masks
internal/vault         tokenize / reveal / erase / text / blind lookup
internal/policy        deny-overrides, roles, purposes, rates, time, CIDR
internal/audit         hash chain, HMAC checkpoints, verification
internal/store         SQLite schema and queries
internal/api           HTTP routes, auth, DSR, log redaction, AI gateway
web                    embedded console
sdk/typescript         zero-dependency TypeScript client
sdk/python             zero-dependency Python client
website                static marketing site, live demo, game, preview
docs                   architecture, roadmap, improvements, OpenAPI
scripts                site link checker
tests                  API smoke script
deploy                 container entrypoint
```

Start with [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) if you want the design. Start with [`website/`](website/) if you want the product story. Start with [`internal/vault`](internal/vault) if you want the core.

---

## Deploy

### Single binary

```bash
make build
./bin/haven init --dir /var/lib/haven --org "Acme" --country AE
./bin/haven serve --dir /var/lib/haven --addr :8080
```

Put a TLS terminator in front of it. Keep the data directory on encrypted storage. Back up `master.key` separately from `haven.db`.

### Docker

```bash
docker build -t haven:0.1.0 .
docker run -d --name haven \
  -p 8080:8080 \
  -v haven-data:/data \
  -e OPENAI_API_KEY=sk-... \
  haven:0.1.0
```

Use the Compose file for a local stack. The image runs as a non-root user and initializes `/data` on first boot.

### GitHub Pages

The marketing site and browser demos in `website/` deploy from the generated `gh-pages` branch. Run [`scripts/deploy_pages.sh`](scripts/deploy_pages.sh) after changing site files; it checks the `/haven/` subpath links and force-pushes the static files to `gh-pages`. All site links are relative so the same files work locally, on Pages and behind any prefix.

### Health check

```bash
curl -s http://127.0.0.1:8080/healthz | jq .
```

---

## Contributing

Haven is proprietary software, but the source is published for evaluation and the maintainers welcome focused contributions.

- Read [`CONTRIBUTING.md`](CONTRIBUTING.md) before opening a PR.
- Report security issues privately, following [`SECURITY.md`](SECURITY.md).
- Use GitHub Issues for bugs and GitHub Discussions for questions.
- Run `go test ./...`, `go vet ./...`, `gofmt -l cmd internal web` and `python3 scripts/check_site.py` before opening a PR.
- If you change a public claim, update the README, `docs/` and `docs/openapi.yaml` in the same PR.

Commercial licensing: contact the maintainers through the repository.

---

## Status and roadmap

- **v0.1.0 developer preview:** vault, detection, policy, audit, AI gateway, log redaction, DSR, SDKs, Docker and the static site.
- **Next:** key rotation and KMS, true streaming, HTTP proxy, vendor connectors, Postgres/HA, DSR UI, more country packs and deeper Arabic normalization.

See [`docs/ROADMAP.md`](docs/ROADMAP.md) and [`docs/IMPROVEMENTS.md`](docs/IMPROVEMENTS.md).

---

## License

Proprietary. Copyright (c) 2026 Haven. All rights reserved.

The source is published for viewing and non-production evaluation. Production use, modification, redistribution, hosting as a service, or inclusion in another product requires a separate written commercial license. See [`LICENSE`](LICENSE).

Haven is not a certified compliance product and does not provide legal advice.
