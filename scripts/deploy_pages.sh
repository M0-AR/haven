#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
REMOTE="${1:-origin}"
BRANCH="gh-pages"
REV="$(git -C "$ROOT" rev-parse --short HEAD)"

if ! git -C "$ROOT" diff --quiet -- website; then
  echo "warning: website/ has uncommitted changes; deploying the working tree" >&2
fi

python3 "$ROOT/scripts/check_site.py"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
cp -a "$ROOT/website/." "$TMP/"

NAME="$(git -C "$ROOT" config --get user.name || true)"
EMAIL="$(git -C "$ROOT" config --get user.email || true)"
NAME="${NAME:-Haven deploy}"
EMAIL="${EMAIL:-deploy@haven.invalid}"

git -C "$TMP" init -q -b "$BRANCH"
git -C "$TMP" add -A
git -C "$TMP" -c user.name="$NAME" -c user.email="$EMAIL" commit -q -m "Deploy site from $REV"
git -C "$TMP" remote add origin "$(git -C "$ROOT" remote get-url "$REMOTE")"
git -C "$TMP" push -q --force origin "$BRANCH"

printf 'Deployed %s to %s %s\n' "$REV" "$REMOTE" "$BRANCH"
