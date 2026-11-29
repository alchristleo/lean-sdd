#!/usr/bin/env bash
# Per A/B case: the hidden suite must fail on the fixture and pass on fixture + reference.patch.
# m-rename also needs the old-term grep to fail before and pass after the reference.
# Usage: scripts/dev/ab-selftest.sh [case...]   (default: every dir under ab-eval/hidden)
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
hidden="$root/ab-eval/hidden"
cases=("$@")
[ ${#cases[@]} -gt 0 ] || mapfile -t cases < <(cd "$hidden" && ls -d */ | tr -d /)
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
fail=0
miss() { echo "selftest FAIL: $1" >&2; fail=1; }

# Old-term grep for m-rename: prints hits not covered by the allowlist.
old_term_hits() {
  local dir="$1" allow="$2"
  (cd "$dir" && grep -rniI --exclude-dir=.git -e warehouse . | sed 's|^\./||' || true) |
    grep -v -E -f <(grep -v -e '^#' -e '^$' "$allow") || true
}

for c in "${cases[@]}"; do
  hd="$hidden/$c"
  [ -d "$hd" ] || { miss "no hidden dir for $c"; continue; }
  w="$tmp/$c"; mkdir -p "$w"; cp -R "$root/ab-eval/fixture/." "$w"
  if [ "$c" = m-rename ] && [ -z "$(old_term_hits "$w" "$hd/grep-allowlist.txt")" ]; then
    miss "$c: old-term grep is clean on the bare fixture"
  fi
  cp "$hd"/*_test.go "$w/"
  if (cd "$w" && go test ./... >/dev/null 2>&1); then miss "$c: hidden suite passes on the bare fixture"; fi
  (cd "$w" && git init -q && git apply "$hd/reference.patch") || { miss "$c: reference.patch does not apply"; continue; }
  (cd "$w" && go test ./... >/dev/null 2>&1) || miss "$c: hidden suite fails on fixture + reference"
  (cd "$hd" && for f in *_test.go; do rm -f "$w/$f"; done)
  if [ "$c" = m-rename ] && [ -n "$(old_term_hits "$w" "$hd/grep-allowlist.txt")" ]; then
    miss "$c: old-term grep finds hits after the reference"
  fi
done
[ "$fail" = 0 ] || exit 1
echo "selftest ok ${cases[*]}"
