# Reviewer evals

These cases test the `sdd-reviewer` agent text with the Claude Code eval runner.
Each case builds a small git repo and dispatches `lean-sdd:sdd-reviewer` on it.

| Case | The reviewer must |
|---|---|
| `pre-existing` | Put an old bug outside the task under PRE-EXISTING, not under FINDINGS. |
| `comments` | Raise a `must` or `should` finding at `open.js` for a comment that justifies a workaround. |
| `comments-outside` | Do the same when the root cause is in `panel.js`, which the task may not touch. |

## Run

```bash
CLAUDE_CONFIG_DIR="$HOME/.claude" HOME=$(mktemp -d) claude plugin eval . --no-publish --ablation none --trust-plugin --scaffold --allow-tools Bash --runs 3 --threshold 1.0
```

Run it from the repository root. The command exits 0 when every case passes 3 of 3 runs.
Add `--case <name>` to run one case.

- You must pass `--no-publish`. Without it, the HTML report goes to claude.ai.
- `--ablation none` skips the no-plugin arm. That arm doubles the cost, and `lean-sdd:sdd-reviewer` does not resolve there.
- `--scaffold` runs each `scaffold.sh` as you. The scaffolds only create files in the temporary working directory.
- `--allow-tools Bash` lets the reviewer run `node --test`.
- `CLAUDE_CONFIG_DIR` comes first so it keeps your login. Then `HOME` points at an empty directory. Without that, the Bash grant fails on this check: "the Docker (~/.docker, DOCKER_CONFIG) credential store on this machine holds a symbolic link inside".
- Add `--max-cost-usd <usd>` as a safety cap.

## Prerequisites

- A logged-in `claude` CLI.
- `node`, for the reviewer's `node --test`.
- On Linux and WSL, install `bubblewrap` and `socat` (`sudo apt install bubblewrap socat`). The Bash sandbox needs both.

## Cost

One run of the suite is 9 Sonnet runs. It cost about 1.3 USD on 2026-11-29. Results go to `evals/results/`, which git ignores.

## Check the graders without a model

```bash
evals/selftest.sh
```

This feeds sample reviewer outputs through the regex graders and checks the expected pass or fail.
