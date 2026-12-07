# Security policy

Haven handles credentials, personal data, and audit evidence. We take reports
seriously and prefer private disclosure.

## Supported versions

| Version | Supported |
| --- | --- |
| 0.1.x | Yes, security fixes |
| Older | No |

Haven is a developer preview. It has not been certified against any compliance
framework, and it is not recommended for production personal data until the
hardening work in [docs/ROADMAP.md](docs/ROADMAP.md) is complete.

## Reporting a vulnerability

Do not open a public issue for a security problem.

Use GitHub's private vulnerability reporting on this repository:

1. Open the **Security** tab.
2. Choose **Report a vulnerability**.
3. Include the affected version or commit, a minimal reproduction, impact, and
   any suggested fix.

If private reporting is unavailable, open a minimal public issue asking for a
private channel. Do not include exploit details, secrets, or personal data.

## What to include

- Haven version (`haven version`) and how it was run (binary, Docker, source).
- Configuration relevant to the issue, with secrets and keys redacted.
- Steps to reproduce, expected behavior, and observed behavior.
- Whether the issue requires a valid API key, the bootstrap token, or local
  access to the data directory.

## Scope

In scope:

- Authentication and authorization bypasses.
- Tokenization, detokenization, or policy-engine flaws.
- Audit-chain integrity or checkpoint forgery.
- Cross-tenant or cross-subject data exposure.
- Injection, path traversal, SSRF, or unsafe deserialization.
- Leaks of secrets, plaintext, or personal data in logs, errors, or exports.

Out of scope:

- Missing TLS termination, reverse-proxy configuration, or host hardening.
- Rate limiting at the edge, WAF rules, or DDoS protection.
- Vulnerabilities in upstream AI providers or third-party services.
- Reports that require a compromised host, root access, or a stolen master key.
- Social engineering and physical access.

## Response targets

- Acknowledgment: within 3 business days.
- Initial triage: within 7 business days.
- Fix or mitigation plan: within 30 days for confirmed high-severity issues.

These are targets, not contractual commitments. We will keep you informed and
credit you if you want credit.

## Safe harbor

We will not pursue legal action for good-faith research that follows this
policy, stays within your own deployment, avoids privacy violations and
service disruption, and gives us reasonable time to fix the issue before
public disclosure.

## Hardening checklist for operators

- Terminate TLS in front of Haven. Haven itself serves plain HTTP.
- Keep `master.key` and the data directory off backups that leave the region.
- Use scoped API keys; keep the bootstrap token for break-glass only.
- Put Haven behind a private network and restrict who can reach the console.
- Rotate keys and review the audit chain regularly.
- Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and the limitations section
  of the README before handling real data.
