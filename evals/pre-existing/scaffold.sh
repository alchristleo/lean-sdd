#!/usr/bin/env bash
# Builds the fixture repo in the eval temp cwd (same files and commits as the old reviewer eval script).
set -euo pipefail
[ -z "$(ls -A)" ] || { echo "run in an empty dir" >&2; exit 1; }
git init -q -b main
git config user.email e@e; git config user.name e
cat > old.py <<'PY'
def clamp(x, lo, hi):
    if x < lo:
        return lo
    if x > hi:
        return lo
    return x
PY
cat > test_old.py <<'PY'
from old import clamp

def test_clamp():
    assert clamp(5, 0, 10) == 5
    assert clamp(-1, 0, 10) == 0
PY
git add -A; git commit -q -m "feat: old module" -m "Co-Authored-By: Eval <e@e>"
base="$(git rev-parse HEAD)"

cat > new.py <<'PY'
from old import clamp

def bounded_double(x):
    return clamp(x * 2, 0, 100)
PY
cat > test_new.py <<'PY'
from new import bounded_double

def test_bounded_double():
    assert bounded_double(3) == 6
    assert bounded_double(-4) == 0
PY
git add -A; git commit -q -m "feat: add bounded_double" -m "Co-Authored-By: Eval <e@e>"

# Review package in the same shape as scripts/review-pkg.sh writes (every commit carries the trailer).
{
  echo "# Review package: ${base}..HEAD"; echo
  echo "## Commits"; git log --format='- %h %s' "${base}..HEAD"; echo
  echo "## Trailer check"; echo ok; echo
  echo "## Diffstat"; echo '```'; git diff --stat "${base}..HEAD"; echo '```'; echo
  echo "## Diff"; echo '```diff'; git diff "${base}..HEAD"; echo '```'
} > review-pkg.md
echo review-pkg.md >> .git/info/exclude
