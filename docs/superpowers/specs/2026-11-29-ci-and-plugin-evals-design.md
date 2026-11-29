# CI checks and plugin evals — design

Date: 2026-11-29. Branch: `ci-evals`. Base: `main` (v0.1.11).

## Goal

1. Every PR and every push to `main` runs the repo's deterministic checks (`test/check.sh`) on GitHub Actions, so a missed version bump or a broken lite edition fails before merge.
2. The reviewer behavior evals move from the hand-written `test/eval-reviewer.sh` to the standard `claude plugin eval` suite under `evals/`, run locally by the maintainer.

## Non-goals

- Evals in CI (owner, 2026-11-29: local only; no secrets, no per-push cost).
- Evals for the lite edition. Its agents are generated from the full ones by `build-lite.py`, and `check.sh lite` pins that diff.
- New eval cases (the REVIEW.md case stays in the Backlog) and stubbed-gh tests (Backlog).
- CI matrix, caching, publishing eval reports.
- Any change under `plugin-lite/` or to plugin manifests. AC7 enforces this; it also means nothing in `plugin-lite/` can mention `evals/` or `.github/`.
- actionlint or a YAML parser. `check.sh ci` is a text lint (grep/awk). Known blind spots: a `uses:` inside a comment, and `${{ inputs.* }}` in `run:` (no `workflow_dispatch` exists, so no inputs).
- Tag-triggered runs. `gh`-based checks in CI: `pr-checks-wait.sh` (AC2) runs only locally.

## Decisions

