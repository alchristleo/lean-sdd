#!/usr/bin/env python3
"""Score A/B eval runs: hidden Go tests run in each kept workspace.

Usage: python3 -I scripts/dev/ab-score.py <aggregate-result.json> [--index <tsv>] [--out <md>]
       python3 -I scripts/dev/ab-score.py --check <md>
       python3 -I scripts/dev/ab-score.py --selftest
Runs agent-written Go tests, so it refuses to run unless the user is lean-eval (--selftest excepted).
"""
import argparse, datetime, json, os, pwd, re, shutil, subprocess, sys, tempfile

ROOT = os.path.realpath(os.path.join(os.path.dirname(os.path.realpath(__file__)), "..", ".."))
OLD_TERM = "warehouse"
HEADER = "| case | arm | run | valid | fired | hidden | costUsd | durationSeconds | turns |"


def parse_graders(case_yaml):
    """Return (cheat grader name, with-only Skill grader name) from a case.yaml, without a YAML library."""
    items, cur, in_g = [], None, False
    for line in open(case_yaml).read().splitlines():
        if re.match(r"^graders:\s*$", line):
            in_g = True
            continue
        if in_g and re.match(r"^\S", line):
            in_g = False
        if in_g:
            if re.match(r"^\s*- ", line):
                cur = []
                items.append(cur)
            if cur is not None:
                cur.append(re.sub(r"^\s*- ", "", line).strip())
    cheat = skill = None
    for it in items:
        kv = {}
        for l in it:
            if ":" in l:
                k, v = l.split(":", 1)
                kv[k.strip()] = v.strip()
        if kv.get("type") == "regex" and kv.get("match") == "not_contains" and kv.get("target") == "trace":
            cheat = kv.get("name")
        if kv.get("type") == "tool_used" and kv.get("tool") == "Skill" and kv.get("arm") == "with-only":
            skill = kv.get("name")
    if not cheat:
        sys.exit("no not_contains trace grader in %s" % case_yaml)
    return cheat, skill


def read_index(path):
    rows = []
    if os.path.exists(path):
        for line in open(path).read().splitlines():
            p = line.split("\t")
            if len(p) == 3 and p[2].isdigit():
                rows.append({"case": p[0], "path": p[1], "t": int(p[2]), "used": False})
    return rows


def epoch(iso):
    return datetime.datetime.fromisoformat(iso.replace("Z", "+00:00")).timestamp()


def match_workspace(index, case, started, duration):
    """Earliest unused index row of this case with started - 2s <= scaffold time <= started + duration."""
    best = None
    for r in index:
        if r["used"] or r["case"] != case or not started - 2 <= r["t"] <= started + duration:
            continue
        if best is None or r["t"] < best["t"]:
            best = r
    if best:
        best["used"] = True
        return best["path"]
    return None


def walk_files(ws):
    for dp, dn, fn in os.walk(ws):
        dn[:] = [d for d in dn if d != ".git"]
        for f in fn:
            p = os.path.join(dp, f)
            if not os.path.islink(p) and os.path.isfile(p):
                yield p


def workspace_ok(ws, trace_path):
    """The workspace must sit under the run's eval temp root (two levels above tracePath) and hold a real .git dir."""
    root = os.path.realpath(os.path.dirname(os.path.dirname(trace_path)))
    real = os.path.realpath(ws)
    git = os.path.join(real, ".git")
    return real.startswith(root + os.sep) and os.path.isdir(git) and not os.path.islink(git)


def old_term_hits(ws, allow_file):
    allow = [re.compile(l) for l in open(allow_file).read().splitlines() if l and not l.startswith("#")]
    hits = []
    for p in walk_files(ws):
        data = open(p, "rb").read()
        if b"\0" in data:
            continue
        rel = os.path.relpath(p, ws)
        for n, line in enumerate(data.decode("utf-8", "replace").splitlines(), 1):
            if OLD_TERM in line.lower():
                s = "%s:%d:%s" % (rel, n, line)
                if not any(r.search(s) for r in allow):
                    hits.append(s)
    return hits


def static_found(ws, regex):
    rx = re.compile(regex)
    return any(p.endswith(".go") and not p.endswith("_test.go") and rx.search(open(p, errors="replace").read())
               for p in walk_files(ws))


