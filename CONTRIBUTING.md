# Contributing to Haven

Thanks for taking the time to improve Haven. This repository is proprietary
(see [LICENSE](LICENSE)), but contributions are welcome at the maintainers'
discretion.

## Before you start

- For a bug, open an issue with a minimal reproduction.
- For a security issue, follow [SECURITY.md](SECURITY.md). Do not open a public
  issue.
- For a large feature, open an issue first so we can agree on scope.
- By submitting a pull request, you agree to the contribution terms in
  [LICENSE](LICENSE): you grant Haven a perpetual, irrevocable, worldwide,
  royalty-free license to use and commercialize your contribution.

## Development setup

Requirements:

- Go 1.26 or newer.
- Node.js 20 or newer for the TypeScript SDK.
- Python 3.10 or newer for the Python SDK.
- Docker, only if you want to test the container image.

```bash
git clone https://github.com/M0-AR/haven.git
cd haven
make test
make vet
make build
```

Run the server locally:

```bash
make init
make run
```

The console is at <http://127.0.0.1:8080>. `make init` prints the bootstrap
token once.

## What to run before opening a pull request

```bash
gofmt -w cmd internal web
go vet ./...
go test ./...
go build ./cmd/haven
python3 scripts/check_site.py
```

If you changed the website, also open it under a subpath, because GitHub Pages
serves the site at `/haven/`:

```bash
mkdir -p /tmp/haven-pages/haven
cp -r website/. /tmp/haven-pages/haven/
python3 -m http.server 8091 --directory /tmp/haven-pages
# open http://127.0.0.1:8091/haven/
```

Maintainers deploy the site with `./scripts/deploy_pages.sh`. The `gh-pages`
branch is generated; do not edit it by hand.

## Code style

- Go: standard library first, `gofmt`, small packages, explicit errors. Do not
  add a dependency without a clear reason.
- JavaScript and TypeScript: no build step for the website; keep it readable
  and dependency-free. The SDK may use its existing toolchain.
- CSS: use the existing design tokens in `website/assets/styles.css`. Do not
  introduce a second visual language.
- HTML: semantic elements, one `h1` per page, labels for every input, and
  keyboard support for every interaction.
- Docs: short sentences, concrete examples, no unverified claims. If you change
  behavior, update the README, `docs/`, and `docs/openapi.yaml` in the same
  pull request.

## Commit messages

Use a short imperative subject, then a body when the reason is not obvious.

```text
detect: prefer Emirates ID over credit card for Luhn-valid IDs

Both patterns can match a 15-digit value. Rank the more specific
jurisdiction type first so production labels are stable.
```

Prefixes we use: `api:`, `audit:`, `detect:`, `policy:`, `store:`, `web:`,
`site:`, `docs:`, `sdk:`, `ci:`, `release:`.

## Pull request checklist

- [ ] Tests cover the change, or the change is documentation-only.
- [ ] `go test ./...` and `go vet ./...` pass.
- [ ] `gofmt` is clean.
- [ ] The website still works under `/haven/` if it changed.
- [ ] New UI is keyboard accessible and has no console errors.
- [ ] No secrets, tokens, personal data, or generated databases are committed.
- [ ] Public claims match the implementation and the limitations section.

## Reporting a problem

- Bugs and feature requests: GitHub Issues.
- Questions and usage help: GitHub Discussions.
- Security: [SECURITY.md](SECURITY.md).
- Commercial licensing: contact the maintainers through the repository.
