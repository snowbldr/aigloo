# aigloo

## Language

Write code in Go. Use another language only when there is a strong reason,
such as a library that exists nowhere else (PyTorch, for example). Then keep
that part small: a little server that does the one job, called from Go,
rather than a program written around it.

Exceptions that are not a choice: the site runs in the browser, so it is
JavaScript (with fntags), and a skill's helper for a given shell or runtime
(encounter's bash and Node helpers) is written in that language.
