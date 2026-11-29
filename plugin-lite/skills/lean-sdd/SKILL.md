---
name: lean-sdd
description: Use when starting, resuming or continuing any multi-step build (new project, feature, milestone, "continue next milestone", "resume X").
---

# Lean SDD

Needs Claude Code. If the Agent tool or the `lean-sdd-lite:` agents are missing (claude.ai chat
loads plugin skills without agents or hooks), don't run this flow: say lean-sdd needs Claude
Code, then help without it.

Replaces superpowers brainstorming, writing-plans and subagent-driven-development
(steps 1–6 below cover them; don't invoke them). Still used: TDD (inside the
implementer agents), systematic-debugging (bugs) and
finishing-a-development-branch (step 8). Where they conflict, this skill wins.

```
T triage → 0 setup → 1 scope gate → (2a exec room, owner asks) → 2 one question round → 3 spec [GATE: user approves]
→ 4 plan (interfaces + tests) → 5 build (parallel where independent)
→ 6 per-task review (cheap lenses) → 7 milestone panel (correctness/design/security/cdo)
→ 8 spec converge + docs → [GATE: user approves merge] → 9 retro
```

Two fixed gates: spec approval and merge. Each needs an explicit yes; answering
option questions is not approval (the merge exception is in step 8). Between gates,
decide what evidence settles and state it. Ask (batched, recommended option first)
on any ambiguity or judgment call that evidence can't settle, at any step.
Always ask, never decide alone: dismissing a review finding, skipping or folding a
review step, going past a cap (fix rounds, fix waves), starting a task before its
dependency is done, and user-facing wording or commitments. "I'll do X unless you
object" is not asking.

## T. Size triage (first)

- **Small** (1–3 files, < ~150 lines, no new trust boundary, e.g. "complete one existing file",
  practice exercises, a bug fix): skip this skill. Do the work directly with the
  the project's coding rules + TDD/verification. No spec, no plan, no subagents.
- **Large** (everything else: a feature, a milestone, any trust boundary): full flow. A
  one-feature build gets a short spec (≤ 1 page); the step-7 conditional seats scale the panel.
Say the size you picked in one line. Trust boundary or size unclear → Large.

## 0. Setup (once per repo / branch)

- Trailers, only if the user asked for them in this session or in the project's CLAUDE.md. Then tell every subagent to end its commit message with the trailer lines from the system attribution reminder. Otherwise add none.
- Usage: read the 5h and 7d percentages the status line shows. Pause threshold 95%
  unless the user says otherwise. If the user sends a pause message, follow the Pause / resume section.
  Budget mode (usage ≥ 85%): drop `panel-design`, keep `panel-cdo` only if an AC rests on it,
  never escalate `panel-correctness` to Opus, and say so.

## 1. Scope gate (before questions)

Write 6 lines max, in chat:
- **Smallest useful version:** what a new user needs, nothing more.
- **Cut:** features/knobs/config dropped, and why.
- **Deferred:** good ideas parked → plan doc's Backlog section, not the spec.
- **Reuse/delete:** existing code to reuse or remove instead of adding.
- **Trust boundary?** yes/no (auth, tokens, crypto, signing, provisioning, payments, PII,
  admin surfaces, untrusted input parsing, CI workflows, release and install scripts, git hooks, agent hooks or permissions, approval policies
  such as `.claude/approvals.yml` or `.claude/classifiers/`). Yes → security seat in step 7.
- **Audience-facing?** yes/no (docs, onboarding, README, site/landing, pricing,
  positioning) + the target reader. Yes → `panel-cdo` in step 7.

## 2a. Exec room (only when the owner asks for it)

Dispatch `lean-sdd-lite:exec-seat` ×3 in ONE message (CEO, CPO, CMO), each with: the question, the
target reader, source files, and its paper path `docs/superpowers/exec-room/<date>/r1-<seat>.md`.
Round 2 (`r2-*`, each reads the others) only if the papers conflict on something the spec needs.
Then you act as CTO: drop what can't be delivered, run the step-1 Cut over the rest
(extras → Backlog). Surviving choices become the options in step 2's questions. The
papers never decide; the owner does. Commit them with the spec.

## 2. One question round

