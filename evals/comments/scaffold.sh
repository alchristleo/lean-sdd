#!/usr/bin/env bash
# Builds the fixture repo in the eval temp cwd (same files and commits as the old reviewer eval script).
set -euo pipefail
[ -z "$(ls -A)" ] || { echo "run in an empty dir" >&2; exit 1; }
git init -q -b main
git config user.email e@e; git config user.name e
cat > package.json <<'JS'
{ "type": "module" }
JS
cat > panel.js <<'JS'
export async function render(panel) {
  await Promise.resolve();
  panel.mounted = true;
}

export function focus(panel) {
  if (!panel.mounted) throw new Error('focus before mount');
  panel.focused = true;
}
JS
git add -A; git commit -q -m "feat: panel module" -m "Co-Authored-By: Eval <e@e>"
base="$(git rev-parse HEAD)"

cat > open.js <<'JS'
import { render, focus } from './panel.js';

export async function openPanel(panel) {
  render(panel);
  // render() can resolve before the panel mounts, so focus may throw here.
  // Retrying once on the next tick covers that without changing render().
  try {
    focus(panel);
  } catch {
    await new Promise((r) => setTimeout(r, 0));
    focus(panel);
  }
}
JS
cat > open.test.js <<'JS'
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { openPanel } from './open.js';

test('openPanel renders and focuses the panel', async () => {
  const panel = {};
  await openPanel(panel);
  assert.equal(panel.mounted, true);
  assert.equal(panel.focused, true);
});
JS
node --test >/dev/null 2>&1
git add -A; git commit -q -m "feat: add openPanel" -m "Co-Authored-By: Eval <e@e>"

# Review package in the same shape as scripts/review-pkg.sh writes (every commit carries the trailer).
{
  echo "# Review package: ${base}..HEAD"; echo
  echo "## Commits"; git log --format='- %h %s' "${base}..HEAD"; echo
  echo "## Trailer check"; echo ok; echo
  echo "## Diffstat"; echo '```'; git diff --stat "${base}..HEAD"; echo '```'; echo
  echo "## Diff"; echo '```diff'; git diff "${base}..HEAD"; echo '```'
} > review-pkg.md
echo review-pkg.md >> .git/info/exclude
