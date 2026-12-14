# /// script
# requires-python = ">=3.10"
# dependencies = ["numpy", "pillow"]
# ///
"""A small driver for evolutionary search. The problem is a Python file.

Run with uv (no install step):  uv run evolve.py <command> PROBLEM.py ...
Add what the problem imports:   uv run --with scipy evolve.py ...

Commands
  probe   PROBLEM                 check the problem file before any run: starts,
                                  mutation, repeatable scores, speed, how results show
  run     PROBLEM -o DIR          one search. --minutes 1 (or --gens N), --resume,
                                  --seed-from DIR... to start from other runs' best
  sprints PROBLEM -o DIR          --n 10 short runs with different seeds; their
                                  winners seed a long run through --seed-from
  refs    PROBLEM -o DIR          rescore the reference designs and compare with
                                  the last time; run before and after a rule change
  rescore PROBLEM DIR...          rescore the best of each run, and the references,
                                  with evaluate_fine; shows where the cheap score lies
  refine  PROBLEM DIR -o DIR2     the second pass: clean a run's best. Nothing the
                                  input passed may fail, nothing kept may fall
                                  below the input. --fine cleans under evaluate_fine.
                                  `run --refine MINUTES` does both passes in one go
  rules   PROBLEM -o DIR          write the rules sheet (goal, every rule and check,
                                  the fact behind each) and mark what changed since
                                  the last one. Show it before the first run and
                                  after every change
  show    DIR                     summary of a run: best, terms, checklist, stall
                                  breakers and whether each one helped, lineage

The problem file defines
  random_genome(laws)             a fresh start (required), or STARTS, a dict of
                                  name -> function(laws), one per kind of start
  mutate(genome, laws)            a changed copy (required); never edit in place
  evaluate(genome)                required. Returns a dict:
                                    score   float, higher is better
                                    terms   {name: number} the parts of the score
                                    checks  {name: bool} the validity checklist,
                                            reported, never added to the score
                                    ok      False if a hard rule is broken (optional)
  crossover(a, b, laws)           optional
  draw(genome, path)              optional, writes a PNG of a result, for problems
                                  a person judges by eye (shapes, layouts, paths)
  REFERENCES                      optional {name: genome} of known designs
  evaluate_fine(genome)           optional, a slower and truer evaluate

  GOAL, FREEDOM, RULES            the rules sheet: the goal in a sentence, what the
                                  search is free to do, and one entry per rule:
                                  {"name", "kind", "fact", "value", "basis"} with
                                  kind hard, reward, cost, floor, check or measure.
                                  Names must match what evaluate returns; probe
                                  says so when they do not. Optional "measure" and
                                  "limit" let the review see a result parked on it
  ASSUMPTIONS                     optional list: what was left out as not a real limit
  review(genome, result)          optional, a list of plain sentences about this
                                  result for the review packet: the numbers and
                                  facts a person judges it by (pieces, totals,
                                  roughness, anything the score alone hides).
                                  A problem needs draw, review or both, so the
                                  user has something to judge

Every run writes review.md: the result, its pictures if any, automatic flags with
their evidence, questions for the user, and the rules in force.

evaluate may also return `measures`, {name: number}: reported with the terms
but not part of the score (the thinnest section, the weakest member).

The refinement pass, all optional
  refine_mutate(genome, laws)     gentler moves than the rough search uses
  refine_score(genome, result, base)
                                  the pass's score: usually the rough score, a
                                  modest reward for tidiness, and a charge for
                                  every term that fell below the input (base)
  REFINE_KEEP                     terms or measures that may never fall below
                                  the input's: the hard floors
  refine_start(genome)            turn a rough result into another description
                                  to refine in (curves fitted to what the raw
                                  units formed, say). Then refine_mutate works
                                  on that description, and
  refine_express(description)     turns it back into a genome, so evaluate and
                                  draw stay the one home of every rule

A genome is anything that pickles. evaluate must give the same answer for the
same genome, and must not call a model or an outside service.
"""
import argparse
import hashlib
import importlib.util
import json
import math
import multiprocessing as mp
import os
import pickle
import random
import sys
import time
from pathlib import Path


# ------------------------------------------------------------ randomness

class Laws:
    """Random draws shaped the way natural variation is shaped.

    Most changes are small and a few are large. `heat` runs from 0 (the best
    is still improving) to 1 (deep in a rut); long jumps get likelier and
    longer as it rises, so the search widens only when it is stuck.
    """

    def __init__(self, seed, heat=0.0):
        self.rng = random.Random(seed)
        self.heat = heat
        self.move = None  # mutate may name the move it made, for the statistics

    def normal(self, mean=0.0, sd=1.0):
        return self.rng.gauss(mean, sd)

    def lognormal(self, median=1.0, sigma=0.5):
        """Sizes and counts: always positive, mostly near the median."""
        return median * math.exp(self.rng.gauss(0.0, sigma))

    def power(self, xmin=1.0, alpha=2.0):
        """A long jump: P(x) ~ x^-alpha above xmin. Rare, sometimes huge."""
        return xmin * (1.0 - self.rng.random()) ** (-1.0 / (alpha - 1.0))

    def long_jump(self):
        """True when this move should be a long one."""
        return self.rng.random() < 0.05 + 0.45 * self.heat

    def step(self, typical=1.0, cap=None):
        """A step size: log-normal near `typical`, or now and then a power-law
        jump whose reach grows with heat."""
        if self.long_jump():
            x = self.power(typical * (2.0 + 6.0 * self.heat), 2.0)
        else:
            x = self.lognormal(typical, 0.5)
        return min(x, cap) if cap is not None else x

    def count(self, typical=1, cap=None):
        """How many places to change: a whole number of at least one."""
        return max(1, int(round(self.step(typical, cap))))

    def chance(self, p):
        return self.rng.random() < p

    def pick(self, seq):
        return seq[self.rng.randrange(len(seq))]

    def randint(self, lo, hi):
        """A whole number from lo to hi, both included."""
        return self.rng.randint(lo, hi)

    def uniform(self, lo=0.0, hi=1.0):
        return self.rng.uniform(lo, hi)


# ------------------------------------------------------------ the problem

def load_problem(path):
    path = Path(path).resolve()
    if not path.exists():
        sys.exit(f"error: no problem file at {path}")
    sys.path.insert(0, str(path.parent))
    spec = importlib.util.spec_from_file_location("problem", path)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    for name in ("mutate", "evaluate"):
        if not hasattr(mod, name):
            sys.exit(f"error: {path.name} must define {name}()")
    if not hasattr(mod, "STARTS") and not hasattr(mod, "random_genome"):
        sys.exit(f"error: {path.name} must define random_genome() or STARTS")
    return mod


def starts_of(mod):
    return getattr(mod, "STARTS", None) or {"random": mod.random_genome}


def normalise(res):
    """Make an evaluate() result regular. A missing score breaks a hard rule."""
    score = res.get("score")
    ok = bool(res.get("ok", True)) and score is not None and math.isfinite(score)
    return {"score": float(score) if ok else float("-inf"), "ok": ok,
            "terms": {k: float(v) for k, v in res.get("terms", {}).items()},
            "checks": {k: bool(v) for k, v in res.get("checks", {}).items()},
            "measures": {k: float(v) for k, v in res.get("measures", {}).items()},
            **({"error": res["error"]} if "error" in res else {})}


_W = {}  # per-worker state: the problem module and the refine baseline


def _init_worker(path, fine, base):
    _W["mod"] = load_problem(path)
    _W["fine"] = fine
    _W["base"] = base


