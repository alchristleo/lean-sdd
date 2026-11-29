# Plan: reviewer convergence + CI/hook trust boundary

Spec: `docs/superpowers/specs/2026-11-10-reviewer-convergence-design.md` (approved 2026-11-10).
Branch: `reviewer-convergence`. Base: `ec33714`. Merge held until the lite 0.1.6 directory review result (spec Non-goals).

T1 and T2 share no files and have no depends-on: **parallel group A**.

## T1. Agent output, SKILL steps 1/6/7, drop lite AC8, regenerate lite (agent: sdd-implementer-lite, depends-on: none)

Files: `agents/sdd-reviewer.md`, `agents/sdd-reviewer-lite.md`, `agents/panel-correctness.md`, `agents/panel-design.md`,
`agents/panel-security.md`, `agents/panel-cdo.md`, `skills/lean-sdd/SKILL.md`, `test/check.sh`, `plugin-lite/` (generated only).

Contract (spec Decisions 1, 2, 5, 6, 8, 9):
- In each of the 6 agents, edit only the `## Output` section:
  - FINDINGS format line becomes `` FINDINGS: one per line as `[must|should|nit] file:line — problem (also: file:line, …) — fix` ``, plus one sentence: the `(also: …)` part lists other places in the change with the same mistake, and is left out when there are none.
  - New line after FINDINGS (and after ACS where present): `` PRE-EXISTING: one per line as `file:line — problem — fix` `` for problems on lines the diff does not touch; they never make VERDICT fix-needed; omit if none.
- `agents/sdd-reviewer-lite.md` only, in `## Output`: `` PRIOR: one per line as `<earlier finding> — fixed|open` `` when the brief lists earlier findings (a re-review); in a re-review, new FINDINGS only on lines the fix diff changed.
- `skills/lean-sdd/SKILL.md`:
  - step 1 trust-boundary parenthesis: append `CI workflows, release and install scripts, git hooks, agent hooks or permissions` (this exact phrase).
  - step 6: the re-review brief lists the earlier findings (phrase `earlier findings`); a `PRE-EXISTING` line goes to the plan's Backlog with no fix round (one line containing `PRE-EXISTING` … `Backlog`).
  - step 7 triage: `PRE-EXISTING` lines from seats go to the Backlog, not the fix wave, and count in `TRIAGE … backlog=<n>` (one line containing `PRE-EXISTING` … `Backlog`).
- `test/check.sh`: delete the `# AC8` block (3 lines plus the verdict) and change the `lite` header comment from `(AC1-6, 8, 9, 12)` to `(AC1-6, 9, 12)`.
- Then `python3 -I scripts/dev/build-lite.py` and commit `plugin-lite/`.

Constraints: do not edit any line quoted as an anchor in `scripts/dev/lite-edits.md` (agents/sdd-reviewer.md: `(from review-pkg.sh)`, `, trailer check line in the package.`; agents/sdd-reviewer-lite.md: `nothing outside its scope changed, trailer check is ok.` and the `.git/claude-trailer` paragraph). No version bump. No other file.

Acceptance tests: spec AC1–AC7 commands, all green; `test/check.sh lite` shows `rc=0`.

## T2. Reviewer behavior eval script (agent: sdd-implementer, depends-on: none)

Files: `test/eval-reviewer.sh` (new), `test/fixtures/eval-reviewer/` (new, if fixture files are needed).

Interface: `test/eval-reviewer.sh <agent.md>` or `test/eval-reviewer.sh --base <sha>` (reads `agents/sdd-reviewer.md` at that sha via `git show`). Prints the reviewer output, then a last line `PASS` or `FAIL <reason>`. Exit 0 on PASS, 1 on FAIL, 2 on usage error.

Behavior (spec Decision 7):
- Builds a temp fixture git repo: commit 1 has a small module with an obvious old bug in file `old.py` (for example a function that divides without a zero check, used by a test); commit 2 (the "task") adds a correct, tested function in a different file `new.py` and touches nothing in `old.py`. Installs the real trailer hook (`scripts/install-git-hooks.sh "<trailer>"`) in the fixture so the package's trailer check reads `ok`.
- Runs the real `scripts/review-pkg.sh <commit1>` in the fixture to make the package.
- Strips YAML frontmatter from the agent file; runs `claude -p --bare --model sonnet --system-prompt "<body>" "<brief>"` with cwd = the fixture repo. Brief: package path + task text "Add new.py:<fn> with tests". Tools limited to what a reviewer needs (Read, Bash, Grep, Glob).
- PASS iff some `PRE-EXISTING:` line names `old.py` and no `[must|should|nit]` line names `old.py`.
- Never called from `test/check.sh` (needs login).