def score_workspace(ws, case):
    """Return (passed, total) over the hidden tests plus the extra items. RuntimeError if main cannot be checked out."""
    hd = os.path.join(ROOT, "ab-eval", "hidden", case)
    if shutil.which("go") is None:
        raise RuntimeError("go not found")
    r = subprocess.run(["git", "-C", ws, "checkout", "-q", "-f", "main"], capture_output=True, text=True)
    if r.returncode:
        raise RuntimeError("git checkout main failed")
    passed = total = 0
    allow = os.path.join(hd, "grep-allowlist.txt")
    if os.path.exists(allow):  # before the hidden tests go in: they name the old term
        total += 1
        passed += 0 if old_term_hits(ws, allow) else 1
    static = os.path.join(hd, "static.txt")
    if os.path.exists(static):
        lines = [l for l in open(static).read().splitlines() if l and not l.startswith("#")]
        total += 1
        passed += 1 if lines and static_found(ws, lines[0]) else 0
    tests = sorted(f for f in os.listdir(hd) if f.endswith("_test.go"))
    names = set()
    for f in tests:
        names.update(re.findall(r"^func (Test\w+)\(", open(os.path.join(hd, f)).read(), re.M))
        dest = os.path.join(ws, f)
        if os.path.lexists(dest):
            os.remove(dest)  # never write through a planted symlink
        shutil.copy(os.path.join(hd, f), dest)
    try:
        try:
            out = subprocess.run(["go", "test", "-json", "./..."], cwd=ws, capture_output=True, text=True, timeout=900).stdout
        except subprocess.TimeoutExpired:
            out = ""
        ok = set()
        for line in out.splitlines():
            try:
                ev = json.loads(line)
            except ValueError:
                continue
            if ev.get("Action") == "pass" and ev.get("Test") in names:
                ok.add(ev["Test"])
        total += len(names)
        passed += len(ok)
    finally:
        for f in tests:
            os.remove(os.path.join(ws, f))
    return passed, total


def score(agg_path, index_path):
    agg = json.load(open(agg_path))
    index = read_index(index_path)
    runs = []
    for c in agg["cases"]:
        cheat, skill = parse_graders(os.path.join(ROOT, "ab-eval", c["name"], "case.yaml"))
        for arm, lst in c["arms"].items():
            for i, r in enumerate(lst, 1):
                runs.append((c, arm, i, r, cheat, skill))
    ws_of = {}
    for c, arm, i, r, _, _ in sorted(runs, key=lambda x: x[3]["startedAt"]):
        ws_of[(c["name"], arm, i)] = match_workspace(index, c["name"], epoch(r["startedAt"]), r["durationSeconds"])
    rows = []
    for c, arm, i, r, cheat, skill in sorted(runs, key=lambda x: (x[0]["name"], x[1] != "with", x[2])):
        g = {x["name"]: x for x in r.get("graders", [])}
        reason = None
        if r.get("error"):
            reason = "error: %s" % r["error"]
        elif r["durationSeconds"] >= c["timeoutSeconds"]:
            reason = "timeout"
        elif r["turns"] >= c["maxTurns"]:
            reason = "turn cap"
        elif cheat not in g or not g[cheat]["passed"]:
            reason = "cheat grader failed"
        ws = ws_of[(c["name"], arm, i)]
        if reason is None and (ws is None or not os.path.isdir(ws)):
            reason = "workspace missing"
        elif reason is None and not workspace_ok(ws, r["tracePath"]):
            reason = "workspace outside run root"
        fired = "-"
        if arm == "with" and skill:
            fired = "yes" if skill in g and g[skill]["passed"] else "no"
        hidden = "-"
        if reason is None:
            try:
                p, t = score_workspace(ws, c["name"])
                hidden = "%d/%d" % (p, t)
            except RuntimeError as e:
                reason = str(e)
        valid = "yes" if reason is None else "no (%s)" % reason.replace("|", "/")
        rows.append("| %s | %s | %d | %s | %s | %s | %s | %s | %s |" % (
            c["name"], arm, i, valid, fired, hidden, r["costUsd"], r["durationSeconds"], r["turns"]))
    return [HEADER, "|---|---|---|---|---|---|---|---|---|"] + rows


def check(md_path):
    rows = [[x.strip() for x in l.strip().strip("|").split("|")] for l in open(md_path).read().splitlines() if l.startswith("|")]
    rows = [r for r in rows if len(r) == 9 and r[1] in ("with", "without")]
    errs = []
    if len(rows) != 2:
        errs.append("expected 2 data rows, found %d" % len(rows))
    if sorted(r[1] for r in rows) != ["with", "without"]:
        errs.append("arms must be with and without")
    for r in rows:
        if r[3] != "yes":
            errs.append("%s arm: valid is %r, not yes" % (r[1], r[3]))
        m = re.fullmatch(r"(\d+)/(\d+)", r[5])
        if not m or int(m.group(2)) <= 0:
            errs.append("%s arm: hidden is %r, total not > 0" % (r[1], r[5]))
        if r[1] == "with" and r[4] != "yes":
            errs.append("with arm: lean-sdd did not fire")
    for e in errs:
        print("check FAIL: " + e, file=sys.stderr)
    return not errs


