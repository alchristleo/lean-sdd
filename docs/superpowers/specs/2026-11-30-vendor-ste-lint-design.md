# Vendor ste-lint, drop the asd-ste100 skill — design

## Goal

Keep the wording linter the full-edition implementers run. Stop shipping the `asd-ste100` skill,
which no lean-sdd step loads (agents are told not to read it since 2026-10-25, CHANGELOG L83).

## Non-goals

- No change to the linter's code or rules.
- No CI step that runs the linter (Backlog).
- No change to lite's wording rules: lite keeps its inline 3 rules and no linter.

## Decisions

- **Linter location.** Shapes: (a) `scripts/ste-lint.py` with the license text only in
  `THIRD_PARTY_NOTICES.md`; (b) `scripts/vendor/asd-ste100/ste-lint.py` + `LICENSE` beside it.
  Pick (b): the MIT notice travels with the copy, and the path says the file is vendored.
  The file stays byte-identical to the current copy (its docstring names the upstream SKILL.md, which
  `THIRD_PARTY_NOTICES.md` explains).
- **Skill removal.** Delete `skills/asd-ste100/` and `plugin-lite/skills/asd-ste100/`, the
  `build-lite.py` COPY entries, and the `lite-edits.md` section for that skill. Lite ships 1 skill.
- **Agent text.** Both implementer agents drop "Do not read the asd-ste100 skill file." (the skill
  is gone). Full agents point `ste-lint` at the new path. Lite agents are rebuilt, no path.
- **Version.** Users lose the `lean-sdd:asd-ste100` skill: bump both manifests to 0.1.13, add a
  CHANGELOG line, release on owner yes.
- **Docs.** README and lite README: "2 skills"/"two skills" → 1 skill, drop "Both ship skills named
  `lean-sdd` and `asd-ste100`" (the collision note keeps `lean-sdd`). Credits keep the asd-ste100
  link, reworded "the vendored wording linter". Users who want the STE skill install upstream.

## Design

Mechanical move: `git mv` linter + LICENSE, `git rm` the rest (SKILL.md, examples, references),
edit the references, rebuild lite with `python3 -I scripts/dev/build-lite.py`.

Files beyond the moved ones (pre-mortem list):
- `scripts/dev/lite-edits.md`: the two agent anchors (L161, L170) name the old path and hold the
  "Do not read…" sentence, so they change with the agent text; delete the `skills/asd-ste100/SKILL.md`
  section.
- `scripts/dev/build-lite.py`: COPY entries and the lite README template (L21, L41).
- `test/check.sh`: AC5 count and label (L240, L247); drop the dead `--exclude-dir=asd-ste100` (L234).
- `test/install-smoke.sh`: L2 comment, L33, L99.
- `README.md` L50, L53, L57, L71, L106, L324; `THIRD_PARTY_NOTICES.md` (new path, "vendored linter").
- Removing the skill breaks nobody's workflow (lean-sdd never loads it), but it disappears from
  existing installs on update. The CHANGELOG line and the v0.1.13 release notes say so and point to
  upstream [danyuchn/asd-ste100-skill](https://github.com/danyuchn/asd-ste100-skill). No README note.

Known, unchanged: the full agents already rely on `${CLAUDE_PLUGIN_ROOT}` in their body text; this
milestone only changes the path after it.

## Acceptance criteria

1. Skill gone from both editions: `test ! -e skills/asd-ste100 && test ! -e plugin-lite/skills/asd-ste100`
2. Linter and license moved unchanged and the linter runs:
   `git show 06e8ddc:skills/asd-ste100/scripts/ste-lint.py | cmp - scripts/vendor/asd-ste100/ste-lint.py && git show 06e8ddc:skills/asd-ste100/LICENSE | cmp - scripts/vendor/asd-ste100/LICENSE && python3 -I scripts/vendor/asd-ste100/ste-lint.py --selftest`
3. No stale reference, repo-wide: `grep -rnE 'skills/asd-ste100|asd-ste100 skill|2 skills|two skills|Both ship skills|exclude-dir=asd-ste100|The skill in|asd-ste100 \(bundled\)|Teng: the bundled' --exclude-dir=.git . | grep -vE '^(\./)?(docs/superpowers/|skills/lean-sdd/CHANGELOG\.md)'` prints nothing. Allowlist: `docs/superpowers/` (history of past milestones), the CHANGELOG (dated history lines).
4. Full agents name the new path once each: `test "$(grep -c 'scripts/vendor/asd-ste100/ste-lint.py' agents/sdd-implementer.md agents/sdd-implementer-lite.md | cut -d: -f2 | tr -d '\n')" = 11`
5. All CI checks pass, lite rebuilt with 1 skill: `for c in guard export readme hero compare install fieldnotes lite version version-selftest ci ci-selftest; do test/check.sh $c || exit 1; done` and `claude plugin validate --profile directory plugin-lite`
6. Install smoke expects 1 skill in both editions: `grep -c 'skills" -eq 1' test/install-smoke.sh` prints 2. (Running the smoke needs network: `check: owner at gate`, optional.)
7. Version 0.1.13 in both manifests + a CHANGELOG line: `grep -c '"version": "0.1.13"' .claude-plugin/plugin.json plugin-lite/.claude-plugin/plugin.json && grep -c '^2026-11-30.*asd-ste100' skills/lean-sdd/CHANGELOG.md`
8. README and lite README wording is clear to a plugin user choosing an edition: `check: seat panel-cdo`.

## Status (converged 2026-11-30)

Base 06e8ddc, HEAD 4c656f2. Every Check command was run as written.

| # | criterion | verdict | evidence |
|---|-----------|---------|----------|
| 1 | skill gone from both editions | VERIFIED | `test ! -e skills/asd-ste100 && test ! -e plugin-lite/skills/asd-ste100`, rc=0 |
| 2 | linter and license moved unchanged, selftest | VERIFIED | both `cmp` silent, `ste-lint.py --selftest` prints `selftest OK` |
| 3 | no stale reference repo-wide | VERIFIED | grep pipeline prints nothing |
| 4 | agents name new path once each | VERIFIED | counts 1 and 1, `= 11` test rc=0 |
| 5 | CI checks and lite validate | VERIFIED | all 12 `test/check.sh` checks rc=0 (last: `ci-selftest ok selftest tracked-eval-results`); `claude plugin validate --profile directory plugin-lite` prints `Validation passed` |
| 6 | install smoke expects 1 skill in both | VERIFIED (grep part) | `grep -c 'skills" -eq 1' test/install-smoke.sh` prints 2; network smoke run not done (optional, owner) |
| 7 | version 0.1.13 + CHANGELOG line | VERIFIED | both manifests count 1, CHANGELOG count 1 |
| 8 | README wording clear to plugin user | VERIFIED | ledger `SEAT cdo pass 357d9ed AC8 re-run on fix diff, no regressions`; later commits (4c656f2) touch only the plan ledger |

Open findings: none. The panel cdo should=1 was handled by `TRIAGE fixed=2 dismissed=1 backlog=1`; the later nit (357d9ed, nit=1) is not a must or should.

Deviations: none. Timing criteria: none.
