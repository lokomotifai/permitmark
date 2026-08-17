# PermitMark brand assets

These files exist so that documentation, issues, and articles can show the
project accurately. They do not grant a trademark licence; the permitted and
prohibited uses are defined in [TRADEMARKS.md](../../TRADEMARKS.md).

## Files

| File                                             | Use                                                     |
| ------------------------------------------------ | ------------------------------------------------------- |
| [`permitmark-logo.svg`](permitmark-logo.svg)     | Preferred mark. Scales to any size; keep it square.     |
| [`permitmark-logo.png`](permitmark-logo.png)     | 264 px raster for contexts that cannot render SVG.      |

## The mark

Two brackets enclosing a single dot: a governed boundary drawn around one
secret value. The bracket pair is the policy decision; the dot never leaves it.

## Design tokens

The mark and the README diagrams use the Lokomotif AI visual language —
near-white surface, near-black ink, hairline rules, and one saturated signal
red used sparingly.

| Token       | Value     | Role                                       |
| ----------- | --------- | ------------------------------------------ |
| `surface-0` | `#FBFAF8` | Diagram canvas                             |
| `surface-3` | `#FFFFFF` | Raised cards                               |
| `ink`       | `#111111` | Primary text                               |
| `ink-meta`  | `#7C7A76` | Micro-labels and secondary text            |
| `hairline`  | `#D6D3CC` | Card borders and links                     |
| `accent`    | `#D11F26` | Governed boundary and the crossing barrier |

Typeface: Inter, with `system-ui` as the documented fallback. Micro-labels are
uppercase at 11–12 px with `0.16em` tracking.

## Rules

- Do not recolour, rotate, outline, add effects to, or redraw the mark.
- Keep clear space of at least one bracket width on every side.
- Do not use the mark as the identity of a fork, a modified distribution, or a
  separate product, and do not imply endorsement or official status.
- The diagrams in [`../readme/`](../readme/) are generated in the same system;
  edit the SVG source rather than the raster export.
