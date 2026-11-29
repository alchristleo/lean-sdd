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
claude plugin eval . --no-publish --ablation none --trust-plugin --scaffold --allow-tools Bash --runs 3 --threshold 1.0
```

Run it from the repository root. The command exits 0 when every case passes 3 of 3 runs.
Add `--case <name>` to run one case.

- You must pass `--no-publish`. Without it, the HTML report goes to claude.ai.
- `--ablation none` skips the no-plugin arm. That arm doubles the cost, and `lean-sdd:sdd-reviewer` does not resolve there.
- `--scaffold` runs each `scaffold.sh` as you. The scaffolds only create files in the temporary working directory.
- `--allow-tools Bash` lets the reviewer run `node --test`.
- Never set `HOME` to another directory. The eval sandbox takes its read-deny roots (`~/.ssh`, `~/.aws`, `~/.config/gh`, `~/.docker`) from the home directory. An empty `HOME` leaves your real credentials unprotected.
- Add `--max-cost-usd <usd>` as a safety cap.

## Prerequisites

- A logged-in `claude` CLI.
- `node`, for the reviewer's `node --test`.
- On Linux and WSL, install `bubblewrap` and `socat` (`sudo apt install bubblewrap socat`). The Bash sandbox needs both.

## When the CLI refuses Bash because of Docker symlinks

On WSL with Docker Desktop integration, `~/.docker` holds symbolic links. The CLI then refuses the Bash grant with this error: "the Docker (~/.docker, DOCKER_CONFIG) credential store on this machine holds a symbolic link inside". Run the evals as a separate Linux user, `lean-eval`, with a clean home directory:

1. `lean-eval` works from its own `git clone` in its home directory, at the commit under test. Your home directory is mode 750. Never change its mode or add an ACL.
2. `lean-eval` runs its own `claude login`. Never use your config directory or your token.
3. `lean-eval` holds nothing else in its home directory: no `~/.ssh`, no gh token and no git credentials. It is not in the `docker` group and has no sudo.
4. Run the evals from a login shell, so that `HOME` and `PATH` are the ones of `lean-eval`:

```bash
sudo -iu lean-eval -- bash -lc 'cd ~/lean-sdd && claude plugin eval . --no-publish --ablation none --trust-plugin --scaffold --allow-tools Bash --runs 3 --threshold 1.0'
```

Check the prerequisites first:

```bash
bwrap --version
socat -V
sudo -iu lean-eval -- bwrap --ro-bind / / true
```

## Cost

One run of the suite is 9 Sonnet runs. It cost about 1.3 USD on 2026-11-29. Results go to `evals/results/`, which git ignores.

## Check the graders without a model

```bash
evals/selftest.sh
```

This feeds sample reviewer outputs through the regex graders and checks the expected pass or fail.
