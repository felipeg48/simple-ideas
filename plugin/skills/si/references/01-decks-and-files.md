# 1. Decks and files

- Every `*.md` file in the directory you give `si` is a deck, except
  `README.md` and files whose name starts with `_` or `.` (use `_module.md`
  for a part that only exists to be included).
- One deck becomes one HTML file with the same name: `talk.md` → `talk.html`.
- Paths (images, SVGs, backgrounds, includes) are relative to the markdown
  file that mentions them.
- **Start from a template:** `si new <name> --template <shape>` writes
  `<name>.md`, a deck with the shape of a kind of talk, its `Notes:` and
  `Points:` ready to rewrite. The Studio's start gallery has the same five.

  | `--template` | The shape |
  |---|---|
  | `talk` | a story, a big number, before and after, a quote, a call to action with a QR code |
  | `lesson` | objectives, the idea with code, a plan to read, an exercise with its minutes, a recap |
  | `demo` | what you will see, then each step run in the terminal drawer (`[TERM …]` cues) |
  | `workshop` | an agenda, setup, two labs with their minutes, a break, show and tell |
  | `pitch` | problem, solution, traction, market, team, the ask |

```bash
si new q3-review --template talk     # q3-review.md
si play q3-review.md --open
```
