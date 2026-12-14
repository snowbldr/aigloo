# /// script
# requires-python = ">=3.10"
# dependencies = ["numpy", "pillow"]
# ///
"""Check evolve.py end to end on the example problem. Takes about a minute.

    uv run test_evolve.py
"""
import json
import pickle
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).parent
TOOL, PROBLEM = HERE / "evolve.py", HERE / "example" / "paths.py"


def tool(*args):
    r = subprocess.run([sys.executable, str(TOOL), *map(str, args)], capture_output=True, text=True)
    assert r.returncode == 0, f"{args}\n{r.stdout}\n{r.stderr}"
    return r.stdout


def best(folder):
    return json.loads((folder / "best.json").read_text())


def main():
    with tempfile.TemporaryDirectory() as tmp:
        out = Path(tmp)

        assert "probe: ok" in tool("probe", PROBLEM, "-o", out)
        assert (out / "probe_start.png").exists()

        sheet = tool("rules", PROBLEM, "-o", out / "rules")
        assert "Hard limits" in sheet and "first sheet" in sheet and "PROBLEM" not in sheet
        assert "(0 changes marked)" in tool("rules", PROBLEM, "-o", out / "rules")

        first = tool("refs", PROBLEM, "-o", out / "refs", "--note", "first")
        assert "ring" in first and "gates only" in first
        assert "ranking unchanged" in tool("refs", PROBLEM, "-o", out / "refs")

        # the same seed and generation count give the same run, and a resumed
        # run ends where an unbroken one does
        tool("run", PROBLEM, "--gens", 60, "--seed", 5, "-o", out / "a")
        tool("run", PROBLEM, "--gens", 30, "--seed", 5, "-o", out / "b")
        tool("run", PROBLEM, "--gens", 60, "--seed", 5, "-o", out / "b", "--resume")
        assert best(out / "a")["score"] == best(out / "b")["score"]
        for name in ("best.png", "filmstrip.png", "top.png", "log.txt", "lineage.jsonl",
                     "events.jsonl", "summary.txt", "review.md"):
            assert (out / "a" / name).exists(), name

        # a search from noise beats the starts and reaches a valid design
        text = tool("run", PROBLEM, "--gens", 500, "--seed", 1, "-o", out / "c")
        got = best(out / "c")
        assert got["score"] > 145 and all(got["checks"].values()), got
        assert "stall breaker sprinkle: fired" in text
        packet = (out / "c" / "review.md").read_text()
        for part in ("## Flags", "## Questions for the user", "## Rules in force", "settling:",
                     "finer model:", "start kind 'noise_sparse' died out"):
            assert part in packet, part

        # the control switch turns the breakers off
        assert "stall breakers: none fired" in tool(
            "run", PROBLEM, "--gens", 500, "--seed", 1, "--no-breakers", "-o", out / "d")

        # hard limits hold in every member: no tile on the pond, a tile at each gate
        sys.path.insert(0, str(PROBLEM.parent))
        import paths
        for m in pickle.loads((out / "c" / "checkpoint.pkl").read_bytes())["pop"]:
            tiles = paths.tiles_of(m["genome"])
            assert not tiles & paths.POND and set(paths.GATES) <= tiles

        tool("sprints", PROBLEM, "--n", 2, "--gens", 60, "-o", out / "s")
        assert (out / "s" / "sprints.png").exists()
        seeded = tool("run", PROBLEM, "--seed-from", out / "s", "--gens", 20, "-o", out / "long")
        assert "gen0 kind seed:s00" in seeded
        assert best(out / "long")["score"] >= max(best(out / "s" / "s00")["score"],
                                                  best(out / "s" / "s01")["score"])

        assert "changed place" in tool("rescore", PROBLEM, out / "s", out / "long")

        # refinement never loses a check the input passed or a kept term
        # two passes in one go: the rough search, then refinement of its best,
        # which works on another description (straight runs) of the same design
        tool("run", PROBLEM, "--gens", 60, "--seed", 5, "--refine", 0.1, "-o", out / "two")
        before, after = best(out / "two"), best(out / "two" / "refined")
        assert (out / "two" / "refined" / "before_after.png").exists()
        assert all(after["checks"][k] for k, v in before["checks"].items() if v)
        assert after["terms"]["links"] >= before["terms"]["links"]

        tool("refine", PROBLEM, out / "a", "--gens", 300, "-o", out / "r")
        before, after = best(out / "a"), best(out / "r")
        assert all(after["checks"][k] for k, v in before["checks"].items() if v)
        assert after["terms"]["links"] >= before["terms"]["links"]
        assert sum(after["checks"].values()) >= sum(before["checks"].values())

        assert "lineage of the best" in tool("show", out / "c")
    print("ok")


if __name__ == "__main__":
    main()
