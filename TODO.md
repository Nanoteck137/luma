# TODO

## Icon generation

- [ ] Generate multiple background shapes in one run.
  - Add a `--shapes` flag, e.g. `--shapes square,rounded,circle`.
  - Keep `--shape` for choosing a single shape.
  - Decide on output layout: per-shape subdirectories such as
    `ui/square/`, `ui/rounded/`, `ui/circle/`, or filename suffixes.
  - Include all composed sizes, glyph assets, manifests, and preview sections
    for each shape.
  - Consider whether platform outputs such as iOS and the Play Store should
    stay full-bleed while only UI/web outputs vary by shape.
  - Add tests for flag parsing, output paths, manifests, and preview grouping.
