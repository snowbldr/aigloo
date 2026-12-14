"""Toy problem for evolve.py: paths for a small park.

A square lawn has five gates on its edge and a pond. Lay paving tiles so
people can walk between every pair of gates without long detours, and keep as
much lawn as possible. Nothing says what the network should look like.

  smallest unit   one tile on a 24 x 24 grid
  hard limits     no tile on the pond, a tile at every gate (both built into
                  the genome, so no candidate can break them)
  rewards         gates linked, short walks, lawn kept
  checklist       every gate linked, one piece, no dead ends
  cheap model     walking in four directions, distance counted in steps
  finer model     walking in eight directions, true distance

Try it:
  uv run evolve.py probe example/paths.py -o out
  uv run evolve.py refs example/paths.py -o out/refs
  uv run evolve.py run example/paths.py --minutes 1 -o out/run1
"""
import heapq
import math
from collections import deque

N = 24
GATES = [(0, 5), (0, 19), (11, 23), (23, 14), (17, 0)]  # (row, column)
POND = {(r, c) for r in range(N) for c in range(N)
        if ((r - 15.5) / 4.2) ** 2 + ((c - 8.5) / 3.2) ** 2 <= 1.0}
FREE = [(r, c) for r in range(N) for c in range(N) if (r, c) not in POND]
PAIRS = [(i, j) for i in range(len(GATES)) for j in range(i + 1, len(GATES))]
STEPS4 = ((1, 0), (-1, 0), (0, 1), (0, -1))
STEPS8 = STEPS4 + ((1, 1), (1, -1), (-1, 1), (-1, -1))

W_LINK, W_DIRECT, W_LAWN = 60.0, 40.0, 0.12

# ------------------------------------------------------------ rules sheet
# The driver prints this for the user and checks it against evaluate().

GOAL = ("Paths that let people walk between every pair of gates without long detours, "
        "while keeping as much lawn as possible.")
FREEDOM = "put a tile on any cell that is not pond, in any arrangement; no shape is asked for"
RULES = [
    {"name": "no tile on the pond", "kind": "hard", "fact": "Paving cannot be laid on water.",
     "value": "built into the genome", "basis": "fact"},
    {"name": "a tile at every gate", "kind": "hard", "fact": "A gate opens onto paving.",
     "value": "built into the genome", "basis": "fact"},
    {"name": "links", "kind": "reward", "fact": "People must be able to get from each gate to each other gate.",
     "value": f"{W_LINK:g} points times the share of gate pairs linked", "basis": "weight chosen, not measured"},
    {"name": "direct", "kind": "reward", "fact": "A walk close to the straight line is a good walk.",
     "value": f"{W_DIRECT:g} points times the mean of straight distance over walked distance",
     "basis": "weight chosen; the cheap model counts steps in four directions"},
    {"name": "lawn", "kind": "reward", "fact": "Every tile not laid is lawn kept and money saved.",
     "value": f"{W_LAWN:g} points per cell left as lawn", "basis": "weight chosen, not a real price"},
    {"name": "every gate linked", "kind": "check", "fact": "No gate may be cut off.",
     "value": "all ten pairs linked", "basis": "fact"},
    {"name": "one piece", "kind": "check", "fact": "A tile nobody can reach is wasted.",
     "value": "every tile reachable from a gate", "basis": "fact"},
    {"name": "no dead ends", "kind": "check", "fact": "A path that leads nowhere confuses people.",
     "value": "no tile with fewer than two tiled neighbours, gates apart", "basis": "preference of the park's owner"},
    {"name": "tiles", "kind": "measure", "fact": "How much paving the design uses.",
     "value": "count", "basis": "counted"},
    {"name": "longest detour", "kind": "measure", "fact": "The worst walk between two gates, as a multiple of the straight line.",
     "value": "ratio", "basis": "model"},
]
ASSUMPTIONS = ["the paths meet at a hub in the middle", "the paths are straight", "the network is a tree with no loops"]


