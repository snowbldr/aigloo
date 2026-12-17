# Igloos: a third evolve example

Search snow-block shelters for the one that keeps four sleeping people
warmest through a night at −25 °C in a 10 m/s wind, for the least
building. The genome is a layout: one to four domes (size, profile, an
optional pillar under a ring vault, snow banked over them), a door that is
a hole in the wall or a dug tunnel of any length, depth and bends, and
whether the tunnel's joints are chinked.

    go run . probe -o out/probe
    go run . refs -o out/refs
    go run . run --minutes 1 --seed 25 -o out/run25
    go run . rules -o out/rules
    go run . gallery              # the pictures and tables in results/

The model, one file each:

- `shell.go`: the dome profiles and membrane statics, so a shell with
  hoop tension beyond what the joints carry fails.
- `model.go`: blocks and building time, sleeping places, and the heat
  balance at the steady state: walls, floor, and air through the door,
  the vent and the joints by wind pressure, stack effect and gusts, with
  a cold trap where the sleeping floor stands above the door.
- `main.go`: the score, the checks, the moves and the rules sheet.
- `render.go` and `draw.go`: the picture of the scored design, and the
  plan with its wind ring.

What the search found, and which numbers are measured and which are
chosen, is in [results/README.md](results/README.md).