def _evaluate(genome):
    mod = _W["mod"]
    base = _W["base"]
    try:
        raw = genome
        if base is not None and hasattr(mod, "refine_express"):
            raw = mod.refine_express(genome)
        fn = mod.evaluate_fine if _W["fine"] else mod.evaluate
        res = normalise(fn(raw))
        if base is not None and res["ok"]:
            res = refine_rules(mod, genome, res, base)
    except Exception as e:  # a crash is a broken member, not a broken run
        return normalise({"score": None, "error": f"{type(e).__name__}: {e}"})
    return res


def refine_rules(mod, genome, res, base):
    """Refinement may not undo the rough search: every check the input passed
    must still pass, and nothing named in REFINE_KEEP may fall below the
    input. A member that breaks this ranks below every member that does not,
    graded by how much, so a start that breaks it is led back inside."""
    lost = [k for k, v in base["checks"].items() if v and not res["checks"].get(k, False)]
    now, was = {**res["terms"], **res["measures"]}, {**base["terms"], **base["measures"]}
    fell = {k: was.get(k, 0.0) - now.get(k, 0.0) for k in getattr(mod, "REFINE_KEEP", [])
            if now.get(k, 0.0) < was.get(k, 0.0) - 1e-9}
    if lost or fell:
        res["ok"] = False
        res["score"] = -float(len(lost)) - sum(fell.values())
        res["broke"] = lost + list(fell)
    elif hasattr(mod, "refine_score"):
        res["rough"] = res["score"]  # the search's own score, kept for the comparison
        res["score"] = float(mod.refine_score(genome, res, base))
    return res


