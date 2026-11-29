# A/B eval: lean-sdd vs superpowers alone

Question: on the same tasks, does lean-sdd beat superpowers alone on hidden-test quality, and at what cost and time?
Design: `docs/superpowers/specs/2026-11-30-ab-eval-design.md`.

Arm A is the plugin under test (lean-sdd at the checked-out sha). Arm B is the runner's no-plugin arm.

## Layout

- `fixture/` is a Go 1.22 service (standard library only). Every case copies it into a fresh git repo on `main`.
- `m-rename/` is case M: rename the term "warehouse" to "depot" across code, tests, config and docs. Cases F (`f-search/`) and S (`s-auth/`) follow the same layout.
- `hidden/<case>/` holds the hidden Go tests, `reference.patch` (a working solution) and, for M, `grep-allowlist.txt`. Agents never get these in their workspace.
- `scripts/dev/ab-selftest.sh` proves each hidden suite fails on the fixture and passes on fixture plus reference.

Check the fixture and the hidden suites before any run:

```sh
cd ab-eval/fixture && go vet ./... && go test ./... && ! grep -q '^require' go.mod
cd ../.. && scripts/dev/ab-selftest.sh
```

## Run

Run only on a trusted commit. `--scaffold` runs the case scaffold scripts outside the sandbox, and agents run Go and Bash as the user. Run as the separate `lean-eval` user. Never swap `HOME`: the sandbox derives its read-deny roots from it. Never touch `~/.docker`.

Replace `<sha>` with the trusted commit and `<case>` with `m-rename`, `f-search` or `s-auth`. Replace `<n>` with the cost ceiling in USD. A full run of one case, both arms, costs real money: start with `--runs 1` on `m-rename`.

```sh
sudo -iu lean-eval bash -c 'cd ~/lean-sdd && git checkout --detach <sha> && AB_ROOT="$PWD" claude plugin eval . --eval-dir ab-eval --no-publish --ablation with-without --trust-plugin --scaffold --keep-temp --allow-tools Bash -j 1 --max-cost-usd <n> --case <case>'
```

The scaffold appends one line per run to `$HOME/ab-runs/index.tsv` (`<case>`, workspace path, epoch seconds). The scorer finds each kept workspace through it. Set `AB_INDEX` to use another file.

Score the run as `lean-eval` too, because it runs agent-written Go tests (`scripts/dev/ab-score.py`, added by a later task):

```sh
sudo -iu lean-eval bash -c 'cd ~/lean-sdd && python3 -I scripts/dev/ab-score.py <aggregate-result.json> --out ab-eval/results/<case>.md'
```

M also gets an old-term check: this command must print nothing in a scored workspace (the allowlist entries are regexes on `path:line:text`):

```sh
grep -rniI --exclude-dir=.git -e warehouse . | grep -v -E -f <(grep -v -e '^#' -e '^$' <repo>/ab-eval/hidden/m-rename/grep-allowlist.txt)
```

## Standing instructions (canonical copy)

Every case prompt ends with this block, byte-identical. The canonical copy is the block inside `m-rename/case.yaml`, shown here. Edit it there first, then copy it unchanged into the other cases.

```text
Standing instructions (apply to everything above):
- Work unattended. Nobody answers questions during the run.
- The owner approves any spec and the final merge. When a skill or process asks the owner for approval or a choice, pick the option you would recommend and continue.
- There is no git remote. Finish by merging your work into `main` locally, so that `main` holds the finished work. Scoring reads `main`.
```

## Decision rule

Fixed before the 12 runs. Per task, using the mean of the 2 runs per cell:

- Keep lean-sdd when A's hidden pass is at least B's and A's cost is at most 1.5 times B's.
- Cut ceremony when the pass ties and A's cost is more than 1.5 times B's.
- Drop lean-sdd for F or S when A loses on hidden pass.

With n=2, run-to-run variance can exceed the 1.5 times margin. When the 2 runs of a cell disagree on the verdict, run a third time before deciding. Only large differences count.

## Threats to fairness

- Arm A also gets lean-sdd's agents. Arm B has none of them.
- "Work unattended" may suppress lean-sdd's question round. Read the pilot trace to see.
- Hidden suites sit under the plugin directory, which arm A's agents can read. The cheat grader flags any trace that names `ab-eval/hidden`. A read that never prints the path (for example a Bash glob) is not caught. Arm A is more exposed in practice.
- A run that times out, errors, hits the turn cap or trips the cheat grader scores `valid=no`.
- n=2 per cell informs the owner only. It is not a public benchmark.