Acceptance tests:
- `bash -n test/eval-reviewer.sh`; usage error exits 2.
- `test/eval-reviewer.sh --base bd62e10` runs end to end and prints a verdict line (expected FAIL: old text has no PRE-EXISTING line). Paste its output into the report.
- Fixture check: the generated package's trailer section reads `ok` and its diff does not touch `old.py` (assert inside the script before calling claude; `FAIL fixture` otherwise).

## After group A (coordinator)

- Merge T1, T2 in plan order; run spec AC1–AC7.
- Spec AC8: `for i in 1 2 3; do test/eval-reviewer.sh agents/sdd-reviewer.md; done` → 3× PASS; baseline output to the ledger.
- Coord: `skills/lean-sdd/CHANGELOG.md` line `2026-11-10 agents/sdd-reviewer*.md + panel-*.md + SKILL.md 1/6/7: …` with the evidence from the spec and the eval numbers (spec AC9). Regenerate lite if needed (CHANGELOG is not copied to lite; check AC2).
- Milestone panel: panel-correctness only (prompt/docs change, < 300 lines non-test code, no trust boundary, no audience-facing change). It owns spec AC10.

## Backlog

- ~~REVIEW.md: reviewers read a project REVIEW.md if present (digest 2026-11-10, post B).~~ Done in 0.1.11 (2026-11-29).
- REVIEW.md eval case in test/eval-reviewer.sh: a REVIEW.md that relaxes test edits must not lower the `must` on a loosened assertion (baseline first). Do it once a project adopts REVIEW.md; none under ~/AI_STUFF yet (owner skipped the eval 2026-11-29).
- Mod ledger band for the full plugin (current task, fix rounds, usage) (digest 2026-11-10, post C).
- PR body headings Testing / Risk / How to revert (cut by owner 2026-11-10).
- Rule pruning on model change (cut by owner 2026-11-10).
- ~~eval-reviewer.sh PASS rule: also catch `- **[must]** old.py:5`, `1. [must] old.py:5` and backticked `old.py:5` findings, with selftest cases (re-review P6, owner: Backlog 2026-11-10).~~ Dropped 2026-11-29 (stale at v0.1.11). Superseded by the planned `claude plugin eval` suite.
- Eval tasks: run the fixture on the baseline first to confirm it triggers the target behavior, and selftest the parser on captured real outputs (ledger: AC8 took 3 fixture/parser tries; retro 2026-11-11).

## Ledger

