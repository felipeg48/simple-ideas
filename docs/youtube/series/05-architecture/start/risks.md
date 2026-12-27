
## Risks

What could go wrong, and what we do about it.

- `risk` **One broker** — if it stops, orders wait; a replica comes before launch.
- `risk` **Peak days** — Black Friday is ten times a normal day; we test at twelve.
- `mitigation` **Replay** — every event can be played again from the stream.
