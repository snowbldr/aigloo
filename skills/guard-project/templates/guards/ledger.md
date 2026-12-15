# Feature ledger

One row per feature that has not reached an end. An end is live and on, or
dropped with a reason. Everything else is open, and has a row here.

- A feature merged behind a switch gets its row in the same commit.
- A session that stops with something unfinished updates the row's next
  action (and whose it is: owner or agent) and its look-again date.
- States: asked, building, built-off, live, parked, dropped. Parked and
  dropped need a reason. A row that reaches live or dropped moves to Done.
- Keep the seven columns and no pipe character inside a cell:
  .guards/ledger-check.sh reads this table on every commit.

## Tracked rows

| Feature | Asked | State | Switch | Next action | On or drop condition | Look again |
|---|---|---|---|---|---|---|

## Done

| Feature | State | Date | Reason |
|---|---|---|---|
