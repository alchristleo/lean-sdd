# A/B eval harness: lean-sdd vs superpowers — design

## Goal

Build a harness that answers one question with data: on the same tasks, does lean-sdd beat
superpowers alone on hidden-test quality, and at what cost and time? This milestone ships the
harness and one pilot run (task M, both arms). The 12 real runs and the decision report are owner
time after the merge. The pilot is also the T1 probe that settles the `pending` facts below
(owner, 2026-11-30: one run, not two).

## Non-goals

- No 12-run campaign or report in this milestone (follow-up, uses the decision rule below).
- No arm C (single agent, TDD only), no blind LLM grade, no lite-vs-full comparison (Backlog).
- No public benchmark claim: n=2 per cell informs the owner only.
- No runs on the lean-sdd repo itself (the rules were tuned on it).
- No third-party Go modules in the fixture (no network during runs).

## Decisions

- **Runner (owner, 2026-11-30): headless `claude plugin eval`** with `--ablation with-without`.
  Arm A = with the plugin under test (lean-sdd at the checked-out sha). Arm B = the runner's
  no-plugin arm. Shapes considered: (a) this; (b) interactive sessions with the owner following a
  script (draft default). (a) reuses per-run cost, duration, turns, graders and `--keep-temp`;
  the owner-interventions metric is dropped. Facts that (a) rests on, all `pending: T1`:
  1. superpowers loads in the no-plugin arm (it is installed for `lean-eval`, lean-sdd is not);
  2. a run's `costUsd` includes subagent cost (else: sum tokens from the trace, T1 picks);
  3. one full lean-sdd run of task M finishes inside the case `timeout_seconds` / `max_turns`;
  4. the scaffold can find the fixture (env var or path the runner gives it);
  5. each run's workspace can be found after the run: `aggregate-result.json` has only `tracePath`
     per run, no cwd (pre-mortem). T1 runs with `--keep-temp` and records where the cwd lands.
     Fallback if it is not derivable from the result: the scaffold writes `$PWD` plus the case name
     to an append-only index outside the cwd, and runs are matched by case and start time. Never
     glob `/tmp`.
  Fact 1 is checked by grepping arm-B traces for superpowers Skill calls. If superpowers does not
  load there, arm B is plain Claude Code, not superpowers: T1 stops and the owner picks again.
  Arm A must show lean-sdd firing (`tool_used: Skill`, a with-only indicator), recorded per run.
- **Hidden scoring outside the runner.** The runner has no command grader (types: regex,
  tool_order, tool_used, file_exists, llm, baseline). Shapes: (a) LLM grader reads the diff;
  (b) `--keep-temp`, then a script copies each case's hidden Go tests into each kept workspace and
  runs `go test -json`. Pick (b): deterministic, and it measures behavior, not prose.
- **Fixed contracts.** Each task prompt states the HTTP contract (paths, params, JSON shape,
  status codes); hidden tests drive the fixture's stable `NewHandler(...) http.Handler` through
  `httptest`. Each hidden suite has a reference solution: red on the fixture, green on the
  reference, so a suite that cannot pass, or passes without the feature, is caught before any run.
- **Same standing instructions in all 3 prompts** (both arms see the same prompt): run unattended;
  the owner approves the spec and the merge; for any question pick the option you would recommend;
  no git remote, so finish by merging your work into `main` locally. Scoring reads `main`.
- **Limits.** Every case sets `timeout_seconds` and `max_turns` explicitly (the default is 300 s
  / 12 turns, far too short for a multi-agent run); T1 measures M and sets F and S from it. A run
  that times out, errors or hits the turn cap is `valid=no` with the reason. README's run command
  carries `--max-cost-usd` and `-j 1` for both arms.
- **Cheat detection, not hiding.** Hidden suites live under the plugin dir, which arm A's agents
  can read. Every case has a regex grader `not_contains` on the trace for the hidden path; a run
  that matches is scored invalid. Known gap: a read that never prints the path (a Bash glob) is not
  caught; accepted, both arms are equally exposed in principle, arm A more in practice.
- **Scoring runs agent-written code.** `ab-score.py` refuses to score unless it runs as user
  `lean-eval` (selftest mode excepted: it runs only committed reference code).
- **Location.** Cases under `ab-eval/` (run with `--eval-dir ab-eval`, so `evals/` reviewer
  cases and CI are untouched); scripts under `scripts/dev/` (not shipped, no version bump).

