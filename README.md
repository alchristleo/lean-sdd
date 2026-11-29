# lean-sdd

**Two gates. Evidence for everything else.**

MIT license · Claude Code plugin · uses superpowers for TDD and debugging

lean-sdd runs a multi-step build in Claude Code: spec, plan, parallel build, review panel, merge.
You approve the spec and the merge. Claude asks about the rest in one batched round.

- Small tasks skip it: 1 to 3 files, no spec, no plan, no subagents.
- The plan lists interfaces and tests, not code.
- Tasks that change runtime behavior run the real app, not only unit tests.
- Each rule cites the failure behind it, or says it has none.
- Replaces superpowers brainstorming, writing-plans and subagent-driven-development. It still
  uses TDD, systematic-debugging and finishing-a-development-branch.

```bash
claude plugin install --marketplace alchristleo/lean-sdd lean-sdd
```

Inside a session, run `/plugin marketplace add alchristleo/lean-sdd`, then
`/plugin install lean-sdd@lean-sdd`. [Install superpowers first](#requirements).
Want no scripts or hooks? See [Editions](#editions).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/workflow-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/workflow-light.svg">
  <img src="assets/workflow-light.svg" width="100%"
       alt="The workflow runs from triage to retro with only two human gates, spec and merge.">
</picture>

## Requirements

Use it in Claude Code. claude.ai chat does not load plugin agents, and lean-sdd needs them.

Install superpowers first. lean-sdd does not pull it in.

| You need | When | How |
|---|---|---|
| superpowers | Always. TDD, debugging, finishing. | `claude plugin install superpowers@claude-plugins-official` |
| `gh` | Only at merge. | `gh auth login` |
| Status line | Only for the usage guard. | See [Usage guard](#usage-guard). |
| A browser tool | Only for `panel-cdo`. | Without one, the seat says QA was partial. |

Agents run as `lean-sdd:<name>`, for example `lean-sdd:sdd-implementer`.

## Editions

lean-sdd ships in two editions. Install one, not both. Both ship skills named `lean-sdd` and
`asd-ste100`.

- **Full.** The default. It adds the review-package, PR-checks and merge scripts, the
  `asd-ste100` linter, the ledger format lint and the metrics line. You can also opt in to the
  usage guard and status line (a `settings.json` snippet you add) and to commit trailers (a git
  hook installed on request). Choose full if you want the scripts, or want to opt in to the guard
  or trailers.
- **Lite.** Markdown only: 2 skills and 10 agents, with no hooks and no scripts. It is the edition
  for the plugin directory. Choose lite if you want only skills and agents, with no shell scripts
  or hooks.

Install lite with this command:

```bash
claude plugin install --marketplace alchristleo/lean-sdd lean-sdd-lite
```

Lite drops these parts of full (the first two are opt-in in full):

- The commit-trailer hook. Subagent commits get no trailer.
- The usage guard and the status line. Nothing pauses the build before you hit the 5-hour or 7-day limit.
- The `asd-ste100` linter. Nothing checks wording by script.
- The ledger format lint. Nothing checks ledger lines by script.
- The metrics line. Claude counts the ledger lines instead.
- The review-package, PR-checks and merge scripts. The skill holds the same commands as text.

Install the full `lean-sdd` plugin to get these back.

## What happens to one task

Claude states the size first. Small means 1 to 3 files, under about 150 lines and no new
trust boundary. For a small task nothing happens, by design: it does the work directly.

Anything larger gets the full flow. Each task is built, reviewed and fixed at most twice. A task
that still fails is marked blocked, and the build moves on.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/lifecycle-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/lifecycle-light.svg">
  <img src="assets/lifecycle-light.svg" width="100%"
       alt="One task moves from planned to building to review, with two fix rounds before blocked.">
</picture>

<details>
<summary>The coordinator reads short reports and never full diffs</summary>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/sequence-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/sequence-light.svg">
  <img src="assets/sequence-light.svg" width="100%"
       alt="The coordinator dispatches agents and reads their short reports, never diffs.">
</picture>

</details>

<details>
<summary>The plugin ships two skills, ten agents and shell scripts</summary>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/architecture-light.svg">
  <img src="assets/architecture-light.svg" width="100%"
       alt="The skill calls agents and scripts while the status line feeds the usage guard hook.">
</picture>

</details>

> [!IMPORTANT]
> Each gate needs an explicit yes. Answering an option question is not approval.

| You approve | Claude decides | Claude asks you |
|---|---|---|
| The spec | The plan and task split | Dismissing a review finding |
| The merge | Which agent builds each task | Skipping or folding a review step |
| | Fixes for findings two seats raise | Going past a fix-round cap |
| | Merge order of parallel work | Starting a task before its dependency |
| | | User-facing wording |

Claude also asks when a step is ambiguous and evidence cannot settle it. Source:
[`SKILL.md`](skills/lean-sdd/SKILL.md), the paragraph under the workflow diagram.

<details>
<summary>Glossary: the short names you will see in chat, specs and plans</summary>

| Term | Meaning |
|---|---|
| Size triage | The first step. Small work skips the flow; everything else is Large. |
| Scope gate | Six lines before questions: smallest version, cuts, parked ideas, reuse, trust boundary, audience. |
| Spec | The design doc you approve at the first gate: goal, non-goals, decisions, ACs. |
| AC1, AC2, ... | Acceptance criteria in the spec. Each names the command or reviewer that checks it. |
| Plan | The task list: files, interfaces and tests per task. No full code. |
| T1, T2, ... | Tasks in the plan, in order. T1 often settles an open question with a prototype. |
| Gate | A stop where Claude waits for your explicit yes. There are two: spec and merge. |
| Implementer, reviewer | Subagents that build one task and check it. `-lite` ones use a cheaper model. |
| Smoke command | One command in the plan that starts the real app and runs one main flow. Implementers and reviewers run it. If none exists, the plan adds `.claude/skills/verify/SKILL.md`. |
| Fix round | One "fix needed" verdict from a reviewer. A task gets at most two. |
| Coord fix | A fix of 10 lines or fewer the main session makes itself, reviewed afterwards. |
| Trust boundary | Auth, tokens, crypto, payments, personal data, untrusted input, CI workflows, release and install scripts, git hooks, agent hooks or permissions, approval policies (`.claude/approvals.yml`). Adds a security seat. |
| Panel, seat | End-of-milestone review. Each seat is one lens: correctness, design, security, CDO (look). |
| Fix wave | One batch of fixes for the panel's findings. |
| Pre-existing | A problem on lines the task did not touch. It goes to the Backlog, not a fix round. |
| REVIEW.md | If your repo has one at the root, reviewers follow its severity bar and skip paths. It never lowers a `must`. |
| Check line | A reviewer's note that names a lint rule, type check or import ban your repo already uses and that would stop a class of mistake. It goes to the Backlog. A class seen twice becomes a task in the next plan. |
| Spec converge | The final check. Each AC gets VERIFIED, NOT VERIFIED or INCONCLUSIVE. |
| Ledger | One line per event at the end of the plan, used for pause, resume and metrics. |
| Backlog | Good ideas parked in the plan instead of built now. |
| Retro | A short review after merge. Lessons become checks or rule edits, not notes. |

</details>

## Optional

- **Exec room.** CEO, CPO and CMO position papers before the spec. It runs only when you ask.
- **Ledger.** One line per event in the plan file, written by `scripts/sdd-log.sh`. It lets a
  build pause and resume.
- **Metrics.** `scripts/sdd-metrics.sh <plan>` prints tasks, fix rounds, blocked tasks and
  findings per seat. The retro pastes that line.
- **Commit trailers.** The hook that adds a trailer to subagent commits is off by default. Ask
  for commit trailers in the session or in the project's `CLAUDE.md`, and step 0 installs it.
- **Usage guard.** An opt-in hook pauses the build at 95% usage and prints `USAGE GUARD`.

### Usage guard

> [!WARNING]
> The guard is off until you add both parts below. The plugin registers no hooks. The hook reads a
> cache that `scripts/statusline-cache.py` writes, so it needs the status line too.

Add this to `settings.json`. Each command finds the newest installed version by itself.

```json
{
  "statusLine": {
    "type": "command",
    "command": "sh -c 'd=$(ls -d \"${CLAUDE_CONFIG_DIR:-$HOME/.claude}\"/plugins/cache/lean-sdd/lean-sdd/*/ 2>/dev/null | sort -V | tail -1); [ -n \"$d\" ] || exit 0; exec python3 \"${d}scripts/statusline-cache.py\"'"
  },
  "hooks": {
    "UserPromptSubmit": [
      { "hooks": [{ "type": "command", "command": "sh -c 'd=$(ls -d \"${CLAUDE_CONFIG_DIR:-$HOME/.claude}\"/plugins/cache/lean-sdd/lean-sdd/*/ 2>/dev/null | sort -V | tail -1); [ -n \"$d\" ] || exit 0; exec python3 \"${d}hooks/usage-guard.py\"'" }] }
    ],
    "PostToolUse": [
      { "hooks": [{ "type": "command", "command": "sh -c 'd=$(ls -d \"${CLAUDE_CONFIG_DIR:-$HOME/.claude}\"/plugins/cache/lean-sdd/lean-sdd/*/ 2>/dev/null | sort -V | tail -1); [ -n \"$d\" ] || exit 0; exec python3 \"${d}hooks/usage-guard.py\"'" }] }
    ]
  }
}
```

## What it runs

Everything runs on your machine. lean-sdd sends no data anywhere.
Only `git` and `gh` use the network, and only when a step runs them.

| Part | Reads | Writes | Network |
|---|---|---|---|
| `hooks/usage-guard.py`, only if you add the hooks, on each prompt and tool call | `~/.claude/state/usage.json` | `~/.claude/state/usage-guard-<session>.json` | none |
| `scripts/statusline-cache.py`, only if you add the status line | status-line input from Claude Code | `~/.claude/state/usage.json` | none |
| `scripts/review-pkg.sh` | your git history | a review package in the repo's git dir | none |
| `scripts/install-git-hooks.sh`, only if you opt in to trailers | your git config | a `commit-msg` hook in the repo's git dir | none |
| `scripts/sdd-log.sh`, `scripts/sdd-metrics.sh` | the plan file | the plan file (log only) | none |
| `scripts/pr-checks-wait.sh`, `scripts/pr-merge.sh`, at merge | your PR | merges your PR | GitHub, via `gh` and `git fetch` |

`~/.claude` means `$CLAUDE_CONFIG_DIR` when you set it.

## Testing

`test/check.sh` runs the offline checks. The reviewer evals call a model and are not part of CI.
Run them from the repository root, and read `evals/README.md` first for the prerequisites and the cost:

```bash
CLAUDE_CONFIG_DIR="$HOME/.claude" HOME=$(mktemp -d) claude plugin eval . --no-publish --ablation none --trust-plugin --scaffold --allow-tools Bash --runs 3 --threshold 1.0
```

## Releasing

Maintainers: bump `version` in `.claude-plugin/plugin.json` on every user-visible change.
Before every version bump, run `python3 -I scripts/dev/build-lite.py`. Then run `test/check.sh lite`.
It also runs `test/check.sh version`, which fails when shipped files changed since the last `v*` tag
but `version` still matches that tag.
Setting `version` keeps installed users on that version until you change it
([plugin manifest reference](https://code.claude.com/docs/en/plugins-reference#version)),
and the status-line command picks the highest installed version.

## Removed

Cut or lowered after reviews of real runs:

- The Medium size tier. 0 of 6 plans used it.
- Opus escalation after fix rounds. Two failed rounds now mean blocked.
- Opus by default for `panel-correctness`. It now runs on Sonnet unless a trust boundary exists.
- A 258-line `GUIDE.md`. This README replaces it.

## Proof

Four lines from [`CHANGELOG.md`](skills/lean-sdd/CHANGELOG.md). Each line names the failure that
caused the edit.

| Line | Edit | Failure behind it |
|---|---|---|
| [L27](skills/lean-sdd/CHANGELOG.md?plain=1#L27) | `panel-correctness` moved to Sonnet | It used 19% of 24h usage at Opus |
| [L35](skills/lean-sdd/CHANGELOG.md?plain=1#L35) | Docs claims cite a source | 8 fix rounds by the retro's count, 14+9 unsupported claims |
| [L73](skills/lean-sdd/CHANGELOG.md?plain=1#L73) | Medium tier dropped | 0 of 6 plans used it |
| [L85](skills/lean-sdd/CHANGELOG.md?plain=1#L85) | `sdd-log.sh` refuses newlines | A multi-line note forged a ledger line |

<details>
<summary>Nine milestones in two repos, from 2 to 9 tasks each, none blocked</summary>

| Milestone | Tasks | Fix rounds | Blocked | Panel findings → triage |
|---|---|---|---|---|
| [hosted-cells](https://github.com/alchristleo/agentic-warden/blob/main/docs/superpowers/plans/2026-10-23-hosted-cells.md) | 6 | 2 | 0 | not logged |
| [platform-refresh](https://github.com/alchristleo/agentic-warden/blob/main/docs/superpowers/plans/2026-10-23-platform-refresh.md) | 5 | 2 | 0 | not logged |
| [docs-onboarding](https://github.com/alchristleo/agentic-warden/blob/main/docs/superpowers/plans/2026-10-24-docs-onboarding.md) | 9 | 6 | 0 | not logged |
| [readme-appeal](https://github.com/alchristleo/agentic-warden/blob/main/docs/superpowers/plans/2026-10-25-readme-appeal.md) | 6 | 3 | 0 | not logged |
| [releases](https://github.com/alchristleo/agentic-warden/blob/main/docs/superpowers/plans/2026-10-25-releases.md) | 8 | 6 | 0 | 13 fixed, 1 dismissed, 1 backlog |
| [security-hardening](https://github.com/alchristleo/agentic-warden/blob/main/docs/superpowers/plans/2026-10-25-security-hardening.md) | 8 | 1 | 0 | 4 fixed, 0 dismissed, 1 backlog |
| [oss-release](https://github.com/alchristleo/lean-sdd/blob/main/docs/superpowers/plans/2026-10-26-oss-release.md) | 6 | 5 | 0 | 19 fixed, 4 dismissed, 1 backlog |
| [lite-edition](https://github.com/alchristleo/lean-sdd/blob/main/docs/superpowers/plans/2026-11-07-lite-edition.md) | 3 | 1 | 0 | 17 fixed, 0 dismissed, 0 backlog |
| [reviewer-convergence](https://github.com/alchristleo/lean-sdd/blob/main/docs/superpowers/plans/2026-11-10-reviewer-convergence.md) | 2 | 0 | 0 | 5 fixed, 0 dismissed, 0 backlog |

9 milestones, one maintainer, two repos (agentic-warden, then lean-sdd itself), Oct to Nov 2026. Descriptive, not a benchmark.

The script counts ledger `fix` lines only, so some plan retros report more. The docs-onboarding
retro says 8. The releases row sums both of its ledger phases.

"Not logged": these ledgers predate the strict ledger format (`sdd-log.sh`), so panel triage was
not recorded in a countable form. Source: [`docs/field-notes.md`](docs/field-notes.md).

</details>

## How it compares

Yes, no or partial, read from each project's docs on 2026-10-26.

| Feature | lean-sdd | superpowers | spec-kit | Plain Claude Code |
|---|---|---|---|---|
| Size triage that skips small tasks | yes | partial: a small change still gets a design doc | no: no scaling to task size documented | partial: guidance only, "skip the plan" for a one-line diff |
| Fixed approval gates | yes | partial: design and plan approval, merge is a menu choice | partial: a workflow `gate` step, no formal gates named | partial: plan mode approval only |
| Acceptance criteria with a check command | yes | partial: plan steps give a command, no acceptance-criteria term | partial: names criteria, no command per criterion | partial: advice to give verification criteria, no spec format |
| Parallel build in isolated worktrees | yes | partial: implementation subagents run serially | partial: `[P]` task groups, no worktrees documented | yes |
| Per-task review | yes | yes | no: converge checks the whole feature, not each task | partial: `/code-review` is not tied to plan tasks |
| Multi-seat milestone panel | yes | no: one reviewer subagent | no: one `code-review` skill | partial: you define reviewer subagents yourself |
| Spec converge, verdict per criterion | yes | no: no converge step | partial: reports gaps only, no verdict per criterion | no: no spec-check command documented |
| Usage guard | yes | no: not documented | no: not documented | partial: the status line shows rate limits, no built-in pause |
| Retro that edits the workflow | yes | no: `writing-skills` makes new skills, no retro | no: not documented | partial: auto memory does not edit skills |
| Agents and editors | Claude Code | 16 entries | 43 entries | its own surfaces |
| Install | plugin command | plugin command | `uv tool install` | install script |
| Dependencies | superpowers, `gh` | not documented | Python 3.11+, uv | an account |

The per-cell quotes are in [`docs/comparison-research.md`](docs/comparison-research.md).
Sources, read 2026-10-26:
[superpowers](https://github.com/obra/superpowers),
[spec-kit](https://github.com/github/spec-kit),
[spec-kit docs](https://github.github.io/spec-kit/),
[Claude Code docs](https://code.claude.com/docs/en/best-practices).

### Trade-offs

1. It needs superpowers for TDD, debugging and finishing a branch.
2. It runs on Claude Code only. The other two list 16 and 43 agent entries.
3. The merge scripts need GitHub. They call `gh pr view` and `gh pr merge`.
4. One maintainer, since 2026-10-23. It is young.
5. Large work has two fixed human gates. Plain Claude Code has no fixed gate.

## Where this came from

The rules come from real sessions in one public project,
[agentic-warden](https://github.com/alchristleo/agentic-warden), and later from building lean-sdd
itself. Milestone names in the changelog refer to one of those two repos. The specs, plans and
exec-room papers for lean-sdd's own milestones are in [`docs/superpowers/`](docs/superpowers/), as
a worked example of the workflow on itself.

## Built on

- [superpowers](https://github.com/obra/superpowers) by obra: TDD, systematic debugging and the
  finishing step.
- [archify](https://github.com/tt-a1i/archify) by tt-a1i: the diagrams.
- [asd-ste100](https://github.com/danyuchn/asd-ste100-skill) by Dustin Yuchen Teng: the bundled
  wording lint. See [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
- [poteto](https://github.com/poteto/noodle): the reflect and meditate skills behind the retro.
- [Matt Pocock](https://github.com/mattpocock/skills): the retro and diagnosing-bugs ideas.

MIT license. See [`LICENSE`](LICENSE).