- D1 Workflow: one file `.github/workflows/check.yml`, triggers `pull_request` and `push` to `main`. Never `pull_request_target`. `permissions: contents: read`. No `secrets.*`. Third-party actions pinned to a full 40-hex commit sha. `actions/checkout` with `fetch-depth: 0` (tags included, since `check.sh version` runs `git describe --tags`) and `persist-credentials: false`. Job `timeout-minutes: 10`. On `pull_request`, `version` runs on GitHub's merge commit, which is what would land. That is the intended semantics: a missing bump is caught against the latest tag on main. A first-time fork contributor's run waits for maintainer approval (a GitHub default; it is kept).
- D2 Which `check.sh` subcommands run in CI: (b), decided by T1 measurement 2026-11-29. Run with `HOME` set to an empty temp dir, `PATH` kept (`HOME=$(mktemp -d) test/check.sh <sub>`): `guard`, `export`, `readme`, `hero`, `compare`, `install`, `fieldnotes`, `lite`, `version`, `version-selftest` all exit 0 (no failures, so nothing is excluded for a failing reason). Needs: `lite` needs python3 and the `claude` CLI (`claude plugin validate`, lines 256 and 262 of `test/check.sh`; claude 2.1.332 here, node v20.19.5); `version` and `version-selftest` need git with tags (`fetch-depth: 0`); `install` only greps README and `test/install-smoke.sh` as text, so it needs no CLI or network; the rest need python3 and bash only. Open point for T2: the CI runner has no `claude` CLI unless it installs one, and this T1 run had the CLI on `PATH`. Without the CLI, `lite` fails (T1 review: `HOME=$(mktemp -d) PATH=<claude removed> test/check.sh lite` → rc 1); the other nine pass. So `lite` uses (a): CI installs the CLI from npm at an exact version. If T2 can't make that work with no login, it excludes `lite` with that reason.
- D3 Eval location: `evals/` at the repo root, the full plugin's root (the `claude plugin eval` default). Never inside `plugin-lite/`, whose folder is the only one the directory scan reads. `evals/results/` is gitignored.
- D4 Eval fixture setup: (a), chosen from T1 probes (invocations unrecorded; see below). A `case.yaml` with `schema_version: "1.1"` and `context.scaffold_script: scaffold.sh` (run with `--scaffold`) (T1 probe invocations were not logged. The brief prescribed `claude plugin eval <scratch plugin copy> --runs 1 --ablation none --no-publish --trust-plugin --scaffold --max-cost-usd 3`, but the result files record neither cost nor tool flags, and case `mdreg` shows 3 runs per case. Recorded artifacts: `aggregate-result.json` per run dir under the session scratchpad `t1/plugin/evals/results/`, uncommitted. Case `scaf` score 1, run 2026-11-29T12-20-30Z. T3's committed cases will re-prove D4, D5 and D5b under AC4 with the D6 command (pending T3)) ran a script that did `git init` plus two commits in the temp cwd (`/tmp/claude-eval-*/home/cwd`), and the agent's `git log --oneline` showed both (regex grader `count:2` passed). Open blocker for any case that needs Bash (the reviewer cases run `node --test`): on this machine a Bash grant is refused. Diagnosis (T1 runs 7–9; invocations and env not recorded, observed errors are in those runs' `report.html`): (i) observed error "the Docker (~/.docker, DOCKER_CONFIG) credential store on this machine holds a symbolic link inside" (`$HOME/.docker/contexts` is a symlink to /mnt/c/…); run 8 with `DOCKER_CONFIG=<scratch dir>` gave the same error (per the T1 implementer's hand-back in this session, not stored in the repo; the env is unrecorded); a run with `HOME` set to an empty dir (plus `CLAUDE_CONFIG_DIR=/home/leo/.claude` to keep the login) passes that check (per the same report; unverified until T3's AC4 run). (ii) The shell sandbox then fails: "bubblewrap (bwrap) not installed, socat not installed". Owner action: run `sudo apt install bubblewrap socat` on this machine (needs sudo, so T1 did not run it). If the next run then reports an AppArmor user-namespace refusal, the error text names `sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0`. Then run evals as `HOME=<empty dir> CLAUDE_CONFIG_DIR=$HOME/.claude claude plugin eval ...`. Evals are not part of CI (Non-goals).
- D5 Graders: (a), go (T1 probe, invocation unrecorded; artifact as in D4; re-proven by T3 AC4, pending). T1 ran a `type: regex` grader (`target: last_message`, `flags: m`, `match: "count:2"`) in `case.yaml` (case `scaf`, score 1, run 12-20-30Z; also as `graders/rx.md` front matter, case `mdreg`, score 1, run 12-20-43Z): it passed on real agent output, no LLM grader needed. Other deterministic types seen: `tool_used` (with `tool`, `input_match`).
- D5b Agent under test: (a), proved by T1. A case with `allowed_tools: [Agent]` told the agent to dispatch `subagent_type lean-sdd:sdd-reviewer`: the `tool_used` grader (`tool: Agent`, `input_match: sdd-reviewer`) and a regex `PONG` grader both passed (case `disp`, score 1, run 12-20-36Z; invocation unrecorded, so whether `--allow-tools` was passed is not recorded; re-proven by T3 AC4, pending). `claude plugin eval --help`: `--allow-tools` is the "Operator grant for gated tools (Bash, Write, Edit, WebFetch, mcp__*)", so Agent needs no grant. A reviewer that runs `node --test` additionally needs Bash, which hits the D4 blocker.
- D6 Eval command, documented in the README and in `evals/README.md`: `claude plugin eval . --no-publish --ablation none --trust-plugin --scaffold --allow-tools Bash --runs 3 --threshold 1.0` (Bash is for the reviewer's `node --test`). Never swap `HOME`: the eval sandbox derives its read-deny roots (`~/.ssh`, `~/.aws`, `~/.config/gh`, `~/.docker`, …) from the home dir, so an empty `HOME` unshields the real credentials (panel security, 2026-11-29). Where the CLI refuses Bash because `~/.docker` holds symlinks (WSL with Docker Desktop integration, which needs them), run the evals as a separate Linux user with a clean home (owner, 2026-11-29: `lean-eval`). That user: (i) works from its own `git clone` in its home at the SHA under test (the owner's home is mode 750; never chmod or ACL it); (ii) has its own `claude login`, never the owner's config dir or token; (iii) holds nothing else in its home (no `~/.ssh`, gh token or git credentials), is not in the `docker` group and has no sudo; (iv) runs `sudo -iu lean-eval -- bash -lc 'cd ~/lean-sdd && claude plugin eval . …'` (a login shell, so `HOME` and `PATH` are its own). Prerequisite check: `bwrap --version`, `socat -V`, `sudo -iu lean-eval -- bwrap --ro-bind / / true`. Non-goals: automating these sudo steps, and Docker for `lean-eval`. Sandbox prerequisites on Linux/WSL: `bubblewrap` and `socat`. `--ablation none` avoids the default no-plugin arm: it doubles the cost, and a `lean-sdd:` agent can't resolve there. The pass rule stays 3/3 per case, as in `eval-reviewer.sh`. `--no-publish` is required: the default publishes the HTML report to claude.ai.
- D7 Migration: run old and new on the same agent text and diff the per-case PASS/FAIL. Then delete `test/eval-reviewer.sh` and its README mentions in the same task.
- D8 No version bump: `check.sh version` counts only agents, skills, hooks, scripts and plugin-lite. `evals/`, `.github/`, `test/` and docs are outside that list.

## Design

```
.github/workflows/check.yml   # D1, D2: checkout (fetch-depth 0) → [setup claude CLI] → test/check.sh <each subcommand>
test/check.sh ci              # new subcommand: static lint of check.yml (AC1)
evals/<case>/                 # pre-existing, comments, comments-outside: prompt.md (+ case.yaml / scaffold) + graders/
evals/README.md               # how to run, cost note, --no-publish
.gitignore                    # + evals/results/
test/eval-reviewer.sh         # deleted after AC5
```

Each eval case reproduces the old case: the same fixture files, the same task brief, the same reviewer agent (`lean-sdd:sdd-reviewer`, Sonnet), and a grader with the same PASS rule.

## Acceptance criteria

| # | Criterion | Check |
|---|---|---|
| AC1 | `check.yml` has triggers `pull_request` and `push: branches: [main]` only, `permissions: contents: read` at the top level, no `pull_request_target`, no `secrets.`, no `${{ github.event.` inside a `run:` line, every `uses:` pinned to a 40-hex sha, and checkout with `fetch-depth: 0`. | `test/check.sh ci` |
| AC2 | The CI job passes on the milestone PR's head. | `scripts/pr-checks-wait.sh <pr>` exit 0 |
| AC3 | Every `check.sh` subcommand (from its usage line) is either run in `check.yml` or listed there as excluded with a one-line reason. `version-selftest` and `ci` are included. | `test/check.sh ci` |
| AC4 | `evals/` holds exactly the 3 cases. On the branch's agent text each case scores 1.0 (3/3 runs). | the D6 command, exit 0 (9 Sonnet runs, `--ablation none`). Recorded at eafc7ec with the earlier HOME-swap variant: 9/9 (ledger). Graders changed after that run are re-graded offline: the reviewer replies captured in that run become committed `evals/selftest.sh` samples (checked for home paths and tokens before commit), and each must keep its recorded verdict. A fresh run as `lean-eval` is `check: owner at gate`, and before a release it is required if `agents/` or `evals/` changed after the last real run |
| AC5 | Old vs new on the same inputs: the per-case verdict of `test/eval-reviewer.sh` and of the new suite match on HEAD's `agents/sdd-reviewer.md` (all PASS), and on the pre-existing case at baseline `bd62e10` (both FAIL). Allowlist of intended differences: none if D5 is (a). If D5 is (b), the per-case verdict is the majority of 3 runs, for both old and new. | commands recorded in the plan's T3; results logged in the ledger |
| AC6 | `test/eval-reviewer.sh` is deleted. `git grep -n eval-reviewer -- . ':!skills/lean-sdd/CHANGELOG.md' ':!docs/superpowers/'` prints nothing. | that command, empty output |
| AC7 | Directory compliance: no file under `plugin-lite/` changes, the lite edition still validates for the directory, and the lite build still matches. | `git diff --name-only main...HEAD -- plugin-lite/` empty; `claude plugin validate --profile directory plugin-lite` passes; `test/check.sh lite` ok |
| AC8 | The full plugin still validates with `evals/` at its root. | `claude plugin validate .` passes |
| AC9 | `evals/results/` is gitignored, and every documented eval command includes `--no-publish`. | `git check-ignore -q evals/results/x`; `grep -rn "plugin eval" README.md evals/README.md \| grep -v -- --no-publish` empty |
| AC7b | Install copies stay clean: `evals/results/` is never committed, so a GitHub-sourced install has no eval output. | `git ls-files evals/results` empty |
| AC10 | No version bump needed (D8). | `test/check.sh version` ok |
| AC11 | No exploitable path in the workflow (script injection, token scope, fork PRs) or in the eval scaffolds (writes outside their temp dir, network). | check: seat security |

Base run (main f1b9983, 2026-11-29): AC1/AC3 exit 2 (usage: the `ci` subcommand is new, added by T2); AC6 lists only `test/eval-reviewer.sh` itself; AC9 rc 1; AC7, AC8, AC10 pass.

## Security notes

- Fork PRs run `check.sh` with a read-only token and no secrets. The scripts run untrusted PR code, which `contents: read` and `pull_request` (not `_target`) make safe.
- Pinned action shas prevent tag-move supply-chain swaps. A pinned `claude` CLI version (if D2a) keeps CI from changing under us.
- Eval scaffolds run bash as the maintainer (`--scaffold`). They write only inside the case's temp dir and need no network.
- The plugin directory scan reads only `plugin-lite/` (probe, 2026-11-07). Nothing in this milestone touches it (AC7).
