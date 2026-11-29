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
- D2 Which `check.sh` subcommands run in CI: pending: T1. Shapes: (a) install the `claude` CLI from npm, pinned to an exact version, and run every subcommand; (b) run only those that pass on `ubuntu-latest` without a Claude login, and list each excluded subcommand with its reason in the workflow file and in this spec. T1 runs each subcommand on a clean runner-like setup (empty `HOME`, no Claude login) and records pass/fail. `claude plugin validate` needs no login (pre-mortem, 2026-11-29); `check.sh install` (`claude plugin install --marketplace`) is unverified. If (a), pin the npm package to an exact version and name the Node version.
- D3 Eval location: `evals/` at the repo root, the full plugin's root (the `claude plugin eval` default). Never inside `plugin-lite/`, whose folder is the only one the directory scan reads. `evals/results/` is gitignored.
- D4 Eval fixture setup: pending: T1. Shapes: (a) a per-case `scaffold_script` that builds the git fixture (run with `--scaffold`); (b) committed fixture files that the prompt tells the agent to copy. T1 checks which the case format supports and which gives a fixture with a real base commit, as `eval-reviewer.sh` builds.
- D5 Graders: pending: T1. Shapes: (a) a deterministic grader that applies the same rules as today's bash judges (`judge`, `judge_comments`); (b) an LLM grader (haiku) whose criteria restate those rules exactly. Graders in this format are `graders/*.md`, so (a) may not exist: T1 is an explicit go/no-go on a deterministic grader. If it's no-go, D5 is (b), and its criteria get a selftest on captured real outputs from the old script (Backlog lesson, 2026-11-11).
- D5b Agent under test: pending: T1. Shapes: (a) the case dispatches `lean-sdd:sdd-reviewer` and T1 proves with a canary case that the plugin agent resolves inside the eval child; (b) the case prompt carries the agent text, as `eval-reviewer.sh` does today. (b) makes AC5's 'same inputs' exact.
- D6 Eval command, documented in the README and in `evals/README.md`: `claude plugin eval . --no-publish --ablation none --trust-plugin --scaffold --runs 3 --threshold 1.0` plus whatever T1 shows is needed (e.g. `--allow-tools`). `--ablation none` avoids the default no-plugin arm: it doubles the cost, and a `lean-sdd:` agent can't resolve there. The pass rule stays 3/3 per case, as in `eval-reviewer.sh`. `--no-publish` is required: the default publishes the HTML report to claude.ai.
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
| AC4 | `evals/` holds exactly the 3 cases. On the branch's agent text each case scores 1.0 (3/3 runs). | the D6 command, exit 0 (9 Sonnet runs, `--ablation none`) |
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
