# Backups: proving them, and the monitor that watches them

The local check (`.guards/backup-check.sh`) keeps every session and every
commit loud until backups are proven. It is only as good as its proof
command. This file is how to write that command, the production monitor
behind it, and the restore drill.

## 1. Inventory, with the owner

For each store, one `data:` line in `.guards/backups`:

- Databases (every one, the small sidecar ones too).
- Uploaded or generated files, object store buckets.
- Config or keys that live on one machine only (a signing key, a
  provider's dashboard settings). Losing them is data loss too.
- Things that can be recreated (caches, build output, derived indexes) are
  not data. Say so in the report so nobody adds them later.

If the project has no data at all, the owner says so and runs
`backup-check.sh quiet --reason "no state: <why>"`. An agent never does.

## 2. The proof command (`newest:`)

It prints the completion time of the newest good backup and exits non-zero
when it cannot tell. Read-only, fast, and it asks the backup store, not the
thing being backed up. Shapes that work:

- Object store listing: the newest object under the backup prefix, its
  modified time. Check the size is above a floor, so empty dumps fail.
- A backup tool's own info command in JSON: the stop time of the newest
  backup in the set.
- A status file the backup job writes after success (time, size, checksum),
  read from the store, not from the job's machine.

Exit non-zero on: no credentials, store unreachable, no backups at all,
output that is not a time. Keep the tool's error text: it is the diagnosis.

## 3. The production monitor

The local check only speaks when someone works on the project. Production
needs its own loop, on a schedule (every 15 minutes is fine), that posts to
the alert channel the owner reads. Lessons it is built from:

- Check backup age, not just "the backup tool says OK". A tool reports
  healthy as long as any backup exists, however old; a dead nightly hides
  behind it.
- For continuous log shipping (write-ahead logs and the like), ask "is
  there data not yet shipped", not "how old is the last shipment". An idle
  store ships nothing and is healthy; alerting on age alone pages every
  quiet night, and an alert that cries wolf trains people to ignore it.
- Set the age limit so one missed run alerts the same day (a nightly
  backup: about 36 hours), while a slow success never trips it.
- Scheduled jobs run with a bare PATH and as a different user. Set PATH in
  the schedule file, and run the tool as the user it expects. Keep stderr
  in the alert: a "command not found" once posed as "store unreachable".
- An alert it could not deliver (no webhook set, the post failed) is a
  failure, logged as loudly as the problem itself.
- The backup job and the monitor must not share a single point of
  failure: if one breaks the way the other does, both go quiet together.
- Retention is applied only after a backup succeeds, never on a failure.

## 4. The restore drill

A backup is proven only by restoring it. On a schedule (every 90 days by
default, and after any change to the backup setup):

1. Restore the newest backup into scratch: a throwaway directory or
   container, no network port, the live store never touched.
2. Make sure the scratch copy cannot write back: its log shipping and
   backup settings are off, so it can never push into the production set.
3. Check it: the expected tables or files exist, and a row or file from the
   last day is present. For point-in-time recovery, write a marker after
   the backup and confirm replay brings it back.
4. Remove the scratch copy.
5. Record it: `.guards/backup-check.sh drill --passed "restored <backup> into
   scratch, <n> tables, newest row <time>"`, and commit the record.

Write the drill as a script with a dry run by default, so the next drill is
one command. Note the settings a real restore needs (connection limits at
least as high as the primary's, versions that match) in the runbook beside
it: a drill is the cheapest time to find them.

## 5. The way back

Beside the drill, a written restore for the real thing: stop the writers,
keep the broken data aside rather than deleting it, restore, start the
store, wait for it to be ready, then start the apps. Point-in-time restore
to just before a bad write is the case to practise.