class Evaluator:
    def __init__(self, path, workers, fine=False, base=None):
        self.args = (str(path), fine, base)
        self.workers = workers
        self.pool = None
        if workers > 1:
            self.pool = mp.get_context("spawn").Pool(workers, _init_worker, self.args)
        else:
            _init_worker(*self.args)

    def __call__(self, genomes):
        if not genomes:
            return []
        if self.pool is None:
            return [_evaluate(g) for g in genomes]
        chunk = max(1, len(genomes) // (self.workers * 4))
        return self.pool.map(_evaluate, genomes, chunksize=chunk)

    def close(self):
        if self.pool is not None:
            self.pool.terminate()


# ------------------------------------------------------------ members

def file_hash(path):
    return hashlib.sha1(Path(path).read_bytes()).hexdigest()


def key_of(genome):
    return hashlib.sha1(pickle.dumps(genome)).hexdigest()


def rank(m):
    """Sort key: members inside the hard rules first, then by score."""
    return (m["res"]["ok"], m["res"]["score"])


def valid(res):
    return res["ok"] and all(res["checks"].values())


def fmt(x):
    return "-inf" if x == float("-inf") else f"{x:.4g}"


def terms_text(res):
    return " ".join(f"{k}={fmt(v)}" for k, v in {**res["terms"], **res.get("measures", {})}.items())


def failed_checks(res):
    return [k for k, v in res["checks"].items() if not v] + res.get("broke", [])


# ------------------------------------------------------------ pictures

def sheet(mod, items, path, cell=260):
    """One picture of several members side by side, each with a caption.
    items: [(caption, genome)]. Returns the path, or None with no draw()."""
    if not hasattr(mod, "draw") or not items:
        return None
    from PIL import Image, ImageDraw
    path = Path(path)
    tiles = []
    for i, (caption, genome) in enumerate(items):
        tmp = path.with_name(f".{path.stem}_{i}.png")
        mod.draw(genome, str(tmp))
        im = Image.open(tmp).convert("RGB")
        im.thumbnail((cell, cell))
        tiles.append((caption, im.copy()))
        tmp.unlink()
    cols = min(len(tiles), 5)
    rows = math.ceil(len(tiles) / cols)
    pad, cap = 8, 30
    out = Image.new("RGB", (cols * (cell + pad) + pad, rows * (cell + cap + pad) + pad), "white")
    d = ImageDraw.Draw(out)
    for i, (caption, im) in enumerate(tiles):
        x = pad + (i % cols) * (cell + pad)
        y = pad + (i // cols) * (cell + cap + pad)
        out.paste(im, (x + (cell - im.width) // 2, y + cap))
        d.multiline_text((x, y), caption, fill="black", spacing=2)
    out.save(path)
    return path


def spread(seq, n):
    """At most n items, evenly spaced, always the first and the last."""
    if len(seq) <= n:
        return list(seq)
    return [seq[round(i * (len(seq) - 1) / (n - 1))] for i in range(n)]


# ------------------------------------------------------------ the search

def new_state(args):
    return {"gen": 0, "elapsed": 0.0, "pop": [], "next_id": 0, "rut": 0,
            "best_score": float("-inf"), "rut_ref": float("-inf"), "events": [],
            "film": [], "credit": {}, "moves": {}, "trace": [], "gone": {},
            "lineage": {}, "seed": args.seed, "rng": None, "gen0": []}


def member(state, genome, op, parents=(), kind=None):
    m = {"id": state["next_id"], "genome": genome, "op": op, "parents": list(parents),
         "kind": kind, "born": state["gen"], "res": None}
    state["next_id"] += 1
    return m


def seeds_from(paths, top):
    """The best few members of every checkpoint under the given folders."""
    out = []
    for p in paths:
        p = Path(p)
        files = [p] if p.is_file() else sorted(p.rglob("checkpoint.pkl"))
        if not files:
            sys.exit(f"error: no checkpoint.pkl under {p}")
        for f in files:
            pop = pickle.loads(f.read_bytes())["pop"]
            out += [(f.parent.name, m["genome"]) for m in sorted(pop, key=rank, reverse=True)[:top]]
    return out


def first_population(mod, state, laws, args, seeds):
    pop, seen = [], set()

    def add(m):
        k = key_of(m["genome"])
        if k not in seen:
            seen.add(k)
            pop.append(m)

    for name, genome in seeds:
        add(member(state, genome, "seed", kind=f"seed:{name}"))
    kinds = list(starts_of(mod).items())
    given = list(pop)
    tries = 0
    while len(pop) < args.pop and tries < args.pop * 20:
        if given and tries % 2 == 0:  # with seeds, half the rest are their mutants
            a = given[(tries // 2) % len(given)]
            g, op = mutated(mod, a["genome"], laws)
            add(member(state, g, op, (a["id"],), a["kind"]))
        else:
            name, make = kinds[tries % len(kinds)]
            add(member(state, make(laws), "start", kind=name))
        tries += 1
    return pop


def mutated(mod, genome, laws):
    """A mutated copy and the name of the move, if mutate() set laws.move."""
    laws.move = None
    g = mod.mutate(genome, laws)
    return g, (f"mutate:{laws.move}" if laws.move else "mutate")


def tournament(pop, laws, k=3):
    return max((laws.pick(pop) for _ in range(k)), key=rank)


def breed(mod, state, laws, args, n):
    """n children: mostly mutated copies of good members, some crossed first,
    and a few wildcards that owe nothing to the current population."""
    pop = state["pop"]
    seen = {key_of(m["genome"]) for m in pop}
    kinds = list(starts_of(mod).items())
    children, tries = [], 0
    while len(children) < n and tries < n * 10:
        tries += 1
        if laws.chance(args.wild):
            name, make = laws.pick(kinds)
            child = member(state, make(laws), "wildcard", kind=name)
        else:
            a = tournament(pop, laws)
            if hasattr(mod, "crossover") and laws.chance(args.cross):
                b = tournament(pop, laws)
                g, _ = mutated(mod, mod.crossover(a["genome"], b["genome"], laws), laws)
                child = member(state, g, "cross", (a["id"], b["id"]), a["kind"])
            else:
                g, op = mutated(mod, a["genome"], laws)
                child = member(state, g, op, (a["id"],), a["kind"])
        k = key_of(child["genome"])
        if k not in seen:
            seen.add(k)
            children.append(child)
    return children


def sprinkle(mod, state, laws, args):
    """Stall breaker: the best quarter stays clean; the rest is replaced by
    hot mutants of the keepers and by fresh starts, half and half."""
    pop = sorted(state["pop"], key=rank, reverse=True)
    keep = pop[:max(2, len(pop) // 4)]
    kinds = list(starts_of(mod).items())
    hot = Laws(laws.rng.random(), heat=1.0)
    fresh = []
    while len(keep) + len(fresh) < len(pop):
        if len(fresh) % 2 == 0:
            a = laws.pick(keep)
            g = a["genome"]
            for _ in range(3):
                g = mod.mutate(g, hot)
            fresh.append(member(state, g, "sprinkle", (a["id"],), a["kind"]))
        else:
            name, make = laws.pick(kinds)
            fresh.append(member(state, make(laws), "sprinkle", kind=name))
    return keep, fresh


def restart(mod, state, laws, args):
    """Last breaker, the stall rule: the population has converged and the
    softer breakers did not help. Keep the single best, start the rest over."""
    best = max(state["pop"], key=rank)
    kinds = list(starts_of(mod).items())
    fresh = []
    while 1 + len(fresh) < len(state["pop"]):
        name, make = kinds[len(fresh) % len(kinds)]
        fresh.append(member(state, make(laws), "restart", kind=name))
    return [best], fresh


def note_event(state, kind, args):
    state["events"].append({"gen": state["gen"], "kind": kind, "rut": state["rut"],
                            "best_before": state["best_score"],
                            "judge_at": state["gen"] + args.rut, "gain": args.gain,
                            "best_after": None,
                            "improved": None})


def judge_events(state, final=False):
    """Every breaker is judged: did the best gain within one rut length?
    "Followed by a gain" is not proof the breaker caused it; --no-breakers
    on the same seed is the control run that would show that."""
    for e in state["events"]:
        if e["improved"] is None and (final or state["gen"] >= e["judge_at"]):
            e["best_after"] = state["best_score"]
            e["improved"] = state["best_score"] > e["best_before"] + e["gain"]


def record(state, m):
    state["lineage"][m["id"]] = {"id": m["id"], "op": m["op"], "parents": m["parents"],
                                 "kind": m["kind"], "born": m["born"],
                                 "score": m["res"]["score"]}


def gen0_report(state, log):
    """Start kinds side by side. A kind that never scores is more often a bug
    in how that start is built than a bad idea."""
    by = {}
    for m in state["pop"]:
        by.setdefault(m["kind"], []).append(m)
    for kind, ms in sorted(by.items()):
        scores = sorted(m["res"]["score"] for m in ms if m["res"]["ok"])
        line = {"kind": kind, "n": len(ms), "ok": len(scores),
                "valid": sum(valid(m["res"]) for m in ms),
                "best": scores[-1] if scores else None,
                "median": scores[len(scores) // 2] if scores else None,
                "terms": {k: sum(m["res"]["terms"].get(k, 0.0) for m in ms) / len(ms)
                          for k in ms[0]["res"]["terms"]}}
        state["gen0"].append(line)
        log(f"gen0 kind {kind}: n {line['n']} inside hard rules {line['ok']} "
            f"valid {line['valid']} best {fmt(line['best']) if scores else 'none'} "
            f"median {fmt(line['median']) if scores else 'none'}")
    errors = [m["res"]["error"] for m in state["pop"] if "error" in m["res"]]
    if errors:
        log(f"gen0 WARNING: evaluate raised on {len(errors)} members, first: {errors[0]}")


def save(state, out, laws):
    state["rng"] = laws.rng.getstate()
    tmp = out / "checkpoint.tmp"
    tmp.write_bytes(pickle.dumps(state))
    os.replace(tmp, out / "checkpoint.pkl")
    with open(out / "events.jsonl", "w") as f:
        for e in state["events"]:
            f.write(json.dumps(e) + "\n")
    with open(out / "lineage.jsonl", "w") as f:
        for rec in state["lineage"].values():
            f.write(json.dumps(rec) + "\n")


def search(mod, args, out, evaluate, seeds=(), quiet=False, base=None):
    """The loop. Returns the final state; everything is also on disk in `out`."""
    out.mkdir(parents=True, exist_ok=True)
    ckpt = out / "checkpoint.pkl"
    if args.resume and ckpt.exists():
        state = pickle.loads(ckpt.read_bytes())
        if state.get("problem") != file_hash(args.problem):
            print("WARNING: the problem file changed since this run began. Its earlier scores were "
                  "made under other rules; start a new run to compare like with like.", flush=True)
        laws = Laws(state["seed"])
        laws.rng.setstate(state["rng"])
        logf = open(out / "log.txt", "a")
    else:
        if ckpt.exists() and not args.resume:
            sys.exit(f"error: {out} already holds a run. Use --resume or another -o.")
        state = new_state(args)
        state["problem"] = file_hash(args.problem)
        laws = Laws(args.seed)
        logf = open(out / "log.txt", "w")

    def log(line):
        logf.write(line + "\n")
        logf.flush()
        if not quiet:
            print(line, flush=True)

    t0 = time.time() - state["elapsed"]
    budget = args.minutes * 60 if args.minutes else None
    last_save = time.time()

    if not state["pop"]:
        pop = first_population(mod, state, laws, args, seeds)
        for m, res in zip(pop, evaluate([m["genome"] for m in pop])):
            m["res"] = res
        state["pop"] = sorted(pop, key=rank, reverse=True)
        gen0_report(state, log)
        for m in state["pop"]:
            record(state, m)

    while True:
        pop = state["pop"]
        best = pop[0]
        if best["res"]["score"] > state["best_score"] + 1e-12:
            state["best_score"] = best["res"]["score"]
            state["credit"][best["op"]] = state["credit"].get(best["op"], 0) + 1
            state["film"].append((state["gen"], best["res"]["score"], best["genome"]))
            if len(state["film"]) > 400:
                state["film"] = spread(state["film"], 200)
        seen = {m["kind"] for m in pop}
        for line in state["gen0"]:  # census: when did each kind of start die out?
            if line["kind"] not in seen:
                state["gone"].setdefault(line["kind"], state["gen"])
        if not state["trace"] or state["trace"][-1]["id"] != best["id"]:
            state["trace"].append({"id": best["id"], "gen": state["gen"], "t": time.time() - t0,
                                   "score": best["res"]["score"], "terms": best["res"]["terms"],
                                   "checks": best["res"]["checks"]})
            if len(state["trace"]) > 2000:
                state["trace"] = spread(state["trace"], 1000)
        # A gain is --gain over the best at the last gain, so a slow creep of
        # tiny steps still counts once it adds up.
        if state["best_score"] > state["rut_ref"] + args.gain:
            state["rut_ref"] = state["best_score"]
            state["rut"] = 0
            state["last_gain"] = (state["gen"], time.time() - t0)
        else:
            state["rut"] += 1
        judge_events(state)
        # Position in the stall ladder, which repeats every --rut generations
        # of an unbroken rut: calm for a third, then heat rises to 1.
        r = args.rut
        at = state["rut"] % r if state["rut"] else 0
        laws.heat = 0.0 if args.no_breakers else min(1.0, max(0.0, (at - r / 3) / (r * 2 / 3)))
        if state["rut"] and at == 0:
            laws.heat = 0.0 if args.no_breakers else 1.0
        state["elapsed"] = time.time() - t0

        scores = [m["res"]["score"] for m in pop if m["res"]["ok"]]
        med = fmt(sorted(scores)[len(scores) // 2]) if scores else "none"
        log(f"gen {state['gen']} t {state['elapsed']:.0f}s best {fmt(best['res']['score'])} "
            f"median {med} valid {sum(valid(m['res']) for m in pop)}/{len(pop)} "
            f"rut {state['rut']} heat {laws.heat:.2f} by {best['op']} | {terms_text(best['res'])}"
            + (f" | fails {','.join(failed_checks(best['res']))}" if failed_checks(best["res"]) else ""))

        if time.time() - last_save > args.save_every:
            save(state, out, laws)
            last_save = time.time()
        if budget is not None and state["elapsed"] >= budget:
            break
        if args.gens is not None and state["gen"] >= args.gens:
            break

        # Stall breakers, mildest first: long jumps from a third of the way
        # in (heat, above), one sprinkle at two thirds, the stall rule at the end.
        rut = state["rut"]
        keep, fresh = pop, None
        if base is None and rut > 0 and not args.no_breakers:
            if at == math.ceil(r / 3):
                note_event(state, "long_jumps", args)
                log(f"stall: {rut} generations without a gain, long jumps now likelier")
            elif at == math.ceil(2 * r / 3):
                note_event(state, "sprinkle", args)
                log(f"stall: {rut} generations without a gain, sprinkling noise; "
                    "the best quarter is kept clean")
                keep, fresh = sprinkle(mod, state, laws, args)
            elif at == 0 and args.on_stall == "stop":
                log(f"stall: {rut} generations without a gain, stopping (stall rule)")
                break
            elif at == 0 and args.on_stall == "restart":
                note_event(state, "restart", args)
                log(f"stall: {rut} generations without a gain, restart around the best")
                keep, fresh = restart(mod, state, laws, args)

        state["gen"] += 1
        if fresh is None:
            fresh = breed(mod, state, laws, args, args.children or len(pop))
        for m in fresh:
            m["born"] = state["gen"]
        for m, res in zip(fresh, evaluate([m["genome"] for m in fresh])):
            m["res"] = res
            if m["parents"]:  # how often does each kind of move beat its parent?
                tally = state["moves"].setdefault(m["op"], [0, 0])
                tally[0] += 1
                tally[1] += res["score"] > state["lineage"][m["parents"][0]]["score"]
        size = len(pop)
        state["pop"] = sorted(keep + fresh, key=rank, reverse=True)[:size]
        for m in state["pop"]:
            if m["id"] not in state["lineage"]:
                record(state, m)

    judge_events(state, final=True)
    state["elapsed"] = time.time() - t0
    save(state, out, laws)
    logf.close()
    return state


# ------------------------------------------------------------ reporting

def ancestry(state, mid):
    """The chain of first parents from a member back to its start."""
    chain = []
    while mid is not None and mid in state["lineage"]:
        rec = state["lineage"][mid]
        chain.append(rec)
        mid = rec["parents"][0] if rec["parents"] else None
    return chain[::-1]


def summary(state, mod=None, out=None, stage="run", refining=False):
    best = state["pop"][0]
    res = best["res"]
    lines = [f"best score {fmt(res['score'])} after {state['gen']} generations, "
             f"{state['elapsed']:.0f}s (a model score, not a measurement)",
             f"terms: {terms_text(res) or 'none reported'}"]
    g, t = state.get("last_gain", (0, 0.0))
    if state["gen"] and state["elapsed"] - t > 0.5 * state["elapsed"]:
        lines.append(f"last gain at generation {g}, {t:.0f}s in: the rest of the budget bought "
                     "nothing. More time will not help; more seeds or a better score might.")
    if not res["ok"]:
        lines.append("HARD RULE BROKEN by the best member: no member got inside the hard rules"
                     + (f" ({', '.join(res['broke'])} fell below the input)" if res.get("broke") else ""))
    if res["checks"]:
        lines.append("checklist: " + ", ".join(f"{k} {'pass' if v else 'FAIL'}"
                                               for k, v in res["checks"].items()))
    kinds = {}
    for m in state["pop"]:
        kinds[m["kind"]] = kinds.get(m["kind"], 0) + 1
    lines.append("final population by start kind: "
                 + ", ".join(f"{k} {n}" for k, n in sorted(kinds.items(), key=lambda kv: -kv[1])))
    lines.append("best improved by: "
                 + ", ".join(f"{k} {n}" for k, n in sorted(state["credit"].items())))
    lines.append("moves (children made, share that beat their parent): "
                 + ", ".join(f"{k} {n} {100 * w / n:.0f}%" for k, (n, w) in sorted(state["moves"].items())))
    by = {}
    for e in state["events"]:
        b = by.setdefault(e["kind"], [0, 0])
        b[0] += 1
        b[1] += bool(e["improved"])
    for kind, (n, good) in by.items():
        lines.append(f"stall breaker {kind}: fired {n}, followed by a gain {good} "
                     "(not proof of cause without a --no-breakers control)")
    if not by:
        lines.append("stall breakers: none fired")
    chain = ancestry(state, best["id"])
    ops = {}
    for rec in chain:
        ops[rec["op"]] = ops.get(rec["op"], 0) + 1
    if chain:
        lines.append(f"lineage of the best: {len(chain)} steps from a '{chain[0]['kind']}' start ("
                     + ", ".join(f"{k} {n}" for k, n in sorted(ops.items())) + ")")
    if mod is not None and out is not None and hasattr(mod, "draw"):
        mod.draw(best["genome"], str(out / "best.png"))
        film = [(f"gen {g}\nscore {fmt(s)}", genome) for g, s, genome in spread(state["film"], 8)]
        sheet(mod, film, out / "filmstrip.png")
        top = [(f"#{i + 1} score {fmt(m['res']['score'])}\n"
                + ("valid" if valid(m["res"]) else "fails " + ",".join(failed_checks(m["res"])) or "hard rule"),
                m["genome"]) for i, m in enumerate(state["pop"][:10])]
        sheet(mod, top, out / "top.png")
        lines.append(f"pictures: {out / 'best.png'}, {out / 'filmstrip.png'}, {out / 'top.png'}")
    if out is not None:
        (out / "best.json").write_text(json.dumps(
            {"score": res["score"], "ok": res["ok"], "terms": res["terms"],
             "measures": res.get("measures", {}), "checks": res["checks"], "generations": state["gen"],
             "seconds": round(state["elapsed"], 1), "seed": state["seed"]}, indent=2))
        (out / "summary.txt").write_text("\n".join(lines) + "\n")
        if mod is not None:
            flags = write_review(mod, state, out, stage, "\n".join(lines), refining)
            lines.append(f"review packet: {out / 'review.md'} ({len(flags)} flags)"
                         + "".join(f"\n  FLAG: {title}" for title, _ in flags))
    return "\n".join(lines)


# ------------------------------------------------------------ rules sheet

SECTIONS = [("hard", "Hard limits", "No candidate can break these."),
            ("reward", "Rewards", "Each pays along its whole range. The score is the sum of rewards, costs and floors."),
            ("cost", "Costs", "Graded: the more of it, the more it costs."),
            ("floor", "Floors", "Nothing is earned above the floor; falling below it costs."),
            ("check", "Validity checklist", "Yes or no. Reported beside the score, never added to it."),
            ("measure", "Measures", "Reported with every result. Not part of the score.")]


def rules_problems(mod, res):
    """Does the declared sheet match what evaluate() really returns?"""
    rules = getattr(mod, "RULES", None)
    if not rules:
        return ["no RULES: the user cannot read a result against the rules that made it"]
    out = [f"RULES entry {r.get('name', '?')!r} needs name, kind, fact and value"
           for r in rules if not all(r.get(k) for k in ("name", "kind", "fact", "value"))]
    out += [f"RULES entry {r['name']!r} has unknown kind {r['kind']!r}" for r in rules
            if r.get("kind") not in [k for k, _, _ in SECTIONS]]
    named = lambda kinds: {r["name"] for r in rules if r.get("kind") in kinds}
    for what, got, want in (("score term", set(res["terms"]), named(("reward", "cost", "floor"))),
                            ("check", set(res["checks"]), named(("check",))),
                            ("measure", set(res["measures"]), named(("measure",)))):
        out += [f"{what} '{n}' is returned by evaluate but is not on the rules sheet" for n in sorted(got - want)]
        out += [f"{what} '{n}' is on the rules sheet but evaluate does not return it" for n in sorted(want - got)]
    if not getattr(mod, "GOAL", ""):
        out.append("no GOAL: say in one sentence what the search is for")
    return out


def rules_sheet(mod, title, prev=None):
    """The sheet as markdown. With the previous sheet's rules, changes are marked."""
    rules = getattr(mod, "RULES", [])
    old = {r["name"]: r for r in prev} if prev is not None else {}
    lines = [f"# Rules sheet: {title}", "",
             f"Goal: {getattr(mod, 'GOAL', 'not stated')}", "",
             f"The search is free to: {getattr(mod, 'FREEDOM', 'do anything the rules below do not forbid')}", "",
             "Every score is a model number, not a measurement.", ""]
    for kind, head, note in SECTIONS:
        mine = [r for r in rules if r.get("kind") == kind]
        if not mine:
            continue
        lines += [f"## {head}", "", note, ""]
        for r in mine:
            mark = ""
            if prev is not None and r["name"] not in old:
                mark = "[NEW] "
            elif prev is not None and any(old[r["name"]].get(k) != r.get(k) for k in ("kind", "fact", "value", "basis")):
                mark = f"[CHANGED, was: {old[r['name']].get('value')}] "
            lines.append(f"- {mark}{r['name']}: {r.get('fact', '')} Value: {r.get('value', '')}. "
                         f"Basis: {r.get('basis', 'not stated')}.")
        lines.append("")
    gone = [n for n in old if n not in {r["name"] for r in rules}]
    if gone:
        lines += ["## Removed since the last sheet", ""] + [f"- [REMOVED] {n}: {old[n].get('fact', '')}" for n in gone] + [""]
    if getattr(mod, "ASSUMPTIONS", None):
        lines += ["## Left out on purpose", "", "Pictures of the answer, not real limits. The search may break them.", ""]
        lines += [f"- {a}" for a in mod.ASSUMPTIONS] + [""]
    return "\n".join(lines)


def cmd_rules(args):
    mod = load_problem(args.problem)
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    _init_worker(str(Path(args.problem).resolve()), False, None)
    laws = Laws(args.seed)
    res = _evaluate(next(iter(starts_of(mod).values()))(laws))
    problems = rules_problems(mod, res)
    store = out / "rules.json"
    prev = json.loads(store.read_text()) if store.exists() else None
    text = rules_sheet(mod, Path(args.problem).name, prev)
    (out / "rules.md").write_text(text)
    store.write_text(json.dumps(getattr(mod, "RULES", []), indent=1))
    with open(out / "rules_history.jsonl", "a") as f:
        f.write(json.dumps({"time": time.strftime("%Y-%m-%d %H:%M:%S"), "note": args.note,
                            "rules": getattr(mod, "RULES", [])}) + "\n")
    print(text)
    for p in problems:
        print("PROBLEM: " + p)
    changed = text.count("[NEW]") + text.count("[CHANGED") + text.count("[REMOVED]")
    print(f"written: {out / 'rules.md'}" + (f" ({changed} changes marked)" if prev is not None else " (first sheet)"))
    return 1 if problems else 0


# ------------------------------------------------------------ review packet

def flags_of(mod, state, refining=False):
    """Things a person usually catches only by looking, found without being
    asked. Returns (flags, notes, questions); a flag is (title, evidence)."""
    flags, notes, asks = [], [], []
    pop = state["pop"]
    best = pop[0]
    res = best["res"]
    trace = state.get("trace", [])
    gens = max(1, state["gen"])

    # a kind of start that dies at once
    for line in state["gen0"]:
        died = state.get("gone", {}).get(line["kind"])
        others = [o for o in state["gen0"] if o is not line and o["median"] is not None]
        if line["kind"].startswith("seed:") or not others:
            continue
        if line["ok"] == 0 or (died is not None and died <= max(5, gens // 50)):
            ref = max(others, key=lambda o: o["best"])
            gaps = {k: line["terms"].get(k, 0.0) - ref["terms"].get(k, 0.0) for k in line["terms"]}
            worst = min(gaps, key=gaps.get) if gaps else None
            flags.append((f"start kind '{line['kind']}' died out by generation {died if died is not None else 0}",
                          f"at generation 0 its best score was {fmt(line['best']) if line['best'] is not None else 'none'} "
                          f"against {fmt(ref['best'])} for '{ref['kind']}'"
                          + (f"; the term that sinks it is '{worst}' ({fmt(line['terms'][worst])} against "
                             f"{fmt(ref['terms'][worst])})" if worst else "")
                          + ". Check how that start is built before deciding the idea is bad."))
    errors = [m["res"]["error"] for m in pop if "error" in m["res"]]
    if errors:
        flags.append((f"evaluate raised on {len(errors)} members of the final population", errors[0]))

    # a check that stays failed while the score climbs
    for name, passed in res["checks"].items():
        if passed or not trace:
            continue
        since = trace[0]
        for e in trace:
            if e["checks"].get(name):
                since = None
            elif since is None:
                since = e
        if since is None:
            since = trace[-1]
        span, rise = state["gen"] - since["gen"], res["score"] - since["score"]
        if span >= max(20, gens // 4) and rise > 0:
            moves = {k: res["terms"].get(k, 0.0) - since["terms"].get(k, 0.0) for k in res["terms"]}
            top = max(moves, key=moves.get) if moves else None
            flags.append((f"check '{name}' has failed for {span} generations while the score rose {fmt(rise)}",
                          (f"over that stretch '{top}' gained {fmt(moves[top])}. " if top else "")
                          + "Something pays more than this failure costs, so more time will not fix it."))
            asks.append(f"Is '{name}' a real limit? If it is, failing it has to cost more than "
                        f"{'the ' + repr(top) + ' term' if top else 'the score'} can pay.")
    ok_lower = next((i for i, m in enumerate(pop[:20]) if valid(m["res"])), None)
    if not valid(res) and ok_lower:
        flags.append((f"the top score fails the checklist but member #{ok_lower + 1} passes every check",
                      f"#1 scores {fmt(res['score'])} and fails {', '.join(failed_checks(res))}; "
                      f"#{ok_lower + 1} scores {fmt(pop[ok_lower]['res']['score'])}. Show both."))

    # against the references, cheap and fine
    refs = {} if refining else getattr(mod, "REFERENCES", {})
    if refs:
        rr = {n: normalise(mod.evaluate(g)) for n, g in refs.items()}
        top_ref = max(rr, key=lambda n: (rr[n]["ok"], rr[n]["score"]))
        notes.append(f"against the references: the result scores {fmt(res['score'])}, the best reference "
                     f"('{top_ref}') {fmt(rr[top_ref]['score'])}")
        sane = [n for n in rr if valid(rr[n])] or list(rr)
        for k, v in res["terms"].items():
            lead = max(sane, key=lambda n: rr[n]["terms"].get(k, float("-inf")))
            if v > rr[lead]["terms"].get(k, 0.0) + 1e-9 and res["score"] > rr[top_ref]["score"]:
                flags.append((f"term '{k}' is above every valid reference",
                              f"{fmt(v)} against {fmt(rr[lead]['terms'].get(k, 0.0))} for '{lead}'. A real "
                              "gain, or a gap in how this term is modelled: ask how the result earns it."))
                asks.append(f"The result beats every known design on '{k}'. Does the result show a real "
                            "reason for that?")
        if hasattr(mod, "evaluate_fine"):
            fine = normalise(mod.evaluate_fine(best["genome"]))
            drops = {n: rr[n]["score"] - normalise(mod.evaluate_fine(g))["score"]
                     for n, g in refs.items() if n in sane}
            drop = res["score"] - fine["score"]
            flips = [k for k, v in fine["checks"].items() if res["checks"].get(k) != v]
            notes.append(f"finer model: the result goes from {fmt(res['score'])} to {fmt(fine['score'])} "
                         f"({-drop:+.4g}); the references change by "
                         + ", ".join(f"{n} {-d:+.4g}" for n, d in drops.items()))
            if flips or (drops and drop > max(drops.values()) + 1e-9):
                flags.append(("the result loses more under the finer model than any reference does"
                              if not flips else f"the finer model changes the checklist: {', '.join(flips)}",
                              "The search is leaning on the cheap model's coarseness. Fix the cheap "
                              "model or search with --fine before a long run."))
    elif not refining:
        flags.append(("no reference designs", "nothing known to compare the result or a rule change against"))

    # parked on a limit
    values = {**res["terms"], **res.get("measures", {})}
    for r in getattr(mod, "RULES", []):
        if r.get("limit") is not None and r.get("measure") in values:
            v, lim = values[r["measure"]], float(r["limit"])
            if abs(v - lim) <= 0.02 * max(abs(lim), 1e-9):
                flags.append((f"the result sits on the limit of '{r['name']}'",
                              f"'{r['measure']}' is {fmt(v)} and the limit is {fmt(lim)}. A search parks on "
                              "any edge the model has; rescore finer and keep a margin."))

    # moves that never help
    for op, (n, w) in sorted(state["moves"].items()):
        if n >= 200 and w == 0:
            flags.append((f"move '{op}' never beat its parent in {n} tries",
                          "it is wasted effort, or it is built wrongly"))

    # timing: how early the arrangement settles, and what the tail bought
    if len(trace) > 1 and trace[-1]["score"] > trace[0]["score"]:
        goal = trace[0]["score"] + 0.9 * (trace[-1]["score"] - trace[0]["score"])
        e = next(e for e in trace if e["score"] >= goal)
        notes.append(f"settling: 90% of the gain was in by generation {e['gen']} ({e['t']:.0f}s) of "
                     f"{state['gen']} ({state['elapsed']:.0f}s). Test runs need to be about that long; "
                     "check the filmstrip to see when the arrangement stopped changing in kind.")
    g, t = state.get("last_gain", (0, 0.0))
    if state["gen"] and state["elapsed"] - t > 0.5 * state["elapsed"]:
        notes.append(f"last gain at generation {g} ({t:.0f}s): the rest of the run bought nothing")

    if hasattr(mod, "review") and not refining:
        notes += [f"from the problem file: {line}" for line in mod.review(best["genome"], res)]

    asks.insert(0, "Does the best result look right to you? Say what looks wrong in your own words.")
    asks.insert(1, "Could it be built, carried out or used exactly as it stands?")
    if valid(res) and not refining:
        asks.append("It passes every check. Is it tidy enough to use, or should a refinement pass clean it?")
    return flags, notes, asks[:4]


def write_review(mod, state, out, stage, text, refining=False):
    flags, notes, asks = flags_of(mod, state, refining)
    lines = [f"# Review packet: {stage}, {out.name}", "",
             "For the user. All figures are model numbers, not measurements.", "",
             "## Result", ""] + [f"- {line}" for line in text.split("\n")] + ["",
             "## Pictures", "",
             "Open each one and check its labels against the numbers above before showing it.", ""]
    lines += [f"- {p.name}" for p in sorted(out.glob("*.png"))] or [
        "- none: the problem file has no draw(), so the result is shown by the numbers above and the notes below"]
    lines += ["", "## Flags", "", "Found without being asked. Show every one, with its evidence.", ""]
    lines += [f"{i}. {title}. {why}" for i, (title, why) in enumerate(flags, 1)] or ["None raised by the driver. Look at the result all the same."]
    lines += ["", "## Notes", ""] + [f"- {n}" for n in notes]
    lines += ["", "## Questions for the user", ""] + [f"{i}. {q}" for i, q in enumerate(asks, 1)]
    lines += ["", rules_sheet(mod, "the rules this result was made under").replace("# Rules sheet", "## Rules in force")]
    (out / "review.md").write_text("\n".join(lines) + "\n")
    return flags


# ------------------------------------------------------------ commands

def cmd_probe(args):
    mod = load_problem(args.problem)
    laws = Laws(args.seed)
    problems = []
    print("defines: " + ", ".join(n for n in (
        "STARTS", "random_genome", "mutate", "crossover", "evaluate", "evaluate_fine", "draw",
        "REFERENCES", "GOAL", "RULES", "ASSUMPTIONS", "review", "refine_start", "refine_express",
        "refine_mutate", "refine_score", "REFINE_KEEP") if hasattr(mod, n)))
    _init_worker(str(Path(args.problem).resolve()), False, None)
    for name, make in starts_of(mod).items():
        gs = [make(laws) for _ in range(20)]
        pickle.loads(pickle.dumps(gs[0]))
        t = time.time()
        rs = [_evaluate(g) for g in gs]
        dt = (time.time() - t) / len(gs)
        if len({key_of(g) for g in gs}) < 15:
            problems.append(f"start '{name}' makes the same genome again and again")
        errs = [r["error"] for r in rs if "error" in r]
        if errs:
            problems.append(f"start '{name}': evaluate raised: {errs[0]}")
        if _evaluate(gs[0]) != rs[0]:
            problems.append(f"start '{name}': evaluate gave two answers for one genome")
        oks = [r for r in rs if r["ok"]]
        if len({r["score"] for r in oks}) <= 1:
            problems.append(f"start '{name}': every start scores the same, so the search "
                            "has no slope to climb from here")
        for k in (oks[0]["terms"] if oks else {}):
            vals = [r["terms"].get(k, 0.0) for r in oks]
            if any(not math.isfinite(v) for v in vals):
                problems.append(f"start '{name}': term '{k}' is not a finite number on some starts")
            elif len(set(vals)) == 1 and len(oks) > 1:
                print(f"  note: term '{k}' is {fmt(vals[0])} on every '{name}' start. If it never "
                      "varies, it steers nothing: a cap, a threshold or a worst-case-only measure.")
        before = [key_of(g) for g in gs]
        kids = [mod.mutate(g, laws) for g in gs]
        if [key_of(g) for g in gs] != before:
            problems.append("mutate changed its input in place; it must return a changed copy")
        same = sum(key_of(k) == b for k, b in zip(kids, before))
        if same > 10:
            problems.append(f"mutate returned an unchanged genome {same} times in 20")
        print(f"start '{name}': 20 made, {len(oks)} inside hard rules, {sum(valid(r) for r in rs)} valid, "
              f"scores {fmt(min((r['score'] for r in oks), default=float('nan')))} to "
              f"{fmt(max((r['score'] for r in oks), default=float('nan')))}, "
              f"{dt * 1000:.1f} ms per evaluate")
        cores = os.cpu_count() or 1
        print(f"  about {int(60 / max(dt, 1e-6) * cores):,} evaluations per minute on {cores} cores")
        if hasattr(mod, "crossover"):
            mod.crossover(gs[0], gs[1], laws)
    if hasattr(mod, "draw"):
        out = Path(args.out or ".")
        out.mkdir(parents=True, exist_ok=True)
        g = next(iter(starts_of(mod).values()))(laws)
        mod.draw(g, str(out / "probe_start.png"))
        print(f"picture of one start: {out / 'probe_start.png'} (look at it)")
    elif hasattr(mod, "review"):
        print("no draw(): results are shown through their numbers and review() lines")
    else:
        problems.append("no draw() and no review(): the user has nothing to judge a result by "
                        "beyond the score")
    problems += rules_problems(mod, _evaluate(next(iter(starts_of(mod).values()))(laws)))
    if not hasattr(mod, "REFERENCES"):
        print("note: no REFERENCES. With none, a rule change cannot be checked against known designs.")
    for p in problems:
        print("PROBLEM: " + p)
    print("probe: " + ("ok" if not problems else f"{len(problems)} problems"))
    return 1 if problems else 0


def cmd_run(args):
    mod = load_problem(args.problem)
    out = Path(args.out)
    seeds = seeds_from(args.seed_from, args.seed_top) if args.seed_from else []
    evaluate = Evaluator(Path(args.problem).resolve(), args.workers, fine=args.fine)
    try:
        state = search(mod, args, out, evaluate, seeds)
    finally:
        evaluate.close()
    print()
    print(summary(state, mod, out))
    if args.refine:
        print(f"\nsecond pass: refining the best for {args.refine:g} minutes")
        args.minutes, args.gens = args.refine, None
        refine_pass(mod, args, state["pop"][0]["genome"], out / "refined")
    return 0


def cmd_sprints(args):
    mod = load_problem(args.problem)
    out = Path(args.out)
    evaluate = Evaluator(Path(args.problem).resolve(), args.workers, fine=args.fine)
    rows = []
    try:
        for i in range(args.n):
            sub = argparse.Namespace(**vars(args))
            sub.seed = args.seed + i
            state = search(mod, sub, out / f"s{i:02d}", evaluate, quiet=True)
            summary(state, mod, out / f"s{i:02d}", "sprint")
            best = state["pop"][0]
            rows.append((best["res"]["score"], i, state, best))
            print(f"sprint {i:02d} seed {sub.seed}: best {fmt(best['res']['score'])} "
                  f"{'valid' if valid(best['res']) else 'fails ' + ','.join(failed_checks(best['res']))} "
                  f"gens {state['gen']} | {terms_text(best['res'])}", flush=True)
    finally:
        evaluate.close()
    rows.sort(key=lambda r: -r[0])
    items = [(f"s{i:02d} score {fmt(s)}\n{'valid' if valid(b['res']) else 'not valid'}", b["genome"])
             for s, i, _, b in rows]
    p = sheet(mod, items, out / "sprints.png")
    ok = sum(valid(b["res"]) for _, _, _, b in rows)
    packet = [f"# Review packet: sprints, {out.name}", "",
              "For the user. All figures are model numbers, not measurements.", "",
              f"{args.n} sprints from different seeds; {ok} winners pass every check."
              + (" Picture of every winner: sprints.png. Open it before showing it." if p else ""), ""]
    packet += [f"- s{i:02d}: score {fmt(sc)}, "
               f"{'valid' if valid(b['res']) else 'fails ' + ', '.join(failed_checks(b['res']))}; "
               f"{terms_text(b['res'])}. Its own packet: s{i:02d}/review.md" for sc, i, _, b in rows]
    packet += ["", "## Questions for the user", "",
               "1. Did the winners find the same arrangement or different ones? Which would you keep?",
               "2. Does any winner show something nobody asked for?",
               "3. Go for a long run from these, or change a rule first?", ""]
    (out / "review.md").write_text("\n".join(packet))
    scores = [r[0] for r in rows]
    print(f"\n{args.n} sprints: best {fmt(scores[0])}, worst {fmt(scores[-1])}. "
          f"If the winners agree the answer is robust; if they differ the problem has several.")
    if p:
        print(f"picture of every winner: {p}")
    print(f"review packet: {out / 'review.md'}")
    print(f"next: run PROBLEM --seed-from {out} --minutes N -o LONG")
    return 0


def cmd_refs(args):
    mod = load_problem(args.problem)
    refs = getattr(mod, "REFERENCES", None)
    if not refs:
        sys.exit("error: the problem file defines no REFERENCES")
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    _init_worker(str(Path(args.problem).resolve()), False, None)
    now = {name: _evaluate(g) for name, g in refs.items()}
    hist = out / "refs.jsonl"
    prev = json.loads(hist.read_text().splitlines()[-1])["refs"] if hist.exists() else None
    order = sorted(now, key=lambda n: (now[n]["ok"], now[n]["score"]), reverse=True)
    for n in order:
        r = now[n]
        was = ""
        if prev and n in prev:
            d = r["score"] - prev[n]["score"]
            flips = [k for k, v in r["checks"].items() if prev[n]["checks"].get(k) != v]
            was = f" (was {fmt(prev[n]['score'])}, change {d:+.4g}" + \
                  (f", checklist changed: {','.join(flips)}" if flips else "") + ")"
        print(f"{n}: score {fmt(r['score'])}{was} "
              f"{'valid' if valid(r) else 'fails ' + ','.join(failed_checks(r))} | {terms_text(r)}")
    if prev:
        old = sorted((n for n in prev if n in now),
                     key=lambda n: (prev[n]["ok"], prev[n]["score"]), reverse=True)
        new = [n for n in order if n in prev]
        print("ranking unchanged" if old == new else
              f"RANKING CHANGED: was {' > '.join(old)}, now {' > '.join(new)}")
    with open(hist, "a") as f:
        f.write(json.dumps({"time": time.strftime("%Y-%m-%d %H:%M:%S"), "note": args.note,
                            "refs": now}) + "\n")
    p = sheet(mod, [(f"{n}\nscore {fmt(now[n]['score'])}", refs[n]) for n in order], out / "refs.png")
    if p:
        print(f"picture: {p}")
    return 0


def cmd_rescore(args):
    """The best of every run given, and the references, under both models."""
    mod = load_problem(args.problem)
    if not hasattr(mod, "evaluate_fine"):
        sys.exit("error: the problem file defines no evaluate_fine")
    items, seen = [], set()
    for p in args.runs:
        p = Path(p)
        files = [p / "checkpoint.pkl"] if (p / "checkpoint.pkl").exists() else sorted(p.rglob("checkpoint.pkl"))
        if not files:
            sys.exit(f"error: no checkpoint.pkl under {p}")
        for f in files:
            pop = pickle.loads(f.read_bytes())["pop"]
            for m in pop[:args.top]:
                if key_of(m["genome"]) not in seen:
                    seen.add(key_of(m["genome"]))
                    items.append((f.parent.name + ("" if args.top == 1 else f" #{pop.index(m) + 1}"),
                                  m["genome"]))
    items += [(f"ref {n}", g) for n, g in getattr(mod, "REFERENCES", {}).items()]
    path = str(Path(args.problem).resolve())
    _init_worker(path, False, None)
    cheap = [_evaluate(g) for _, g in items]
    _init_worker(path, True, None)
    fine = [_evaluate(g) for _, g in items]
    by = lambda rs: sorted(range(len(items)), key=lambda i: (rs[i]["ok"], rs[i]["score"]), reverse=True)
    c_place = {i: n for n, i in enumerate(by(cheap))}
    f_place = {i: n for n, i in enumerate(by(fine))}
    moved = 0
    for i in by(cheap):
        flips = [k for k, v in fine[i]["checks"].items() if cheap[i]["checks"].get(k) != v]
        moved += c_place[i] != f_place[i]
        print(f"{items[i][0]}: cheap #{c_place[i] + 1} score {fmt(cheap[i]['score'])} -> "
              f"fine #{f_place[i] + 1} score {fmt(fine[i]['score'])} "
              f"({fine[i]['score'] - cheap[i]['score']:+.4g})"
              + (f" CHECKLIST CHANGED: {','.join(flips)}" if flips else ""))
    print(f"{moved} of {len(items)} changed place under the finer evaluation. A searched design "
          "that falls further than the references do was leaning on the cheap model.")
    return 0


def refine_pass(mod, args, genome, out):
    """The second pass: start from one rough result and clean it. Scored
    against that input, under the rules in refine_rules()."""
    path = Path(args.problem).resolve()
    _init_worker(str(path), args.fine, None)
    base = _evaluate(genome)
    express = getattr(mod, "refine_express", lambda g: g)
    start = mod.refine_start(genome) if hasattr(mod, "refine_start") else genome
    if hasattr(mod, "refine_start") and not (hasattr(mod, "refine_mutate") and hasattr(mod, "refine_express")):
        sys.exit("error: refine_start needs refine_mutate and refine_express beside it")
    rough = {k: getattr(mod, k, None) for k in ("mutate", "STARTS", "draw")}
    mod.mutate = getattr(mod, "refine_mutate", mod.mutate)
    mod.STARTS = {"input": lambda laws: start}  # no fresh starts in this pass
    if rough["draw"]:
        mod.draw = lambda g, p: rough["draw"](express(g), p)
    sub = argparse.Namespace(**vars(args))
    sub.wild, sub.resume = 0.0, False
    if hasattr(mod, "refine_start"):
        sub.cross = 0.0  # crossover belongs to the rough description
    evaluate = Evaluator(path, args.workers, fine=args.fine, base=base)
    try:
        state = search(mod, sub, out, evaluate, seeds=[("input", start)], base=base)
    finally:
        evaluate.close()
    best = state["pop"][0]
    res = best["res"]
    print()
    print(summary(state, mod, out, "refinement pass", refining=True))
    first = state["gen0"][0] if state["gen0"] else None
    if first and not first["ok"]:
        print("note: the input, once turned into the refinement description, already broke a "
              "floor or lost a check; the pass had to climb back before it could improve")
    print("against the input (a loss here is the price of tidiness; say it to the user):")
    if "rough" in res:
        print(f"  the rough search's score: {fmt(base['score'])} -> {fmt(res['rough'])} "
              f"({res['rough'] - base['score']:+.4g}). The pass's own score, {fmt(res['score'])}, adds "
              "its tidiness reward and loss charges and is not comparable with a rough score.")
    now, was = {**res["terms"], **res["measures"]}, {**base["terms"], **base["measures"]}
    for k in sorted(set(now) | set(was)):
        a, b = was.get(k, 0.0), now.get(k, 0.0)
        print(f"  {k}: {fmt(a)} -> {fmt(b)} ({b - a:+.4g})"
              + (" kept" if k in getattr(mod, "REFINE_KEEP", []) else ""))
    for k, v in base["checks"].items():
        if res["checks"].get(k) != v:
            print(f"  check '{k}': {'pass' if v else 'FAIL'} -> {'pass' if res['checks'].get(k) else 'FAIL'}")
    (out / "refined_genome.pkl").write_bytes(pickle.dumps(express(best["genome"])))
    for k, v in rough.items():
        if v is not None:
            setattr(mod, k, v)
        elif hasattr(mod, k):
            delattr(mod, k)
    if sheet(mod, [("input", genome), ("refined", express(best["genome"]))], out / "before_after.png"):
        print(f"picture: {out / 'before_after.png'}")
    return state


def cmd_refine(args):
    mod = load_problem(args.problem)
    state0 = pickle.loads((Path(args.run) / "checkpoint.pkl").read_bytes())
    refine_pass(mod, args, state0["pop"][0]["genome"], Path(args.out))
    return 0


def cmd_show(args):
    out = Path(args.run)
    state = pickle.loads((out / "checkpoint.pkl").read_bytes())
    print(summary(state))
    for line in state["gen0"]:
        print("gen0 " + json.dumps(line))
    return 0


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = ap.add_subparsers(dest="cmd", required=True)

    def common(p, search_flags=True):
        p.add_argument("problem")
        p.add_argument("--seed", type=int, default=1)
        if search_flags:
            p.add_argument("--minutes", type=float, default=None, help="wall-clock budget")
            p.add_argument("--gens", type=int, default=None, help="stop after N generations "
                           "(repeatable to the bit, unlike --minutes)")
            p.add_argument("--pop", type=int, default=64)
            p.add_argument("--children", type=int, default=None, help="per generation, default --pop")
            p.add_argument("--cross", type=float, default=0.3, help="share of children crossed")
            p.add_argument("--wild", type=float, default=0.05, help="share of children that are fresh starts")
            p.add_argument("--rut", type=int, default=30, help="length of the stall ladder in "
                           "generations without a gain: long jumps from a third, a sprinkle at "
                           "two thirds, the stall rule at the end, then it repeats")
            p.add_argument("--gain", type=float, default=0.0, help="how much the best must rise "
                           "over its value at the last gain to count as a gain")
            p.add_argument("--on-stall", choices=["repeat", "stop", "restart"], default="repeat",
                           help="the stall rule: repeat the ladder, stop the run, or restart "
                           "the population around the best")
            p.add_argument("--no-breakers", action="store_true", help="control run: no stall breakers")
            p.add_argument("--workers", type=int, default=os.cpu_count() or 1)
            p.add_argument("--save-every", type=float, default=30.0, help="seconds between checkpoints")
            p.add_argument("--resume", action="store_true")
            p.add_argument("--fine", action="store_true", help="score with evaluate_fine")

    p = sub.add_parser("probe"); common(p, False); p.add_argument("-o", "--out")
    p = sub.add_parser("run"); common(p); p.add_argument("-o", "--out", required=True)
    p.add_argument("--seed-from", nargs="+"); p.add_argument("--seed-top", type=int, default=3)
    p.add_argument("--refine", type=float, default=None, metavar="MINUTES",
                   help="two passes: after the rough search, refine its best into DIR/refined")
    p = sub.add_parser("sprints"); common(p); p.add_argument("-o", "--out", required=True)
    p.add_argument("--n", type=int, default=10)
    p = sub.add_parser("refs"); common(p, False); p.add_argument("-o", "--out", required=True)
    p.add_argument("--note", default="")
    p = sub.add_parser("rescore"); common(p, False); p.add_argument("runs", nargs="+")
    p.add_argument("--top", type=int, default=1, help="how many of each run's best to rescore")
    p = sub.add_parser("refine"); common(p); p.add_argument("run")
    p.add_argument("-o", "--out", required=True)
    p = sub.add_parser("rules"); common(p, False); p.add_argument("-o", "--out", required=True)
    p.add_argument("--note", default="")
    p = sub.add_parser("show"); p.add_argument("run")

    args = ap.parse_args()
    if getattr(args, "minutes", None) is None and getattr(args, "gens", None) is None \
            and args.cmd in ("run", "sprints", "refine"):
        args.minutes = 1.0
    sys.exit({"probe": cmd_probe, "run": cmd_run, "sprints": cmd_sprints, "refs": cmd_refs,
              "rescore": cmd_rescore, "refine": cmd_refine, "show": cmd_show, "rules": cmd_rules}[args.cmd](args))


if __name__ == "__main__":
    main()
