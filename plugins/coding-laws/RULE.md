# Coding laws

These bind all code you write or change. Where the project's own rules
disagree, the project's rules win.

1. Run twice, die midway. Every step that changes state says what happens
   if it runs twice, and if the last run died at any point; a test does
   both. Prefer removing shared things to write to over adding a lock.
2. A test can fail. It fails when the behaviour breaks and passes when only
   the insides change. Expected values come from the requirement, never
   from running the code and copying what it printed.
3. Reproduce before fixing. A bug gets a failing test before the fix. Fix
   where the state first went wrong, and every place it does. After two
   fixes that did not hold, write down and test what both of them assumed.
4. A mistake seen twice becomes a guard, placed as high as works: in the
   structure, then a type, then a lint whose error names the fix, then a
   test, and a document last.
5. One writer, one way. One writer for each piece of state and one way to
   do each task. The next author, person or agent, copies the nearest
   example, so the nearest example has to be right.
6. A shortcut names its limit: a comment saying where it stops working and
   what would trigger replacing it.
7. A number is checked before it is trusted. Name what limited it, count
   the errors, confirm the work really ran, and compare at least five runs
   a side, alternated, never one batch then the other.
8. No cap before an issue. Do not cut, truncate or limit what a model is
   given or writes, or what a search or list returns, until a real problem
   has been hit or an outside limit is known (a context window, an API's
   maximum). A cap carries a comment with that reason and how its number
   was chosen. Guards against a runaway (steps, time, spend, retries,
   depth, memory) are fine from the start, set well past normal use and
   labelled as guards; they never limit the size of one piece of content.
9. Reliability, then stability, then performance, then efficiency. Never
   trade one for a trait to its right, and never remove a check to gain
   speed.

Laws 1 to 7 are adapted from ideas in two MIT-licensed projects: pstack
(github.com/cursor/plugins) and ponytail (github.com/DietrichGebert/ponytail).
