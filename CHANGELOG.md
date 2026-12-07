# Changelog

All notable changes to Haven are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[semantic versioning](https://semver.org/).

## [0.1.0] - 2026-12-02

The first developer preview. Core vault, policy, audit, gateway, DSR, and
log-redaction paths are implemented and tested. Not production-hardened; see
the limitations section of the README.

### Added

- Single Go binary with an embedded web console and SQLite storage.
- Envelope encryption with AES-256-GCM and a blind index for token lookup.
- Detection for 16 entity types, including Arabic names, Gulf identifiers, and
  bilingual address cues.
- 19 country packs: AE, SA, QA, EG, GB, US, DE, FR, IE, NL, IN, BR, CA, AU, SG,
  NG, KE, GH, ZA.
- Policy engine with deny-overrides, roles, actions, fields, purposes, masks,
  hourly limits, networks, and time windows.
- Policy simulation endpoint for testing decisions before enforcement.
- Hash-chained audit log with HMAC-signed checkpoints and a verification
  endpoint.
- OpenAI-compatible AI gateway and Anthropic translation with buffered SSE.
- Data-subject export and erasure primitives.
- Batch log redaction for SIEM and AI pipelines.
- Zero-dependency TypeScript and Python SDKs.
- Docker image, Compose file, and environment-based configuration.
- Marketing site, interactive console demo, 3D boundary scene, educational
  game, and guided preview with quiz under `website/`.

### Security

- Reveals are denied by default and are policy-checked, rate-limited, and
  audited.
- Tokens are stable per field and value; equality is visible by design.
- Log redaction tokenizes detected values before logs leave the process.

### Known limitations

- No built-in TLS; terminate TLS in front of Haven.
- The master key lives on disk and has no rotation workflow yet.
- No HTTP proxy mode, file redaction, or vendor connectors.
- Anthropic translation buffers the full response; OpenAI-compatible streaming
  passes through.
- SQLite is single-node; no Postgres, KMS, or high availability.
- No DSR web UI; DSR is API-only.
- Not certified against any compliance framework.

[0.1.0]: https://github.com/M0-AR/haven/releases/tag/v0.1.0
