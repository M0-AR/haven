# Haven vs. Onshore, and what comes next

This document records the teardown, the parity target, and the deliberate improvements. It is a product/engineering note, not marketing copy.

## Onshore baseline (as observed)

- Public repo published 2026-11-22, AGPL-3.0, 0 stars, 1 contributor.
- Go data plane + TypeScript/Fastify control API + Next.js console.
- Public `ee/` directory in the open repo, no releases, no cloud, no pricing.
- 18 country packs.
- Core wedge: tokenize data before it reaches an AI model, restore it in the response.
- Adjacent modules: log redaction, HTTP proxy, file redaction, secure collect, discovery, connectors.
- Contact: uche@zetliq.com.

The product thesis is strong. The execution surface is early and the licensing is restrictive for commercial adopters.

## Parity today

| Capability | Onshore | Haven v0.1 |
| --- | --- | --- |
| Country packs | 18 | 19 |
| Go data plane | Yes | Yes |
| Embedded console | No (Next.js) | Yes (single binary) |
| AI gateway | Yes | Yes (OpenAI-shaped; Anthropic translation) |
| Tokenize / reveal | Yes | Yes |
| Policy engine | Yes | Yes (deny-overrides, masks, rate, time, CIDR) |
| Audit | Yes | Yes (hash chain + HMAC checkpoints) |
| Log redaction | Yes | Yes (`POST /v1/logs/redact`) |
| HTTP proxy | Yes | Not yet |
| File redaction | Yes | Not yet |
| Data subject export/erase | Not observed | Yes |
| Policy simulation | Not observed | Yes |
| TypeScript/Python SDKs | Partial | Yes |
| Docker | Not observed | Yes |
| Clean license | AGPL + `ee/` | Proprietary while boundary is decided |

## Improvements already shipped

1. **Arabic-first detector.** Arabic name patterns, Gulf ID validators, bilingual addresses. Arabic-Indic digit normalization is not implemented yet.
2. **19 packs, not 18.** Added Ghana and expanded entity coverage.
3. **Default-deny reveal.** Onshore exposes reveal too casually; Haven treats it as a privileged action.
4. **Signed audit checkpoints.** Hash chains alone are not enough; the head is HMAC-signed for offline verification.
5. **Policy simulation.** Answer "would this be allowed?" without burning rate limits or writing audit noise.
6. **DSR primitives.** Subject export and erasure are first-class API calls.
7. **Log egress redaction.** A practical first integration that does not require a proxy rewrite.
8. **Single binary + embedded console.** No Node runtime, no build pipeline, one artifact to ship.
9. **Zero-dependency SDKs.** TypeScript and Python clients with no transitive supply-chain surface.
10. **Docker-first deployment.** First boot initializes and prints the bootstrap token.

## Gaps we should close next

| Gap | Why it matters | Effort |
| --- | --- | --- |
| True streaming AI gateway | Buffered SSE feels slow and breaks tool-call streaming | M |
| HTTP egress proxy | The cleanest way to protect existing apps without code changes | L |
| File redaction | Contracts, CSVs, PDFs are where the data actually is | M |
| Vendor connectors | Zendesk/Salesforce/Snowflake are the real data paths | L |
| KMS/HSM + key rotation | The current on-disk master key is a developer default | M |
| Postgres + HA | SQLite is a single-node story | L |
| Console DSR view | API-only DSR is not usable by compliance teams | S |
| Policy authoring UI | JSON-only policies are a developer tool | S |
| Evidence PDF | Auditors want a signed artifact, not JSON | S |
| Discovery | You cannot protect what you cannot find | L |
| Managed regional cloud | The recurring-revenue product | XL |

## What "millions times better" actually means

The multiplier is not another feature checklist. It is trust plus distribution:

1. **Trust:** auditor-grade evidence, clear data-flow proof, no plaintext egress, independent verification.
2. **Distribution:** SDKs, proxy, connectors, and a console that a 10-person team can adopt in an afternoon.
3. **Localization:** Arabic-first detection and Gulf residency are a wedge the global vendors underserve.
4. **Economics:** self-host for developers, managed in-region for enterprises. The free tier should be genuinely useful.

## Suggested sequencing

1. Harden the core: key management, streaming, proxy.
2. Win the first integration: log redaction for AI observability pipelines.
3. Add file redaction and one connector (Zendesk or Snowflake).
4. Package a managed UAE cell with a signed evidence bundle.
5. Publish benchmark numbers: detection precision/recall, p95 latency, redaction overhead.
6. Pursue an independent security review and a SOC 2 readiness assessment.