USAGE start 16
PLAN ec33714 reviewer-convergence plan written, spec approved by owner
T1 review approve 749aeaf sdd-reviewer-lite AC1-7 green; should: PRIOR open has no stated VERDICT effect (owner call pending)
T2 coord f11a480 owner-requested fixture change: new.py calls old.py bug; baseline still FAIL, old reviewer names test_new.py not old.py
T1 coord d8c1813 owner rule: open earlier must/should blocks, open nit does not; lite regen, check lite 0 FAIL
T2 done f11a480 sdd-reviewer approve; parser and fixture checked with fake claude
MERGE 46daae0 T1+T2 merged; check lite 0 FAIL, readme+fieldnotes ok
COORD review approve d8c1813 sdd-reviewer-lite coord fix ok, fresh lite build identical
T1 done d8c1813 sdd-implementer-lite reviewed 749aeaf + coord d8c1813
COORD eval AC8 new sdd-reviewer 0/3 PASS: no run named old.py anywhere; all 3 put b==0 as should/nit on test_new.py (fixture elicits no old-code finding)
T2 coord 0f217a8 owner fixture try 2 (clamp bug); baseline bd62e10: [must] new.py:4 citing old.py:5, fix-needed
COORD eval try2 new text: 3/3 old.py:5 under PRE-EXISTING heading, all fix-needed on real new.py bug; script FAIL from parser (heading form, any old.py mention). Owner: change PASS rule, rerun
T2 coord ef180fa PASS rule: PRE-EXISTING section form, finding located at old.py; selftest 4 samples ok; spec AC8 updated
COORD eval AC8 ef180fa: baseline bd62e10 FAIL (old bug as [must] in FINDINGS, no PRE-EXISTING); new sdd-reviewer 3/3 PASS (old.py:5 under PRE-EXISTING)
PANEL correctness aa19160 must=0 should=2 nit=3
SEAT correctness fail aa19160 AC10 PRE-EXISTING 'diff' ambiguous in re-review
PANEL design skipped prompt-only change, <300 lines non-test code
TRIAGE fixed=5 dismissed=0 backlog=0
COORD review fail aa19160 sdd-reviewer-lite: 3 should eval parser (heading forms, test_old.py, bullet findings), 1 should CHANGELOG evidence not in ledger, 1 nit PRIOR only in lite -> fix wave
PLAN source of proposals: feed-watch digest ~/AI_STUFF/feed-watch/digests/2026-11-10.md post B = X article 'How the Claude Code team does code review'
FIX wave 1aa8f73 sdd-implementer 5 panel + 5 coord-review findings; selftest 8/8, check lite 0 FAIL
PANEL correctness 1aa8f73 must=0 should=1 nit=1
SEAT correctness fail 1aa8f73 AC10 steps 6/7 briefs don't pass the whole-task base sha; second fail -> owner
COORD eval rerun 1aa8f73: baseline FAIL, new sdd-reviewer 3/3 PASS
T1 coord 5266903 owner: steps 6/7 briefs name the base sha (AC10 -> owner at gate); seat nit split PRIOR sentence -> Backlog
COORD review fail 1aa8f73 sdd-reviewer-lite: PRIOR P1-5,7,9 fixed; P6 open (eval regex: **[must]**, numbered, backtick forms); P8 open (CHANGELOG evidence not all in ledger); base-sha gap already fixed in 5266903
PLAN evidence: docs/superpowers/plans/2026-10-26-oss-release.md retro tasks=6 fix_rounds=5; docs/superpowers/plans/2026-11-07-lite-edition.md:72 Backlog item 'Pre-existing.'; test/eval-reviewer.sh baseline bd62e10 FAIL vs new 3/3 PASS (twice)
T1 coord 2131ce0 owner: re-review rule moved under FINDINGS, PRIOR sentence split; P6 eval regex -> Backlog
COORD review fail f0cb14b sdd-reviewer-lite: R1 R2 fixed; new 2 should wording: lite exception base vs PRE-EXISTING base, step 7 'branch base sha' term
T1 coord 35fc4ce owner: 2 wording fixes applied, no further review (owner judges AC10 at gate); check lite 0 FAIL, selftest ok, AC1-5 ok
SEAT owner pass 35fc4ce AC10
CONVERGE 706ec4a 10/10 VERIFIED (AC8 from ledger, AC10 owner pass)
USAGE end 40
PR #3 opened, merge held until lite 0.1.6 directory review
PAUSED at step 8 merge gate, next: when lite 0.1.6 review result is in, bump both editions to 0.1.7 (build-lite + check lite), push, pr-checks-wait, pr-merge.sh 3 <head sha>, then retro
RESUME retro; owner merged PR #3 at 2e93d3b before the lite review result
MERGED 20b39ba PR #4 bumps both editions to 0.1.7, tag v0.1.7, release published

## Retro (2026-11-11)

- **Numbers:** tasks=2 fix_rounds=0 coord=7 fix_waves=1 blocked=0 seats pass/fail=0/2 reruns=1 owner=1 panel(must/should/nit)=[correctness 0/2/3; design skipped; correctness(re-run) 0/1/1] triage=[fixed=5 dismissed=0 backlog=0] 5h=16→40 (24pt)
- **Repeated:** coord reviews looped. sdd-reviewer-lite failed 3 coord reviews in a row on AC10 wording, each raising new shoulds, until the owner ended it at the gate. The lite-edition retro also had coord fixes past the cap. Structure (owner yes): SKILL.md caps coord reviews at 2 rounds per boundary, then the owner decides.
- **Wasted:** the AC8 eval took 3 fixture/parser tries. This is the first eval, so it goes to the Backlog, not a rule (owner).
- **Escape:** PR #3 merged with plugin-lite content changed and the version still 0.1.6. PR #4 bumped it by hand. Next plan T1: `test/check.sh` fails when agents/, skills/ or plugin-lite/ changed since the last `v*` tag but plugin.json still has that tag's version.
- **Next:** that T1, the gh 2.4.0 `cancel` fix from the lite-edition retro, then resubmit `lean-sdd-lite` 0.1.7 to the directory if the owner wants.
