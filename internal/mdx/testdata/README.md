# Spec tests

- `commonmark-0.31.2.json`: the examples of the CommonMark Spec 0.31.2
  (https://spec.commonmark.org/0.31.2/spec.json), John MacFarlane, CC BY-SA 4.0.
- `gfm-0.29.json`: the examples of the GitHub Flavored Markdown Spec 0.29
  (https://github.com/github/cmark-gfm/blob/master/test/spec.txt), CC BY-SA 4.0,
  turned into the same JSON shape (`→` is a tab; `extension` names the GFM
  extension an example tests).
- `spec-known.txt`: the examples si's Markdown renders differently, each with
  the reason. `go test ./internal/mdx -run TestSpec` fails when another
  example breaks; `-update` rewrites the list.
