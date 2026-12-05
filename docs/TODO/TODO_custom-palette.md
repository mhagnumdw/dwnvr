# TODO: custom palette

Stage 4 of the [1.0.0 plan](v1.0.0/README.md), taken out of the 1.0.0 by the
maintainer on 28/11/2026: not wanted for now. The macro study from 10/11/2026
is in [paleta.md](v1.0.0/paleta.md), in Portuguese.

## What it is

Whoever installs dwnvr changes its colors to match another application (the
home dashboard, a provider's app), without a build.

## What is already in place

Stage 3 ([themes](v1.0.0/temas.md), v0.17.0) left most of the ground ready:

- Every screen color goes through a token in `web/src/app.css`; a palette is a
  set of values for that list, and four of them already exist (`dark`,
  `dark-dim`, `light-dim`, `light`).
- `web/scripts/contrast.mjs` checks every text and background pair of every
  palette, and the system bar color in `web/index.html` against each `--bg`.
- The theme picker in My account, with the choice in `localStorage`.

## How to implement

- **Where it lives:** a file in the config folder (`/etc/dwnvr`, which the
  compose already mounts as a folder), read by the server and served with the
  page. Without the file nothing changes and no extra request happens: zero
  cost when off.
- **How it is made**, from the study:

  | Path | Pros | Cons |
  | --- | --- | --- |
  | The file only, written by hand from the documented token list | nothing to maintain beyond the doc | every token by hand, in four palettes |
  | A binary flag (like `-healthcheck`) that takes one to three colors and writes the four palettes derived in OKLCH, with the contrast checked | what was asked for; redone with another color in one command | runs through `docker compose exec`, unknown to non-technical people |
  | A color picker with live preview on the global settings screen ([TODO](TODO_tela-de-configuracao-global.md)) | the easiest for non-technical people | depends on that screen, and is the most expensive |

  The study recommended the file and the command, and the screen only if it is
  missed in use.
- **How far it reaches:** the UI. The alert email and the icons (favicon and
  the installed app's PNGs) stay out unless decided otherwise.
- **The token names become a contract** once the palette ships: renaming one
  breaks the palette someone wrote. With the palette out of the 1.0.0, they
  left the 1.0.0 promise too; they enter it with the palette.
- The `theme-color` of each theme is hand-written in `web/index.html` (its
  script runs before the CSS): a custom palette has to reach it too.

## Verdict

Not now, by the maintainer's decision. Reopen when someone asks to match
dwnvr's colors with another application.
