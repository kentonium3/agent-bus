"""Builds the reference, runs vectors on it with or without a fault, and counts. See reference.md.

    python3 runs.py build   WORK REVISION
    python3 runs.py run     WORK NAME VECTORS [--slice N] [--fault F] [--plain]
    python3 runs.py beats   WORK NAME
    python3 runs.py compare WORK FIRST SECOND CANDIDATE
    python3 runs.py table   WORK CONTROL NAME ...

WORK is a directory outside every repository. VECTORS is "all", "long" (all with a jump
of 1,000 beats or more) or a list with commas. A run records, unless --plain is given.
Its recording is WORK/NAME, its result WORK/NAME.json. Eight vectors run at a time.
--fault control is the build with the fault switches, but without a fault.
"""
import argparse
import json
import os
import platform
import queue
import re
import shutil
import subprocess
import sys
import threading
import time
from pathlib import Path

import faults

HERE = Path(__file__).resolve().parent
REPOSITORY = HERE.parents[3]
SYSTEM = {"Darwin": "darwin", "Linux": "linux", "Windows": "windows"}[platform.system()]
EXE = ".exe" if SYSTEM == "windows" else ""
PINS = ["FORMAT2", "FORMAT4"]  # In .github/workflows/slice1-shard.yml.
ENV = os.environ | {"GOMAXPROCS": "8", "GOTOOLCHAIN": "local"}
NICE = [] if SYSTEM == "windows" else ["nice", "-n", "19"]


# These have a long jump, but must replay it. Each needs its reason in reference.md.
KEPT_ON_REPLAY = ["lx-gone"]


def expected():
    return json.loads((HERE / "expect-batch.json").read_text())


def long_vectors():
    return set(expected()["batch"]) | set(KEPT_ON_REPLAY)


def binary(work, name):
    return str(work / "bin" / (name + EXE))


def build(work, revision):
    work.mkdir(parents=True)

    def go(folder, name, package, *flags):
        subprocess.run([*NICE, "go", "build", *flags, "-o", binary(work, name), package], cwd=folder, env=ENV, check=True)

    source = faults.clone(REPOSITORY, revision, work / "reference")
    go(source, "agent-bus", "./cmd/agent-bus", "-tags", "contractclock")
    go(source, "vectorgate", "./internal/buildgate/vectorgate")
    go(source, "contract-test", "./cmd/contract-test")
    workflow = (source / ".github/workflows/slice1-shard.yml").read_text()
    for pin in PINS:
        old = re.search(rf"^  {pin}_PIN: ([0-9a-f]{{40}})$", workflow, re.M)[1]
        go(faults.clone(REPOSITORY, old, work / pin.lower()), pin.lower(), "./cmd/agent-bus")
    patched = faults.make(REPOSITORY, revision, work / "faults")
    seed = faults.MODULE + "/internal/platform.Seed"
    for fault in ["control", *faults.FAULTS]:
        go(patched, fault, "./cmd/agent-bus", "-tags", "contractclock", "-ldflags", f"-X {seed}={fault} -X {seed}Marks={work / 'marks'}")


def check_go():
    """Two vectors start "go test" themselves and fail with another Go version."""
    want = re.search(r"^go (\S+)$", (REPOSITORY / "go.mod").read_text(), re.M)[1]
    have = subprocess.run(["go", "env", "GOVERSION"], cwd=REPOSITORY, env=ENV, text=True, capture_output=True).stdout.strip()
    if have != "go" + want:
        raise SystemExit(f"go{want} must be the first go in PATH, not {have or 'an older one'}")


