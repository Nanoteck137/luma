# luma branding

## Selected direction

The official luma icon is **Sparkle on dark**, stored in [`luma/`](luma/).
The saved alternate is **Sparkle on sunset**, stored at
`candidates/sparkle-sunset.svg`.

## Candidates

Source SVGs for the luma icon directions.

| Candidate | Source | Background |
| --- | --- | --- |
| Sparkle on dark | `candidates/sparkle-dark.svg` | `#0b1020` |
| Sparkle on sunset | `candidates/sparkle-sunset.svg` | `#f59e0b,#ec4899,#8b5cf6` |
| Prism | `candidates/prism.svg` | `#0b1020` |
| Sunrise | `candidates/sunrise.svg` | `#f59e0b,#ec4899,#8b5cf6` |
| L monogram | `candidates/monogram-l.svg` | `#0ea5e9,#6366f1,#a855f7` |

Generate all previews from the repository root:

```sh
for spec in \
  'sparkle-dark|#0b1020|20' \
  'sparkle-sunset|#f59e0b,#ec4899,#8b5cf6|20' \
  'prism|#0b1020|18' \
  'sunrise|#f59e0b,#ec4899,#8b5cf6|16' \
  'monogram-l|#0ea5e9,#6366f1,#a855f7|20'
do
  name=${spec%%|*}
  rest=${spec#*|}
  bg=${rest%%|*}
  padding=${rest#*|}

  luma icon "branding/candidates/$name.svg" \
    --name "luma-$name" \
    --background "$bg" \
    --gradient-angle 45 \
    --shape rounded \
    --radius 22 \
    --padding "$padding" \
    --modules ui \
    --output "dist/icon-candidates/$name" \
    --zip=false \
    --clean
done
```

Then open:

```text
dist/icon-candidates/index.html
```