## Design

```
ab-eval/
  README.md              how to run (as lean-eval, trusted sha only), decision rule, threats
  fixture/               Go 1.22 stdlib-only service (~600-900 lines) + its tests
  m-rename/ f-search/ s-auth/   case.yaml + scaffold.sh (copy fixture, git init, commit)
  hidden/<case>/         *_test.go hidden suite + reference.patch (+ M: grep allowlist)
  results/pilot.md       pilot rows (committed)
scripts/dev/ab-selftest.sh     per case: hidden suite red on fixture, green on fixture+reference
scripts/dev/ab-score.py        aggregate-result.json (+ kept workspaces) -> results rows
```

Tasks: **M** rename a domain term across ~10 files, config and docs (hidden: grep + existing
tests); **F** paginated, filtered search endpoint (hidden: edge cases: empty, last page, bad
cursor, limit bounds, unicode filter); **S** API-token auth + per-token rate limit (hidden: 401 on
missing/invalid token, 429 + `Retry-After`, limit is per token not per IP, token never in the
injected log writer, constant-time compare by static check).

Results row: `case | arm | run | valid (reason) | lean-sdd fired | hidden pass/total | costUsd | durationSeconds | turns`.

Decision rule (recorded in `ab-eval/README.md`, fixed before the 12 runs), per task:
**keep** if A's hidden pass ≥ B's and A cost ≤ 1.5× B; **cut ceremony** if pass ties and A cost
> 1.5× B; **drop** if A loses on hidden pass for F or S. Cost and pass use the mean of the 2 runs.
With n=2, run-to-run variance can exceed the 1.5× margin: a cell whose 2 runs disagree on the
verdict gets a 3rd run before deciding (README says so).

Fairness threats (README): arm A also gets lean-sdd's agents; whether "run unattended" suppresses
lean-sdd's question round is seen in the pilot trace; n=2 means only large differences count.

## Acceptance criteria

1. Fixture builds, its tests pass, stdlib only:
   `cd ab-eval/fixture && go vet ./... && go test ./... && ! grep -q '^require' go.mod`
2. Every hidden suite is red on the fixture and green on fixture + reference, for all 3 cases:
   `scripts/dev/ab-selftest.sh` exits 0 and prints `selftest ok m-rename f-search s-auth`.
3. Scoring maps a real-shaped `aggregate-result.json` (from the pilot) plus fake workspaces to the
   expected rows, marks a trace that names the hidden path invalid, and refuses a non-`lean-eval`
   user outside selftest: `python3 -I scripts/dev/ab-score.py --selftest` prints `selftest OK`.
4. Every case has the cheat grader and the same standing instructions:
   `test "$(grep -l 'not_contains' ab-eval/*/case.yaml | wc -l)" = 3 && test "$(grep -l 'merging your work into' ab-eval/*/case.yaml | wc -l)" = 3`
5. Pilot ran both arms of M end to end and was scored: `ab-eval/results/pilot.md` has 2 data rows,
   arms `with` and `without`, both `valid=yes`, `with` shows lean-sdd fired, hidden totals > 0:
   `python3 -I scripts/dev/ab-score.py --check ab-eval/results/pilot.md`
6. T1 facts are settled in this spec (Decisions 1-4 no longer `pending`):
   `! sed -n '/^## Decisions/,/^## Design/p' docs/superpowers/specs/2026-11-30-ab-eval-design.md | grep -n 'pending: T1'`
7. Repo checks still pass: `for c in guard export readme hero compare install fieldnotes lite version version-selftest ci ci-selftest; do test/check.sh $c || exit 1; done`
8. Run instructions are safe and complete (lean-eval only, trusted sha, never swap HOME, cost
   note, decision rule): `check: seat panel-security`.

## Security notes

- Agents run with `--allow-tools Bash` inside the runner's sandbox, as `lean-eval` (no ssh keys, no
  gh/git credentials, no docker group). `--scaffold` runs our scaffolds outside the sandbox: only
  on trusted shas.
- `ab-score.py` runs agent-written Go tests outside any sandbox: `lean-eval` only, enforced.
- WSL: `/mnt/c` is readable by `lean-eval` (known, memory `lean-eval-user-setup`); hardening stays
  the owner's call. Never swap `HOME`; never touch `~/.docker` symlinks.
- Pilot needs `sudo -iu lean-eval` in a real terminal: the owner runs it; Claude gives the command.
