# Results: the snowflake example

Written by `go run .` in `example/snowflake`. Every number here comes from that run;
likeness is a model score (100 times the overlap of the blurred masks), not a
measurement of real snow.

The run: 3 targets, 3 searches each (seeds 1 to 3), 40 generations of 64 per search,
on 11 cores (darwin/arm64). It took 181 seconds in all.

![best flake beside each target](flakes.png)

In the per-target sheets the grown flake is laid over the target, turned the way it
matches best: white where both have ice, blue where ice grew that the target lacks,
pink where the target has ice that did not grow.

## plate

Target: a hexagonal plate, 26 cells from centre to corner.

![plate](plate.png)

| seed | likeness | exact overlap | humidity beta | surface vapour gamma | diffusion alpha | steps run | seed shape | kind grown | checks | seconds |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 96.6 | 0.97 | 0.284 | 0.05000 | 0.42 | 318 | hexagon | plate | all pass | 14 |
| 2 | 100.0 | 1.00 | 0.459 | 0.03411 | 0.05 | 403 | dot | plate | all pass | 16 |
| 3 | 97.2 | 0.97 | 0.260 | 0.03033 | 0.13 | 601 | dot | plate | all pass | 22 |

## star

Target: a six-arm star: thin straight arms 30 cells long round a small hexagon.

![star](star.png)

| seed | likeness | exact overlap | humidity beta | surface vapour gamma | diffusion alpha | steps run | seed shape | kind grown | checks | seconds |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 69.0 | 0.69 | 0.303 | 0.00002 | 1.64 | 765 | hexagon | thin star or dendrite | all pass | 25 |
| 2 | 66.8 | 0.67 | 0.402 | 0.00005 | 0.80 | 766 | dot | thin star or dendrite | all pass | 25 |
| 3 | 67.9 | 0.68 | 0.365 | 0.00003 | 0.85 | 954 | dot | thin star or dendrite | all pass | 36 |

## fern

Target: a fern-like dendrite: six arms with side branches that shorten toward the tip.

![fern](fern.png)

| seed | likeness | exact overlap | humidity beta | surface vapour gamma | diffusion alpha | steps run | seed shape | kind grown | checks | seconds |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 72.3 | 0.69 | 0.665 | 0.00020 | 1.01 | 147 | dot | thin star or dendrite | fails: clear of the edge | 8 |
| 2 | 76.7 | 0.50 | 0.766 | 0.00012 | 0.10 | 731 | dot | thin star or dendrite | all pass | 22 |
| 3 | 76.3 | 0.55 | 0.605 | 0.00046 | 0.70 | 279 | hexagon | thin star or dendrite | all pass | 13 |

## Known settings

The reference designs: settings that give each kind of crystal, grown to about the
targets' size. They are yardsticks, never starts.

![known settings](known.png)