# ------------------------------------------------------------ genome
# A genome is N*N bytes, 1 where a tile lies. Every genome passes through
# legal(), which is where the hard limits live.

def legal(cells):
    for r, c in POND:
        cells[r * N + c] = 0
    for r, c in GATES:
        cells[r * N + c] = 1
    return bytes(cells)


def tiles_of(genome):
    return {(i // N, i % N) for i, v in enumerate(genome) if v}


def noise(laws, density):
    return legal(bytearray(1 if laws.chance(density) else 0 for _ in range(N * N)))


def start_sparse(laws):
    return noise(laws, min(0.5, laws.lognormal(0.2, 0.4)))


def start_dense(laws):
    return noise(laws, min(0.9, max(0.5, laws.normal(0.66, 0.08))))


STARTS = {"noise_sparse": start_sparse, "noise_dense": start_dense}


# ------------------------------------------------------------ moves

def dead_ends(tiles):
    """Tiles with at most one tiled neighbour that are not gates."""
    gates = set(GATES)
    return [t for t in tiles if t not in gates and
            sum((t[0] + dr, t[1] + dc) in tiles for dr, dc in STEPS4) <= 1]


def edge_cell(tiles, laws):
    """A cell next to the existing paving: most useful changes happen there."""
    r, c = laws.pick(sorted(tiles))
    dr, dc = laws.pick(STEPS4)
    return min(N - 1, max(0, r + dr)), min(N - 1, max(0, c + dc))


def prune(cells, tiles, laws, limit):
    """Take up a dead end, tile by tile, back to the junction it hangs from."""
    ends = dead_ends(tiles)
    if not ends:
        return False
    t = laws.pick(ends)
    gates = set(GATES)
    for _ in range(limit):
        cells[t[0] * N + t[1]] = 0
        tiles.discard(t)
        nxt = [(t[0] + dr, t[1] + dc) for dr, dc in STEPS4 if (t[0] + dr, t[1] + dc) in tiles]
        if len(nxt) != 1 or nxt[0] in gates:
            break
        if sum((nxt[0][0] + dr, nxt[0][1] + dc) in tiles for dr, dc in STEPS4) > 1:
            break
        t = nxt[0]
    return True


def mutate(genome, laws):
    cells = bytearray(genome)
    tiles = tiles_of(genome)
    move = laws.pick(["dot", "dot", "dot", "patch", "line", "prune", "prune"])
    if move == "prune" and not prune(cells, tiles, laws, laws.count(3, cap=N)):
        move = "dot"
    if move == "dot":
        for _ in range(laws.count(1, cap=30)):
            r, c = edge_cell(tiles, laws) if laws.chance(0.7) else laws.pick(FREE)
            cells[r * N + c] ^= 1
    elif move == "patch":
        size = laws.count(2, cap=10)
        r0, c0 = laws.pick(FREE)
        value = 1 if laws.chance(0.4) else 0
        for r in range(r0, min(N, r0 + size)):
            for c in range(c0, min(N, c0 + size)):
                cells[r * N + c] = value
    elif move == "line":
        r, c = edge_cell(tiles, laws)
        dr, dc = laws.pick(STEPS4)
        value = 1 if laws.chance(0.6) else 0
        for _ in range(laws.count(4, cap=N)):
            if not (0 <= r < N and 0 <= c < N):
                break
            cells[r * N + c] = value
            r, c = r + dr, c + dc
    laws.move = move
    return legal(cells)


def crossover(a, b, laws):
    """Carry a rectangle of b into a."""
    cells = bytearray(a)
    h, w = laws.count(8, cap=N), laws.count(8, cap=N)
    r0, c0 = laws.randint(0, N - 1), laws.randint(0, N - 1)
    for r in range(r0, min(N, r0 + h)):
        cells[r * N + c0:r * N + min(N, c0 + w)] = b[r * N + c0:r * N + min(N, c0 + w)]
    return legal(cells)


# ------------------------------------------------------------ score

def walk4(tiles, start):
    """Steps from one gate to every tile it can reach, four directions."""
    dist = {start: 0}
    queue = deque([start])
    while queue:
        r, c = queue.popleft()
        for dr, dc in STEPS4:
            t = (r + dr, c + dc)
            if t in tiles and t not in dist:
                dist[t] = dist[(r, c)] + 1
                queue.append(t)
    return dist


def walk8(tiles, start):
    """True walking distance: diagonal steps allowed, at their real length."""
    dist = {start: 0.0}
    heap = [(0.0, start)]
    while heap:
        d, (r, c) = heapq.heappop(heap)
        if d > dist[(r, c)]:
            continue
        for dr, dc in STEPS8:
            t = (r + dr, c + dc)
            nd = d + (1.4142135623730951 if dr and dc else 1.0)
            if t in tiles and nd < dist.get(t, math.inf):
                dist[t] = nd
                heapq.heappush(heap, (nd, t))
    return dist


def score(genome, fine):
    tiles = tiles_of(genome)
    reach = [(walk8 if fine else walk4)(tiles, g) for g in GATES]
    linked, direct = 0, 0.0
    for i, j in PAIRS:
        a, b = GATES[i], GATES[j]
        if b in reach[i]:
            linked += 1
            crow = math.dist(a, b) if fine else abs(a[0] - b[0]) + abs(a[1] - b[1])
            direct += crow / reach[i][b]
    terms = {"links": W_LINK * linked / len(PAIRS),
             "direct": W_DIRECT * direct / len(PAIRS),
             "lawn": W_LAWN * (len(FREE) - len(tiles))}
    worst = max((reach[i][GATES[j]] / (math.dist(GATES[i], GATES[j]) if fine else
                                        abs(GATES[i][0] - GATES[j][0]) + abs(GATES[i][1] - GATES[j][1]))
                 for i, j in PAIRS if GATES[j] in reach[i]), default=0.0)
    walked = set().union(*reach)
    checks = {"every gate linked": linked == len(PAIRS),
              "one piece": tiles <= walked,
              "no dead ends": not dead_ends(tiles)}
    return {"score": sum(terms.values()), "terms": terms, "checks": checks,
            "measures": {"tiles": len(tiles), "longest detour": worst}}


def review(genome, result):
    """Plain sentences for the review packet: what a person would see in the picture."""
    tiles = tiles_of(genome)
    loose = len(tiles) - len(set().union(*[walk4(tiles, g) for g in GATES]))
    fat = sum(all((r + a, c + b) in tiles for a in (0, 1) for b in (0, 1)) for r, c in tiles)
    return [f"{len(dead_ends(tiles))} dead ends (orange in the picture), {loose} loose tiles (magenta)",
            f"{fat} places where the path is two tiles wide; ask whether that is wanted",
            f"the network has {len(runs_of(genome))} straight runs; many short runs means a ragged path"]


def evaluate(genome):
    return score(genome, fine=False)


def evaluate_fine(genome):
    return score(genome, fine=True)


# ------------------------------------------------------------ refinement
# The second pass works on another description of the same design: straight
# runs of tiles fitted to what the search formed. Moving a whole run is one
# step here and many steps tile by tile. Tidying is a preference, so it lives
# in this pass and not in the search's score.

REFINE_KEEP = ["links"]  # the hard floor: refinement may never unlink a gate pair


def runs_of(genome):
    """Tiles as straight runs (row, column, down, across, length): rows first,
    then columns for what the rows left as single tiles."""
    tiles = tiles_of(genome)
    runs, used = [], set()
    for dr, dc in ((0, 1), (1, 0)):
        for r, c in sorted(tiles):
            if (r, c) in used or (r - dr, c - dc) in tiles - used:
                continue
            n = 1
            while (r + n * dr, c + n * dc) in tiles - used:
                n += 1
            if n > 1 or dr:
                runs.append((r, c, dr, dc, n))
                used |= {(r + i * dr, c + i * dc) for i in range(n)}
    return tuple(runs)


refine_start = runs_of


def refine_express(runs):
    cells = bytearray(N * N)
    for r, c, dr, dc, n in runs:
        for i in range(n):
            if 0 <= r + i * dr < N and 0 <= c + i * dc < N:
                cells[(r + i * dr) * N + c + i * dc] = 1
    return legal(cells)


def refine_mutate(runs, laws):
    runs = list(runs)
    i = laws.randint(0, len(runs) - 1)
    r, c, dr, dc, n = runs[i]
    move = laws.pick(["shift", "stretch", "stretch", "drop"])
    if move == "drop" and len(runs) > 1:
        del runs[i]
    elif move == "shift":  # sideways by one
        side = laws.pick((-1, 1))
        runs[i] = (r + side * dc, c + side * dr, dr, dc, n)
    else:  # longer or shorter at one end
        d = laws.pick((-1, 1)) * laws.count(1, cap=6)
        if laws.chance(0.5):
            r, c = r - d * dr, c - d * dc
        runs[i] = (r, c, dr, dc, max(1, n + d))
        move = "stretch"
    laws.move = move
    return tuple(runs)


def refine_score(runs, result, base):
    """The search's score, a modest reward for tidiness (few, long, straight
    runs and no dead ends), and every term that fell below the input's
    charged a second time."""
    tiles = tiles_of(refine_express(runs))
    tidy = -0.4 * len(runs_of(refine_express(runs))) - 2.0 * len(dead_ends(tiles))
    lost = sum(max(0.0, base["terms"][k] - v) for k, v in result["terms"].items())
    return result["score"] + tidy - lost


# ------------------------------------------------------------ references
# Designs a person would draw. They are yardsticks, never starts.

def trace(points):
    """Tiles along straight runs between the given corner points."""
    cells = bytearray(N * N)
    for (r, c), (r1, c1) in zip(points, points[1:]):
        while (r, c) != (r1, c1):
            cells[r * N + c] = 1
            r += (r1 > r) - (r1 < r) if c == c1 else 0
            c += (c1 > c) - (c1 < c) if c != c1 else 0
        cells[r * N + c] = 1
    return cells


def union(*layers):
    return legal(bytearray(max(vs) for vs in zip(*layers)))


HUB = (8, 14)
REFERENCES = {
    "hub": union(*[trace([g, (g[0], HUB[1]), HUB]) for g in GATES[:4]],
                 trace([GATES[4], (17, 3), (8, 3), HUB])),
    "ring": union(trace([(0, 0), (0, N - 1), (N - 1, N - 1), (N - 1, 0), (0, 0)])),
    "spine": union(trace([(0, 5), (0, 19)]), trace([(0, 14), (23, 14)]),
                   trace([(11, 14), (11, 23)]), trace([(17, 0), (17, 3), (5, 3), (5, 5), (0, 5)])),
    "everything": legal(bytearray([1]) * (N * N)),
    "gates only": legal(bytearray(N * N)),
}


# ------------------------------------------------------------ picture

def draw(genome, path):
    from PIL import Image, ImageDraw
    s = 14
    tiles = tiles_of(genome)
    ends = set(dead_ends(tiles))
    walked = set(walk4(tiles, GATES[0]))
    im = Image.new("RGB", (N * s + 1, N * s + 1), (120, 170, 90))
    d = ImageDraw.Draw(im)
    for r in range(N):
        for c in range(N):
            box = (c * s, r * s, c * s + s, r * s + s)
            if (r, c) in POND:
                d.rectangle(box, fill=(70, 130, 200))
            elif (r, c) in tiles:
                # what fails a check is drawn loud: dead ends orange, loose tiles magenta
                colour = (255, 140, 0) if (r, c) in ends else \
                    (225, 215, 190) if (r, c) in walked else (230, 0, 200)
                d.rectangle(box, fill=colour, outline=(150, 140, 120))
    for r, c in GATES:
        d.ellipse((c * s + 2, r * s + 2, c * s + s - 2, r * s + s - 2), fill=(200, 30, 30))
    im.save(path)