def run_vector(work, name, vector, options):
    """Runs one vector in its own process and says what happened."""
    package = work / "reference/docs/design" / f"slice-{options.slice}-contracts"
    olds = ["--secondary-bin", binary(work, "format2")]
    if options.slice == "1":
        olds += ["--secondary-format4-bin", binary(work, "format4")]
    candidate = binary(work, options.fault or "agent-bus")
    part = work / f"{name}.parts" / vector
    if options.plain:
        command = [binary(work, "contract-test"), "run", "--logical-time", "--cli", candidate, *olds, "--only", vector, "--json", str(package)]
    else:
        command = [binary(work, "vectorgate"), "--logical-time", "--bin", candidate, *olds, "--select", "all-ci", "--require-zero-gaps",
                   "--vector-timeout", "15m", "--record", str(part), "--only", vector, str(package)]
    began = time.time()
    child = subprocess.Popen([*NICE, *command], cwd=work, env=ENV, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    output, _ = child.communicate()
    result = {"id": vector, "seconds": round(time.time() - began, 1), "pid": child.pid, "exit": child.returncode}
    if options.plain:
        end = json.loads(output)["results"][0]
    else:
        end = json.loads((part / f"{vector}.jsonl").read_text().splitlines()[-1])
        shutil.copy(part / f"{vector}.jsonl", work / name)
        result["complete"] = json.loads((part / "run.json").read_text())["complete"]
    result |= {"outcome": end["outcome"], "reason": end["reason"], "step": end.get("failing_step", "")}
    if (result["outcome"] == "passed") != (child.returncode == 0):
        raise RuntimeError(f"{vector}: {result}\n{output}")
    return result


def run(work, name, options):
    system = expected()["systems"][SYSTEM]
    long = [v for v in sorted(long_vectors()) if v in system["vectors"]]
    vectors = {"all": system["vectors"], "long": long}.get(options.vectors) or options.vectors.split(",")
    marks = work / "marks"
    marks.unlink(missing_ok=True)
    if not options.plain:
        (work / name).mkdir(mode=0o700)
        (work / f"{name}.parts").mkdir(mode=0o700)
    # The long ones first, so that no single one is left over at the end.
    waiting, results, broken = queue.SimpleQueue(), [], []
    for vector in sorted(vectors, key=lambda v: v not in long):
        waiting.put(vector)

    def work_off():
        while not broken:
            try:
                results.append(run_vector(work, name, waiting.get_nowait(), options))
            except queue.Empty:
                return
            except Exception as problem:
                broken.append(problem)

    load, began = os.getloadavg()[0] if hasattr(os, "getloadavg") else -1, time.time()
    threads = [threading.Thread(target=work_off) for _ in range(8)]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()
    if broken:
        raise broken[0]
    results.sort(key=lambda r: r["id"])
    if options.fault:
        # The parent of a controller is the runner of its vector.
        runner = {r["pid"]: r for r in results}
        for r in results:
            r["marks"] = []
        for line in marks.read_text().splitlines():
            parent, process, at, event, count = line.split()
            if int(parent) not in runner:
                raise SystemExit(f"a mark belongs to no vector: {line}")
            runner[int(parent)]["marks"].append([int(process), int(at), event, int(count)])
    whole = {"name": name, "fault": options.fault, "recorded": not options.plain, "slice": options.slice, "wall": round(time.time() - began),
             "load": [load, os.getloadavg()[0] if hasattr(os, "getloadavg") else -1], "vectors": results}
    (work / f"{name}.json").write_text(json.dumps(whole, indent=1))
    if not options.plain:
        incomplete = [r["id"] for r in results if not r["complete"]]
        (work / name / "run.json").write_text(json.dumps({"kind": "run", "schema_version": 1, "os": SYSTEM, "vectors": sorted(vectors),
                                                         "complete": not incomplete, "incomplete": incomplete or None}))
        shutil.rmtree(work / f"{name}.parts")
    failed = [r for r in results if r["outcome"] != "passed"]
    print(f"{name}: {len(results) - len(failed)} passed, {len(failed)} did not, {whole['wall']} s, load {whole['load']}")
    for r in failed:
        print(f"  {r['id']} {r['outcome']} {r['step']}: {r['reason']}")


def beats(work, name):
    """Counts the beats of each jump, and compares the long ones with the two lists."""
    long = {}
    for file in sorted((work / name).glob("*.jsonl")):
        jumps = [len(line["beats"]) for line in map(json.loads, file.read_text().splitlines()) if line["kind"] == "jump"]
        if jumps and max(jumps) >= 100:
            print(file.stem, sum(jumps), [n for n in jumps if n >= 100])
        if any(n >= 1000 for n in jumps):
            long[file.stem] = jumps
    print("vectors with a jump of 1,000 beats or more:", len(long))
    print("on no list:", sorted(long.keys() - long_vectors()), "on a list without such a jump:", sorted(long_vectors() - long.keys()))


def compare(work, first, second, candidate):
    """Runs harnessdiff and sums up its report. Three runs of the reference also work:
    then no vector batches, and only the paths of the batch list may differ."""
    command = [*NICE, "go", "run", "./internal/buildgate/harnessdiff", "--reference", work / first, "--reference", work / second,
               "--candidate", work / candidate, "--expect", HERE / "expect-batch.json", "--noise", HERE / "noise.json"]
    done = subprocess.run(list(map(str, command)), cwd=REPOSITORY, env=ENV, text=True, capture_output=True)
    file = work / f"{first}-{second}-{candidate}.txt"
    file.write_text(done.stdout + done.stderr)
    if not re.search(r"^verdict: ", done.stdout, re.M) or done.stdout.startswith("inventory:"):
        raise SystemExit(file.read_text())
    long = long_vectors()
    found = re.findall(r"^(different|undecidable): (\S+), (?:field )?(.+?), \d+ ", done.stdout, re.M)
    for name, inside in (("long vectors", True), ("other vectors", False)):
        for kind in ("undecidable", "different"):
            ids = sorted({v for k, v, part in found if k == kind and (v in long) == inside and part != "paths"})
            print(f"{name}, {kind}: {len(ids)} {' '.join(ids)}")
    print("paths:", len({v for _, v, part in found if part == "paths"}), "vectors")
    print("rules:", re.findall(r"^different: (noise rule .*)$", done.stdout, re.M) or "all proven")
    print("whole report:", file)


def table(work, control, names):
    """One row for each vector and run: whether the fault fired, what it did and whether the vector caught it."""
    clean = {r["id"]: r for r in json.loads((work / f"{control}.json").read_text())["vectors"]}

    def counts(result, event):
        return [m[3] for m in result["marks"] if m[2].startswith(event) and m[3]]

    print("run | vector | control | fired | removed without the fault | removed with it | result | reason")
    for name in names:
        whole = json.loads((work / f"{name}.json").read_text())
        for r in whole["vectors"]:
            before = clean[r["id"]]
            fired, removed, usual = len(counts(r, faults.FAULTS[whole["fault"]])), sum(counts(r, "pass.")), sum(counts(before, "pass."))
            result = "CAUGHT" if r["outcome"] != "passed" else "not caught"
            if not fired:
                result = "did not fire" if r["outcome"] == "passed" else "FAILED WITHOUT THE FAULT"
            elif whole["fault"].startswith("retain-") and removed == usual:
                result += ", removed nothing more"
            print(" | ".join(map(str, [name, r["id"], before["outcome"], fired, usual, removed, result, r["reason"]])))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("command", choices=["build", "run", "beats", "compare", "table"])
    parser.add_argument("work", type=lambda p: Path(p).resolve())
    parser.add_argument("name")
    parser.add_argument("vectors", nargs="?")
    parser.add_argument("names", nargs="*")
    parser.add_argument("--slice", default="1")
    parser.add_argument("--fault", choices=["control", *faults.FAULTS])
    parser.add_argument("--plain", action="store_true")
    given = parser.parse_args()
    check_go()
    if given.command == "build":
        build(given.work, given.name)
    elif given.command == "run":
        run(given.work, given.name, given)
    elif given.command == "beats":
        beats(given.work, given.name)
    elif given.command == "compare":
        compare(given.work, given.name, given.vectors, *given.names)
    else:
        table(given.work, given.name, [given.vectors, *given.names])