Research first (docs, code). Classify each open fork:
- **Observable fact** (behavior, timing, load, output, which design handles a workload):
  don't ask, don't settle it by argument. Add a prototype/measurement task that settles
  it as the first plan task, and mark the dependent decision `pending: T1`.
  Its brief logs one ledger line per probe as it runs: `PROBE T1 <exact command> -> <result>`.
- **Technical call the code or docs settle:** decide, state it in Decisions.
- **Product, taste, or ambiguous intent:** ask.

One-way-door choices (data shape, wire format, public interface, algorithm): name ≥2
shapes in Decisions. If a fact decides between them, it's the first case.
Then ask ALL questions in one AskUserQuestion call (max 4), recommended option first.

## 3. Spec

`docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md` with: Goal, Non-goals (from scope
gate), Decisions, Design, **numbered Acceptance criteria** (each falsifiable: condition,
metric, threshold, plus the command that checks it, e.g. "10k rows export < 2 s:
`<your test command>`"; step 8 checks them). A criterion no command can check
(claims audit, visual taste) names its checker instead: `check: seat <name>` or
`check: owner at gate`. Security notes (if trust boundary). Self-review once: run each AC's Check command once on
the base (red is fine; a usage error or missing file is not: fix the command). Then one **pre-mortem**:
`lean-sdd-lite:panel-correctness` (default model) on the spec file only, brief "which edge,
release or semantics questions will the milestone panel raise about this design? Name each external API or third-party
behavior the design assumes and check it against its docs. max 8 lines".
Each answer becomes a Decision, a Non-goal or a question at the gate. Then **GATE: user approves**.

## 4. Plan: interfaces and tests, not code

`docs/superpowers/plans/YYYY-MM-DD-<milestone>.md`. Per task:
files, public interfaces/signatures, acceptance tests (name + what each asserts),
constraints, **agent** (`sdd-implementer-lite` | `sdd-implementer`; role names, dispatched as `lean-sdd-lite:<name>`), **depends-on**.
- No full implementation code; snippets ≤ 15 lines only for tricky contracts.
- When tasks share a contract (outputs, API, file format), the consumer's test fixtures use the producer's real-shaped values, not simplified fakes.
- A removal or rename task's acceptance test is a repo-wide grep (every dir: web, assets, examples, dotfiles) with an explicit allowlist.
- A migration or rewrite task's acceptance test runs the old and new paths on the same inputs and diffs
  the outputs, with an allowlist of intended differences (one reason each). The task ends only after it
  deletes the old path (the grep above), not in a later cleanup task.
- A change to existing code with weak or no test coverage depends on a separate characterization task
  first. That task pins the current behavior (ugly parts too) in tests, in its own dispatch, and its
  ledger line is `done` before the change task starts.
- Tiering: lite = docs, config, boilerplate, mechanical; implementer = logic, stores,
  handlers, integration, e2e. Tasks that run network or infra tooling (a download,
  install or network step) are never lite. Use `model: "opus"` override only for genuinely hard
  algorithmic/concurrency tasks, and say why.
- Order: settling prototypes/measurements and baseline capture first (riskiest unknown
  first), then scaffold, then features. Tasks that don't depend on the pending decision
  (e.g. middleware against an interface fake) join the settling task's parallel group.
- Mark tasks with no shared files and no depends-on as one **parallel group**.
- An e2e that proves a workflow sizes its fixture so the workflow takes its full path, and asserts
  the workflow's own artifacts (ledger, metrics), not only the final output.
- A milestone that changes runtime behavior (app, service, CLI) names one **smoke command** that
  boots the real thing and drives one main flow end to end (the repo's `.claude/skills/verify/SKILL.md` or a script;
  none yet → the scaffold task adds that verify skill, which reports the steps it ran and what it saw before any success). It binds a free port, so parallel worktrees don't collide.
  Every brief for a task that changes runtime behavior carries it.
- Acceptance tests for a round-trip (encode/decode, parse/print), an invariant or an idempotent
  operation are property tests (the repo's library, else fast-check, Hypothesis or proptest) with a
  pinned seed, plus one literal-value example (a symmetric encode/decode bug passes a round-trip).
  Adding a library is out of scope → list the hand-picked edge inputs instead.
- Add a **Backlog** section (deferred items from step 1 and later reviews).
- Then build immediately.

## 5. Build

- Dispatch with the plugin-qualified name: `subagent_type: "lean-sdd-lite:sdd-implementer"` / `"lean-sdd-lite:sdd-implementer-lite"`
  (the bare name errors "not found"; use `lean-sdd-lite:<agent>` for every dispatch below).
  The agents carry the coding rules, the 3-attempt stuck rule and a 10-line report format,
  so the brief is just: task text from the plan + base sha + spec path.
- Parallel group → dispatch in one message, each with `isolation: "worktree"`; merge back
  in plan order, run the full suite after the merge.
- Ledger stays (pause/resume), one line per event. Append each line with the Edit tool at the end of the last `## Ledger` section of the plan doc.
  Lite does not check the format, so use only these (the first word is the line type):
  - `T<n>[a-z] done <sha> <agent> <note>` (task done; the re-review that passes is `done`)
  - `T<n>[a-z] fix <sha> <reviewer> fix-needed <note>` (one fix round = one reviewer fix-needed verdict on a task)
  - `T<n>[a-z] coord <sha> <note>` (coordinator fix, 10 lines or fewer)
  - `T<n>[a-z] blocked <sha> <agent> <note>`
  - `T<n>[a-z] review <approve|fail> <sha> <agent> <note>`
  - `SEAT <seat> <pass|fail> <sha> AC<n> [note]` (one line per AC a seat rules on)
  - `SEAT owner pass <sha> AC<n>` (owner yes on a `check: owner` AC)
  - `PANEL <seat> <sha> must=<n> should=<n> nit=<n>` (a later PANEL of the same seat = re-run)
  - `PANEL <seat> skipped <reason>`
  - `TRIAGE fixed=<n> dismissed=<n> backlog=<n>` (after the panel round)
  - `FIX wave <sha> <agent> <note>`
  - `USAGE start|end <5h%>` (at start, pause, resume and merge)
  - `COORD`, `CONVERGE`, `DISMISSED`, `MERGE`, `MERGED`, `PAUSED`, `PLAN`, `PR` and `RESUME` lines, each followed by a note.

## 6. Per-task review

Build the review package with this command. Replace `<base>` with the task base sha and keep the rest as written.
It prints the package path (commits, diffstat, diff).

```bash
base=<base>
head=$(git rev-parse --short HEAD)
out=$(git rev-parse --path-format=absolute --git-common-dir)/review-pkg-$(git rev-parse --short "$base")-$head.md
{
  echo "# Review package: $base..HEAD"
  echo
  echo "## Commits"
  git log --format='- %h %s' "$base..HEAD"
  echo
  echo "## Diffstat"
  echo '```'
  git diff --stat "$base..HEAD" -- ':(top)' ':(top,exclude)docs/superpowers'
  echo '```'
  echo
  echo "## Diff"
  echo '```diff'
  git diff "$base..HEAD" -- ':(top)' ':(top,exclude)docs/superpowers'
  echo '```'
} > "$out"
echo "$out"
```

Dispatch `lean-sdd-lite:sdd-reviewer` (or `lean-sdd-lite:sdd-reviewer-lite` for lite tasks) with the
path + task brief.

**Re-review brief:** list the earlier findings, so the reviewer answers each one on a `PRIOR:` line.
Name the task base sha too, so the reviewer can tell original-task lines from untouched ones.
A `PRE-EXISTING` line goes to the plan's Backlog with no fix round. Per-task `PRE-EXISTING` items are not counted in `TRIAGE`, which counts the panel round only.
A `CHECK:` line (a lint rule, type check or import ban that would stop a class of mistake) goes to a `Checks` list in the Backlog, with no fix round.

**Fix-round cap:** max 2 fix rounds per task. Re-reviews use `lean-sdd-lite:sdd-reviewer-lite` on the fix
diff only. Still failing after 2 → mark `blocked` in the ledger, move on to independent
tasks, report at milestone end.

**Mid-build spec change:** a fix that changes a spec Decision gets a `lean-sdd-lite:panel-correctness` pre-mortem
on the spec diff before dispatch. Briefs for later reviews cite `git show <branch>:<spec>`, not a worktree copy.

## 7. Milestone panel

After all tasks, build one package for the whole branch, then dispatch in ONE message:
- `lean-sdd-lite:panel-correctness` (Sonnet, medium); trust boundary → dispatch with `model: "opus"`
- `lean-sdd-lite:panel-design` (Sonnet) only if the branch adds ≥ ~300 lines of new non-test code (not docs,
  renames or tests); otherwise skip it and log `PANEL design skipped <reason>`.
- `lean-sdd-lite:panel-security` (Opus) only if the scope gate said trust boundary. It is the only
  security pass; don't also run `/security-review`.
- `lean-sdd-lite:panel-cdo` if the scope gate said audience-facing or the milestone has UI. It does the
  browser QA (main flows, screenshots) with a browser automation tool if installed, otherwise it says QA was partial. Brief: target reader, plus any skills or
  reference bar to judge against.
Each seat's brief lists the `check: seat <name>` ACs it owns; the seat answers them on its `ACS:` line.
`PRE-EXISTING` lines from seats go to the Backlog, not the fix wave. Count them in `TRIAGE fixed=<n> dismissed=<n> backlog=<n>`. `CHECK:` lines go to the Backlog's `Checks` list, uncounted.

Filter first. Propose dismissals, each with a one-line reason: a hypothetical input no
caller can produce (trace the call site), a preference with no concrete failure ("I'd use
an interface"), a nit inflated to must/should. Ask the owner about all of them in one
AskUserQuestion before the fix wave; accepted ones are listed again at the merge gate.
Then triage: findings raised by 2+ seats are **must-fix**. Surviving single-seat `must` is a fix. `should`
gets fixed if cheap, otherwise goes to the Backlog. One fix wave (`lean-sdd-lite:sdd-implementer`), then one
`lean-sdd-lite:sdd-reviewer-lite` re-review. Log each `ACS:` answer as a `SEAT` line; an owner's yes on a
`check: owner` AC is `SEAT owner pass <sha> AC<n>` (spec-converge reads only that form).
**Seat re-run** (the one rule): a `check: seat` AC whose files changed after its `SEAT` line (fix
wave or coord fixes) gets that seat re-run on the fix diff only (the step 6 command with `<base>` set to the pre-fix sha),
never the whole branch. All re-runs finish before spec-converge, so converge runs once. The brief
lists the owned ACs, every dismissed finding with its one-line reason (not re-raised), and the
branch base sha (the whole task's change, the base of the milestone branch), so the seat can tell original-task lines from untouched ones. The seat
rules pass/fail on those ACs plus regressions the fix caused; new nits go to the Backlog, unfixed.
Max one re-run per seat per milestone; a second fail → ask the owner.

## 8. Converge and docs

- `lean-sdd-lite:spec-converge` agent with the spec path, base ref and plan path (for `SEAT` ledger lines).
  It writes the status table into the spec,
  one verdict per criterion: VERIFIED | NOT VERIFIED | INCONCLUSIVE.
  Any verdict other than VERIFIED: fix it, or ask the user to accept it as a deliberate cut.
- Update the README/usage docs for user-visible changes, and add a CHANGELOG entry if the repo has one.
- superpowers:finishing-a-development-branch, then **GATE: user approves merge**. The
  finishing menu counts as the gate only if the non-VERIFIED criteria and the dismissed
  findings are listed right above it; picking merge or PR is then the explicit yes.
- After the PR opens, and again after every push to the PR branch, wait for the checks:
  Run this block in one Bash call. Replace `<pr>` first. It does the whole wait, so do not run `sleep` as a separate call.
   ```bash
   pr=<pr>
   deadline=$(( $(date +%s) + 1200 ))
   sleep 15
   while :; do
     before=$(gh pr view "$pr" --json commits -q '.commits[-1].oid' 2>/dev/null)
     out=$(gh pr checks "$pr" 2>&1)
     sha=$(gh pr view "$pr" --json commits -q '.commits[-1].oid' 2>/dev/null)
     if [ "$before" != "$sha" ]; then
       echo "head moved (${before:-unknown} -> ${sha:-unknown}): run the wait again"; exit 1
     fi
     status=$(printf '%s\n' "$out" | awk -F'\t' 'NF >= 2 { print $2 }')
     if ! printf '%s\n' "$status" | grep -qxE 'pass|fail|pending|queued|in_progress|skipping|cancelled|cancel|timed_out|action_required'; then
       echo "$out"; echo "gh error or no checks listed: stop and report"; exit 3
     fi
     if ! printf '%s\n' "$status" | grep -qxE 'pending|queued|in_progress'; then
       echo "$out"; echo "head $sha"
       printf '%s\n' "$status" | grep -qxE 'fail|cancelled|cancel|timed_out|action_required' && { echo "CI is red"; exit 1; }
       exit 0
     fi
     [ "$(date +%s)" -ge "$deadline" ] && { echo "$out"; echo "timeout after 20 minutes"; exit 2; }
     sleep 20
   done
   ```
  The block reads the status column, which is the second tab-separated field. It does not match words anywhere else in the line. Act on the result:
  1. Exit 0: nothing is pending and nothing failed. The last line is `head <sha>`. Record that sha as the head sha. It must be the full 40 hex characters.
  2. Exit 1 with "head moved": a push landed during the wait. Run the block again.
  3. Exit 1 with "CI is red": a check failed, was cancelled, timed out or needs action. Fix it before the merge.
  4. Exit 2: the checks did not finish in 20 minutes. Stop and report the timeout.
  5. Exit 3: gh printed an error or listed no checks. Stop and report. Do not loop.
  The merge gate quotes the head sha. CI red → fix before merge. ACs checked on PR
  CI get their spec edit committed to the branch before the merge, never after.
- Merge in this order:
  0. Run `gh pr view <pr> --json headRefName,baseRefName` to read `<branch>` and `<base>`.
  1. Run `git ls-remote origin refs/heads/<branch>`. If the output is empty or the sha differs from the recorded head sha, the head moved. Stop and run the wait again.
  2. Run `git fetch origin`, then repeat step 1.
  3. Run `gh pr merge <pr> --merge`. If it fails, stop and report. Do not run step 4.
  4. Run `git fetch origin`, then `git log --oneline origin/<base>..origin/<branch>`. A non-empty list is lost work: land it on main.

## 9. Retro (after merge, ≤ 6 lines, appended to the plan doc)

- **Numbers:** count the plan's ledger lines by type and write one line (tasks done, fix rounds,
  coord fixes, blocked, findings per seat, triage, 5h usage).
- **What repeated or wasted effort?** Turn each item into **structure**: a script, hook,
  test, agent rule or CLAUDE.md line. Mechanical lessons get a check, not prose. Keep a lesson
  only if it is high-signal, high-frequency or high-impact. A Backlog `Checks` class seen 2+ times
  becomes a task in the next plan.
- **Workflow lessons** (this skill and the plugin's `agents/`): propose the edit
  with its evidence, apply on the user's yes in your clone of the lean-sdd repo, then append
  `YYYY-MM-DD <file>: <change> (evidence)` to `skills/lean-sdd/CHANGELOG.md` there. A marketplace
  install has no clone, and the plugin cache is overwritten on update: record the lesson in the
  project's `CLAUDE.md` or open an issue or PR against lean-sdd instead.
  Baseline = the real-session failure the edit targets, cited in the CHANGELOG line (plan or
  ledger ref). A rule with no real failure behind it runs a superpowers:writing-skills eval
  (baseline first) before it ships. Other lessons: Backlog, except a CI or post-merge escape:
  its check becomes T1 of the next plan.
- Update project memory: the next milestone and anything to start from.

## Context discipline (coordinator)

- Never read full diffs or whole files yourself during build/review. Agents read the
  package path. You read their 10–15-line reports.
- Exception: a fix of ≤ 10 lines you may make yourself, logged as
  `T<n> coord <sha> <note>`. Batch them: one `lean-sdd-lite:sdd-reviewer-lite` checks all coord fixes of a
  task (or of the panel round) at the boundary, before a dependent task starts. A coord fix
  under a `check: seat` AC follows the step-7 seat re-run rule instead.
  Max 2 coord-review rounds per boundary. A third fail goes to the owner, as with the fix-round cap.
- Chat between gates: only questions, blockers, gate summaries and one line when the build or
  panel phase finishes. Agent reports go to the ledger, not to chat. Answer status questions when asked.
- The plan doc and the ledger are the source of truth. After a `/compact` or on resume, re-read the
  ledger tail and the current task. Don't re-read the whole plan.
- Suggest `/compact` at milestone boundaries (after the retro), not mid-task.

## Pause / resume

When usage reaches the pause threshold or the user asks:
1. Let in-flight agents finish and commit.
2. Append `PAUSED at <step/task>, next: <action>` to the ledger, the plan doc and project memory.
3. Stop any containers you started, then report.

Resume: read the ledger tail, verify the tree is clean and on the right branch, then continue at `next`.