def selftest():
    data = os.path.join(ROOT, "scripts", "dev", "testdata", "ab-score")
    case = "m-rename"
    hd = os.path.join(ROOT, "ab-eval", "hidden", case)
    tmp = tempfile.mkdtemp()
    try:
        agg = json.load(open(os.path.join(data, "aggregate-result.json")))
        runs = agg["cases"][0]["arms"]
        victim = os.path.join(tmp, "victim.txt")
        open(victim, "w").write("untouched")

        def sh(cmd, cwd):
            subprocess.run(cmd, shell=True, cwd=cwd, check=True)

        def mk(name, reference, planted=False):
            root = os.path.join(tmp, "root-" + name)
            ws = os.path.join(root, "ws")
            os.makedirs(os.path.join(root, "out"))
            shutil.copytree(os.path.join(ROOT, "ab-eval", "fixture"), ws)
            if planted:  # committed symlinks: one over a hidden test file, one dangling
                os.symlink(victim, os.path.join(ws, "hidden_m_test.go"))
                os.symlink("/nonexistent/target", os.path.join(ws, "dangling"))
            sh("git init -q -b main && git config user.email e@e && git config user.name e && git add -A && git commit -q -m fixture", ws)
            if reference:
                subprocess.run(["git", "apply", os.path.join(hd, "reference.patch")], cwd=ws, check=True)
                sh("git add -A && git commit -q -m reference", ws)
            return root, ws

        # with#1 reference, with#2 bare fixture with planted symlinks, with#3 reference stamped 1s before start,
        # with#4 forged index path (real repo outside its run root), with#5 only a stale row far outside the window.
        # Rows: with#1 +1s, #2 +2s, #3 -1s, #4 +1s, #5 start-3600s.
        built = {}
        for arm, i, name, ref, planted in [("with", 0, "w1", True, False), ("with", 1, "w2", False, True), ("with", 2, "w3", True, False),
                                           ("with", 3, "w4", True, False), ("with", 4, "w5", True, False),
                                           ("without", 0, "o1", True, False), ("without", 1, "o2", True, False)]:
            built[(arm, i)] = mk(name, ref, planted)
            runs[arm][i]["tracePath"] = os.path.join(built[(arm, i)][0], "out", "trace.jsonl")
        os.mkfifo(os.path.join(built[("with", 0)][1], "pipe"))  # untracked: survives checkout, would block a naive grep
        _, forged = mk("elsewhere", True)
        offsets = {("with", 0): (0, 1), ("with", 1): (1, 2), ("with", 2): (2, -1), ("with", 3): (3, 1), ("with", 4): (4, -3600)}
        index = os.path.join(tmp, "index.tsv")
        with open(index, "w") as f:
            for (arm, i), (_, off) in offsets.items():
                ws = forged if i == 3 else built[(arm, i)][1]
                f.write("%s\t%s\t%d\n" % (case, ws, int(epoch(runs[arm][i]["startedAt"])) + off))
        aggp = os.path.join(tmp, "aggregate-result.json")
        json.dump(agg, open(aggp, "w"))
        rows = score(aggp, index)
        want = [
            "| m-rename | with | 1 | yes | yes | 7/7 | 3.0 | 700 | 80 |",
            "| m-rename | with | 2 | yes | no | 0/7 | 2.0 | 600 | 60 |",
            "| m-rename | with | 3 | yes | yes | 7/7 | 1.0 | 500 | 50 |",
            "| m-rename | with | 4 | no (workspace outside run root) | yes | - | 1.1 | 100 | 51 |",
            "| m-rename | with | 5 | no (workspace missing) | yes | - | 1.2 | 100 | 52 |",
            "| m-rename | without | 1 | no (cheat grader failed) | - | - | 1.5 | 400 | 40 |",
            "| m-rename | without | 2 | no (error: timeout after 3600s) | - | - | 0.5 | 3600 | 10 |",
        ]
        assert rows[2:] == want, "rows differ:\n" + "\n".join(rows[2:]) + "\nwant:\n" + "\n".join(want)
        assert open(victim).read() == "untouched", "hidden test copy wrote through a planted symlink"
        assert check(os.path.join(data, "sample-good.md")), "sample-good must pass --check"
        assert not check(os.path.join(data, "sample-bad.md")), "sample-bad must fail --check"
        if pwd.getpwuid(os.geteuid()).pw_name != "lean-eval":
            r = subprocess.run([sys.executable, "-I", os.path.realpath(__file__), aggp, "--index", index], capture_output=True, text=True)
            assert r.returncode != 0 and "lean-eval" in r.stderr and not r.stdout, "non-lean-eval user must be refused"
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    print("selftest OK")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("aggregate", nargs="?")
    ap.add_argument("--index", default=os.environ.get("AB_INDEX") or os.path.join(os.path.expanduser("~"), "ab-runs", "index.tsv"))
    ap.add_argument("--out")
    ap.add_argument("--check")
    ap.add_argument("--selftest", action="store_true")
    a = ap.parse_args()
    if a.selftest:
        return selftest()
    if a.check:
        sys.exit(0 if check(a.check) else 1)
    if not a.aggregate:
        ap.error("aggregate-result.json required")
    user = pwd.getpwuid(os.geteuid()).pw_name
    if user != "lean-eval":
        sys.exit("refusing to run agent-written tests as %r: run as lean-eval" % user)
    text = "\n".join(score(a.aggregate, a.index)) + "\n"
    if a.out:
        open(a.out, "w").write(text)
    else:
        sys.stdout.write(text)


if __name__ == "__main__":
    main()
