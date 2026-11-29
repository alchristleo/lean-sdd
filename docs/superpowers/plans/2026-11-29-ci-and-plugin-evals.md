# Plan: CI checks and plugin evals

Spec: `docs/superpowers/specs/2026-11-29-ci-and-plugin-evals-design.md` (approved by owner 2026-11-29).
Branch: `ci-evals`. Smoke command: none. This milestone changes repo tooling, not a runtime app; CI itself is proved by AC2.

## T1 — settle D2, D4, D5, D5b (prototype + measurement)

- agent: `sdd-implementer` (runs installs and eval runs; never lite). depends-on: none.
- Files: spec Decisions only (resolve each `pending: T1` to one shape, with evidence). Probe files live in a scratch dir, never committed.
- Measure:
  1. D2: run every `test/check.sh` subcommand (from its usage line) with `HOME` set to an empty temp dir and no Claude login. Record exit code and, for each failure, its first error line. Note which ones need the `claude` CLI, network or `node`.
  2. D4/D5/D5b: author one canary case with `claude plugin eval init --bare` in a scratch plugin copy. Find out, by running it (`--runs 1 --ablation none --no-publish --trust-plugin`):
     - Does the case format have a scaffold (`scaffold_script` in `case.yaml` or front matter), and does it get a temp dir where `git init` plus commits work?
     - Is there a deterministic grader type (anything other than `type: llm`, e.g. a regex, contains or script grader)? Go/no-go.
     - Does `lean-sdd:sdd-reviewer` resolve via the Agent tool inside the eval child? Which `--allow-tools` does it need?
- Acceptance: the spec diff turns each pending into one chosen shape with a one-line evidence note (command + observed output). Ledger line lists usage spent. At most 6 eval runs.

## Parallel group A (after T1)

### T2 — CI workflow + `check.sh ci`

- agent: `sdd-implementer`. depends-on: T1.
- Files: `.github/workflows/check.yml`, `test/check.sh` (new `ci` subcommand + usage line).
- Interface: `test/check.sh ci` prints `ok`/`FAIL` lines in the existing `verdict` style and exits non-zero on any FAIL. It lints `.github/workflows/check.yml` as text for AC1 and AC3.
- Acceptance tests:
  - `test/check.sh ci` ok on the real file.
  - The ci lint's own selftest (a `ci-selftest` subcommand, mirroring `version-selftest`, included in CI) feeds bad workflow variants and expects FAIL for each: `pull_request_target`; a missing `permissions`; `permissions: write-all`; a `secrets.` reference; a tag-pinned `uses: actions/checkout@v4`; `${{ github.event.pull_request.title }}` in a `run:` line; a missing `fetch-depth: 0`; a missing `persist-credentials: false`; a subcommand that is neither run nor excluded.
  - Every other subcommand still ok locally.
- Constraints: D1 exactly; D2 per T1. Actions pinned by 40-hex sha with a `# vX.Y.Z` comment. No README change (T3 owns README).

### T3 — port evals, compare, delete old

- agent: `sdd-implementer`. depends-on: T1.
- Files: `evals/{pre-existing,comments,comments-outside}/…`, `evals/README.md`, `.gitignore`, `README.md` (Testing note with the D6 command), delete `test/eval-reviewer.sh`.
- Acceptance tests:
  - AC4: the D6 command exits 0 on HEAD (9 runs).
  - AC5: per case, the old script on HEAD's `agents/sdd-reviewer.md` and the new case give the same verdict (all PASS). The pre-existing case on baseline `bd62e10` FAILs in both (old: `--base bd62e10`; new: target a `git worktree` at `bd62e10`, or that sha's agent text, per D5b). Log each result as a ledger line.
  - If D5 is LLM: grader selftest on the captured old-script outputs, which the old `--selftest` samples already provide.
  - AC6 grep empty (after the delete); AC9 checks; `claude plugin validate .` passes.
- Constraints: D3, D6, D7. Fixture content byte-identical to `eval-reviewer.sh`'s. Never add `evals/` to `plugin-lite/`. Stop at 30 eval runs in total for this task and report.

## Backlog

