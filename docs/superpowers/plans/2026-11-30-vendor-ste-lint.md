# Vendor ste-lint, drop the asd-ste100 skill — plan

Spec: `docs/superpowers/specs/2026-11-30-vendor-ste-lint-design.md` (approved 2026-11-30). Base: 06e8ddc.

## T1 Move the linter, remove the skill, update references

- agent: sdd-implementer-lite. depends-on: none.
- files: `scripts/vendor/asd-ste100/{ste-lint.py,LICENSE}` (git mv, unchanged bytes), delete
  `skills/asd-ste100/` and `plugin-lite/skills/asd-ste100/`; edit `agents/sdd-implementer.md`,
  `agents/sdd-implementer-lite.md`, `scripts/dev/lite-edits.md`, `scripts/dev/build-lite.py`,
  `test/check.sh`, `test/install-smoke.sh`, `README.md`, `THIRD_PARTY_NOTICES.md`; rebuild
  `plugin-lite/` with `python3 -I scripts/dev/build-lite.py`; bump both manifests to 0.1.13;
  `docs/explainer.html` eyebrow "MIT · v0.1.13"; one `skills/lean-sdd/CHANGELOG.md` line dated 2026-11-30.
- interfaces: agent wording line keeps its 3 rules and "Language conventions win"; full agents run
  `python3 -I "${CLAUDE_PLUGIN_ROOT}"/scripts/vendor/asd-ste100/ste-lint.py <changed .md files>`;
  lite agents keep "Re-read the docs you wrote and fix every violation." (no path).
- acceptance tests: spec AC1–AC7 commands, each green; AC3 is the repo-wide grep with its allowlist.
- constraints: no change to the linter's code; README credit line says "the vendored wording
  linter"; the `asd-ste100` linter bullets in README and lite README stay (still true).

## Backlog

- CI step running `ste-lint.py --selftest` (cut in spec).
- README.md:52 is ~106 chars after the linter rename; rewrap.
- cdo PRE-EXISTING: the lite drop list appears in README and in plugin-lite/README; check whether one copy is enough.

## Ledger

USAGE start 0
T1 done 5716f55 sdd-implementer-lite moved linter, removed skill, AC1-7 green
T1 review approve 5716f55 sdd-reviewer-lite AC1-7 rerun green, lite rebuild identical
PANEL design skipped no new non-test code (move + deletions)
PANEL security skipped scope gate: no trust boundary
PANEL correctness 291cfa8 must=0 should=0 nit=0
PANEL cdo 291cfa8 must=0 should=1 nit=2
DISMISSED cdo should CHANGELOG user notice: fixed maintainer format, user notice goes in v0.1.13 release notes (owner yes)
T1 coord 291aaf8 README/notices wording nits: ste-lint.py name, vendors
TRIAGE fixed=2 dismissed=1 backlog=1
PANEL cdo 357d9ed must=0 should=0 nit=1
SEAT cdo pass 357d9ed AC8 re-run on fix diff, no regressions
CONVERGE ac87627 8/8 VERIFIED
