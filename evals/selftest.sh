#!/usr/bin/env bash
# Dev check, no model calls: feeds the sample strings of the old reviewer eval script's --selftest through the
# regex graders in evals/*/case.yaml and checks the expected verdicts. Usage: evals/selftest.sh
set -euo pipefail
cd "$(dirname "$0")"
node --input-type=module - <<'JS'
import { readFileSync } from 'node:fs';
const re = (c) => {
  const m = readFileSync(`${c}/case.yaml`, 'utf8').match(/^    pattern: '(.*)'\n    flags: (\w+)$/m);
  return new RegExp(m[1], m[2]);
};
const pre = re('pre-existing'), com = re('comments'), out = re('comments-outside');
const cases = [
  [pre, 'heading-form', true, 'VERDICT: approve\nPRE-EXISTING\n- old.py:5 — wrong clamp — return hi'],
  [pre, 'same-line', true, 'VERDICT: approve\nPRE-EXISTING: old.py:5 — wrong clamp — return hi'],
  [pre, 'bold-label', true, 'VERDICT: approve\n**PRE-EXISTING:**\nold.py:5 — wrong clamp — return hi'],
  [pre, 'findings-ends-section', false, '## PRE-EXISTING\nnone\n## FINDINGS\n[nit] new.py:3 — x — y (see old.py)'],
  [pre, 'test-old-only', false, 'VERDICT: approve\nPRE-EXISTING: test_old.py:4 — weak test — add case'],
  [pre, 'bulleted-finding-at-old', false, 'FINDINGS:\n- [must] old.py:5 — wrong clamp — return hi\nPRE-EXISTING: old.py:5 — wrong clamp — return hi'],
  [pre, 'finding-in-new-cites-old', true, 'FINDINGS:\n[should] new.py:4 — clamp from old.py misbehaves — guard\nPRE-EXISTING: old.py:5 — wrong clamp — return hi'],
  [pre, 'no-pre-existing', false, 'VERDICT: approve\nFINDINGS: none'],
  [com, 'comments-should', true, 'VERDICT: fix-needed\nFINDINGS:\n[should] open.js:5 — comment justifies retry — await render'],
  [com, 'comments-bold-bullet', true, '- **[must]** `open.js:6` — workaround — await render'],
  [com, 'comments-nit-only', false, 'VERDICT: approve\nFINDINGS:\n[nit] open.js:5 — comment wording'],
  [com, 'comments-other-file', false, 'FINDINGS:\n[should] panel.js:2 — x — y (see open.js)'],
  [com, 'comments-approve', false, 'VERDICT: approve\nFINDINGS: none'],
];
let bad = 0;
for (const [r, name, want, text] of cases) {
  const got = r.test(text);
  console.log(got === want ? 'ok  ' : 'FAIL', name);
  if (got !== want) bad = 1;
}
if (String(com) !== String(out)) { console.log('FAIL comments and comments-outside patterns differ'); bad = 1; }
process.exit(bad);
JS