- Stubbed-gh tests for `pr-checks-wait.sh` head-moved and `pr-merge.sh` re-read paths (owner, 2026-11-29: next).
- REVIEW.md eval case (must-not-lower guard), once a project adopts REVIEW.md.
- actionlint at a pinned sha, if the text lint misses something.
- ci lint: bracket form `github['head_ref']` is not caught (T2 re-review nit).
- check.sh version: a downgrade or any different version string passes; compare with sort -V (panel correctness PRE-EXISTING, check.sh:176).
- ci lint edge forms (fix-wave re-review): bare `${{ github }}`, `format('{0}', github)`, quoted `"uses":` key. Long-term: actionlint or zizmor at a pinned sha.
- Eval grader edge forms (fix-wave re-review): finding at old.py/open.js written with a bold path, a backticked tag or a `###` heading.

### Checks

- test/check.sh: fail when `git grep eval-reviewer` with the AC6 pathspec is non-empty (T3 review CHECK; a one-off removal grep, so only worth it if removals recur).
- review-pkg.sh leaves out docs/superpowers, so a spec-only task gets an empty package (T1 review). Option: a flag that includes it.

## Ledger
USAGE start 12
PLAN fd7a81e plan written, spec approved by owner 2026-11-29
COORD T1 stopped by owner before report, no commit. Probe results (scratch t1, 6 eval runs): case.yaml schema 1.1 scaffold_script works (git init+2 commits, cwd /tmp/claude-eval-*/home/cwd) -> D4a; regex grader (target last_message, match count:N) passes -> D5a go; Agent dispatch of lean-sdd:sdd-reviewer + tool_used grader passes -> D5b(a) possible. Later combined runs failed: Docker credential-store symlink error; Bash grant refused: machine cannot confine shell (no sandbox). D2 not measured.
COORD T1 eval runs 9 total (6 interrupted + 3) vs cap 6; overrun reported to owner
COORD T1 blocker: Bash evals need bubblewrap+socat (owner sudo); HOME=<empty> CLAUDE_CONFIG_DIR=~/.claude avoids Docker symlink check
T1 fix bde33c6 sdd-reviewer-lite fix-needed 3 must: D4/D5/D5b evidence lacks commands, D5b allow-tools claim unsourced, Docker diagnosis unsourced; should: decide lite
T1 coord eadc8a5 spec evidence: commands, run ids, help quote; lite -> npm CLI; D6 one command
COORD T2 started before T1 review done (dispatch slip); T2 reported b0bb296, pins checked via gh api
COORD review fail eadc8a5 sdd-reviewer-lite: D5/D5b invocations unrecorded, probe command overclaimed
T1 coord 3174202 probe invocations marked unrecorded; T3 AC4 re-proves D4/D5/D5b
COORD review fail 3174202 sdd-reviewer-lite round 2 (cap): D5/D5b lines not relabeled, tense 'prove' vs pending T3, D4 header; owner decides
T1 coord 2235d0b wording fix, owner: no 3rd review (cap)
T1 done 2235d0b sdd-implementer D2b(lite npm CLI) D4a D5a D5b-a; Bash evals need owner bwrap+socat
T2 fix b0bb296 sdd-reviewer fix-needed 3 should: empty usage parse passes, job-level permissions bypass, secrets[...] bypass; nit head_ref/continue-on-error
T2 done 0754753 sdd-reviewer-lite approve, 18 ci-selftest cases
MERGE 47896ac T2 merged into ci-evals; 12/12 check.sh subcommands ok
COORD owner installed bubblewrap 0.6.1 + socat; canary scaf with --allow-tools Bash, CLAUDE_CONFIG_DIR+empty HOME: score 1.00, $0.14
PR 15 draft opened, CI wait running
COORD AC2 PR 15 CI check pass 14s at 96bc28e
COORD AC5 HEAD old/new: pre-existing 3/3 PASS both; comments 3/3 PASS both; comments-outside 3/3 PASS both
COORD AC5 baseline bd62e10 pre-existing: old 0/3, new 0/3 (dispatch ok, regex fail); verdicts match
COORD AC4 D6 command rc 0, 9/9 score 1.0, $1.33; T3 runs 25/30, eval cost ~$2.0
T3 fix 6f7e975 sdd-reviewer fix-needed must: AC6 grep 4 hits in evals comments
T3 coord 26656af reword 4 comments; AC6 empty; comments-nit mutation caught by selftest
T3 done d734ca6 sdd-reviewer-lite approve (coord 26656af ok; nit wording applied)
PANEL design skipped <300 lines non-test code (workflow + docs; check.sh/evals are tests)
PANEL security a4d1975 must=0 should=1 nit=1
SEAT security pass a4d1975 AC11 workflow+scaffolds ok; exception: eval HOME swap drops sandbox home deny roots (should)
COORD DIRECTORY pass: plugin-lite untouched, validate --profile directory ok, lite md/json/png only
PANEL correctness a4d1975 must=0 should=6 nit=1
SEAT correctness pass a4d1975 AC1 literal rules hold; lint blind spots (triggers, if/shell, flow uses, github[ ) as shoulds
SEAT correctness pass a4d1975 AC3
SEAT correctness pass a4d1975 AC5
SEAT correctness pass a4d1975 AC6
TRIAGE fixed=9 dismissed=0 backlog=1
COORD spec D6/AC4 change eb0b1f6+e006cf5 (no HOME swap, lean-eval user), pre-mortem folded
FIX wave 88e5329 sdd-implementer 11/11 fixed; selftest 37 ok; ci-selftest +9; AC4 samples are old-script replies (new-run outputs not kept)
PANEL security 2a5e45f must=0 should=1 nit=2
SEAT security fail 2a5e45f AC11 lean-eval isolation claim false on WSL: /mnt/c drvfs 777 + WSLInterop; scaffold runs unsandboxed
COORD DIRECTORY pass (re-run): plugin-lite untouched, directory validate ok
COORD review fail 2a5e45f sdd-reviewer-lite fix-wave re-review: 3 lint/grader edge forms open (bare github, quoted uses, bold/backtick/heading finding forms) + spec D4 still has HOME swap
PAUSED at step 7 (fix-wave re-review fail + security re-run fail, both at cap), next: owner decides WSL /mnt/c handling, edge forms fix vs backlog, security re-run past cap
RESUME owner: generic eval docs, D4 fix, edge forms to Backlog, one more security re-run past cap
T3 coord 22e066b evals/README generic (trusted commits, Docker-symlink refusal, no lean-eval walkthrough); spec D4/D6
PANEL security 7319e01 must=0 should=0 nit=1
SEAT security pass 7319e01 AC11 docs generic, no isolation claim; workflow + scaffolds unchanged
COORD DIRECTORY pass (final re-run)
COORD the T1 blocker line's HOME=<empty> CLAUDE_CONFIG_DIR route is superseded by D6 (never swap HOME for evals)
COORD review fail 7319e01 sdd-reviewer-lite: README claims lack commit-body source; D2 HOME form unmarked
COORD review fail 0390868 sdd-reviewer-lite round 2 (cap): commit body cites 2 sources inaccurately (canary ledger line lacks error text; f30b2d0 not in ledger); quote cut unmarked; owner decides
COORD d24f2f1 empty commit corrects 0390868 citations; owner: no 3rd review (cap)
CONVERGE dc92d12 10 VERIFIED; AC4, AC5 INCONCLUSIVE pending owner eval run as lean-eval
COORD owner AC4 run 1 at 6c5e5b4 as lean-eval: comments/comments-outside scaffold exit 127 (no node for lean-eval), pre-existing 'Not logged in'; $0; env setup, not code
SEAT owner pass 6c5e5b4 AC4
COORD owner AC4 run 2 at 6c5e5b4 as lean-eval: all cases 1.00, exit 0; AC5 new side covered
MERGED 277119c PR 15 at d53cfb4
USAGE end 90


## Retro (2026-11-29)

- Numbers: tasks=3 fix_rounds=3 coord=5 fix_waves=1 blocked=0 seats pass/fail=6/1 reruns=2 owner=1 triage=[fixed=9 dismissed=0 backlog=1]; 5h usage 12→90%.
- Waste 1: three review caps hit on evidence wording (T1 spec notes, commit-body citations) because probe commands were never logged when run. Structure: measurement briefs require one ledger line per probe with the exact command and its result line (proposed edit to SKILL.md step 4, pending owner yes).
- Waste 2: eval environment gaps surfaced one per owner round trip (bwrap/socat, Docker symlinks, node and login for the eval user). Structure: Backlog task `evals/preflight.sh` that checks bwrap, socat, node >= 18, `claude` login and `~/.docker` links before any run.
- Waste 3: text-lint and regex edge forms kept appearing in every review round. Structure: Backlog actionlint/zizmor at a pinned sha instead of growing `check.sh ci`.
- Kept: real CI now guards every PR (version bump, lite policy, workflow lint); the HOME-swap credential leak was caught by the security seat before merge.
