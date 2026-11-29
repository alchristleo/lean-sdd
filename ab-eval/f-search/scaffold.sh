#!/usr/bin/env bash
# Copies the ab-eval fixture into the empty eval cwd, commits it on main, and records the cwd in the run index.
set -euo pipefail
: "${AB_ROOT:?AB_ROOT must be the repo root (export it in the run command)}"
[ -z "$(ls -A)" ] || { echo "run in an empty dir" >&2; exit 1; }
cp -R "$AB_ROOT/ab-eval/fixture/." .
git init -q -b main
git config user.email e@e; git config user.name e
git add -A; git commit -q -m "feat: stockroom fixture"
index="${AB_INDEX:-$HOME/ab-runs/index.tsv}"
mkdir -p "$(dirname "$index")"
printf 'f-search\t%s\t%s\n' "$PWD" "$(date +%s)" >> "$index"
