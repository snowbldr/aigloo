# Measuring

A number is checked before it is trusted. This file is how to get numbers
worth reading, and the traps that made numbers lie in real work.

## The harness

- Port the real measurement. Use the same workload, warmup, settings and
  formula as the benchmark or production figure the user cares about.
  For a browser benchmark that meant: the same init and warmup steps, the
  same CPU throttling per operation, the same trace categories, a forced
  garbage collection, and the same rule for turning a trace into a
  duration. Then check one local number against the official one (31.2
  against 31.3 ms) before trusting the rest.
- Get the real standings from the source data, not a screenshot: parse
  the published results, recompute the score with its real weights, and
  check it against the rendered table. Model the score: know which tests
  count and how much, and rank work by what it would earn. One benchmark
  scored compressed JSON as throughput times the square of the size ratio,
  so smaller responses counted far more than they seemed to.
- Measure what is really shipped. The local bundle and the official build
  differed by 1.9 KB because the official entry imported the package
  index. Build the way the consumer builds.
- Build right before each run, from the tree under test, and prove the
  build holds the change (search it for a string unique to the change).
- Commit the harness and the profiler with the project, so the next round
  starts from them.

## Against a floor

- Run the simplest possible implementation in the same session (vanilla
  DOM code, the raw engine, a bare loop) and report your result as a ratio
  to it. Absolute numbers drift with machine load; the ratio holds.
- Compare with direct competitors on the same engine using the same
  scripts. Two frameworks on the same server engine differed by two times:
  the engine is a ceiling, not an explanation.
- Measure each low-level pattern alone against the floor ("the floor plus
  exactly our DOM operations") to see which part of your cost is
  avoidable.

## Splitting the time

- Browser: split script time from paint and layout. Paint was 80 to 90% of
  each operation and the same for everyone; totals of 24.8 against 20.6 ms
  hid a script gap of 5.8 against 1.8. Report both.
- Server: profile under load and see how much is your code, the engine and
  the kernel. When your code was 15% of request time, that set the ceiling
  and ended the work. In a V8 profile, "(idle)" includes native and kernel
  time.
- Pipelines and builds: time each stage on the real path, then apply the
  USE checks (utilization, saturation, errors) to each resource.

## Profilers

- CPU: sampled profiles at a fine interval (100 us in the browser work),
  with line-level ticks, summarized as self time per function. Profile
  cold and warm runs separately, and with debug or dev modes both on and
  off.
- Browser: Chrome DevTools Protocol profiles and traces through
  puppeteer-core on the system Chrome. Node: `--cpu-prof` or the inspector
  under load. Go: pprof (CPU, alloc, block, mutex) and `go test -bench`
  with `-benchmem` and `-count`, compared with benchstat. Linux: perf and
  flame graphs. Databases: EXPLAIN ANALYZE on the real data size.
- Allocation: sampled allocation in bytes per item (per row, per request)
  is a better guide than counting objects. Note that object counts
  predicted badly: a library with 45 objects per row beat one with 27,
  because the DOM operations dominated.

## Servers under load

- Use a separate-process load generator that can outrun the server (wrk,
  oha, or the benchmark's own generator). An in-process generator topped
  out near 100k requests a second and made a 46% gap look like 6%.
- Use the benchmark's own request files and mix: one baseline was two
  thirds POST, which a GET-only test would never have shown.
- Warm up before each measured run (two seconds of load), run each
  configuration five times, report the median and the max.
- Run one server at a time. Pin the server and the load generator to
  separate CPUs, in a Linux VM or container when the target is Linux.
- On a busy machine, throughput swung from 125k to 188k between identical
  runs. CPU time per request (the server process tree's CPU time delta
  divided by requests completed, or cgroup `cpu.stat` on Linux) held
  steady. Use it for A/B comparisons and compare the minimum.
- Check the generator's saturation. A board whose leaders all sit at 60%
  CPU is capped by its load generator, and the order among them is noise.

## Memory and size

- Memory: force garbage collection three times, then read the used heap.
  Take heap snapshot diffs by type and name, with retainer paths, and run
  5 to 200 create and clear cycles to tell a leak (grows with cycles) from
  a cache (levels off). A residual 64 KB turned out to be the engine's
  number-to-string cache, not a leak.
- Size: measure minified and compressed size per declaration or module,
  so each byte has an owner. Prototype-style APIs cannot be tree-shaken;
  property mangling is fragile.

## Comparing runs

- Interleave A and B against a frozen copy of the old code, in the same
  process or page where possible, at least five runs a side (fifteen for
  micro benchmarks), and compare medians with the spread.
- Write the bar before the run. A difference of 1 to 2% was run-to-run
  noise every time it was investigated.
- Quiet the machine: no other agents, builds, test suites or commit hooks
  running. Check the load (top, uptime, docker stats) before each run, and
  restart a run that something overlapped.
- A suspicious result gets reproduced, then bisected across commits,
  before anyone acts on it. One alarming regression was machine noise.
- Microbenchmarks lie in their first runs (warmup and JIT). Discard them.
- Local numbers predict direction better than size: an estimate of 250
  points came out as 570 on the official hardware. Say so when estimating.

## Proving it is real

- Count the work: the same items processed, the same bytes sent, no errors
  swallowed, no cache serving stale answers.
- Differential test: send the same inputs (in one round, 92 request
  shapes, in two configurations) to the old code in a worktree and the new
  code, normalize, and diff. It caught regressions 58 unit tests passed.
- Randomized tests: hundreds of random operations checked against a
  simple model found an ordering bug that had already shipped.
- The benchmark's own validators, and byte-exact checks of what goes over
  the wire (decode compressed output and check its contents).
- After publishing, check the registry or the deploy really holds the new
  version: one publish failed silently.
