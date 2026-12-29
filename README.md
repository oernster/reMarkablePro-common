# reMarkablePro-common

The Go code shared by the reMarkable Paper Pro apps: the portrait of the human
body (`Anatomica`), the museum of timekeeping (`Chronarium`), the encyclopaedia
(`CurioVault`), the herb and spice cupboard (`Infusica`), the colour dashboard (`InkBoard`), the bakehouse of the
world's breads (`InkBread`), the companion to coffee (`InkBrew`), the journey through chocolate (`InkCacao`), the tour of the universe
(`InkCosmos`), the table of dominoes (`InkDomino`), the historical atlas (`InkEpoch`), the four in a row companion (`InkFour`), the cheese lover's companion
(`InkFromage`), the primer on confectionery (`InkFudge`), the chess set and clock
(`InkGambit`), the backgammon board (`InkGammon`), the cabinet of gemstones
(`InkGem`), the board for Go (`InkGo`), the closer look at nuts (`InkKernel`), the handbook of matter (`InkMatter`),
the newspaper (`Inkquirer`), the map of the world's distilleries (`InkWhisky`), the
gallery of light (`Luminarium`), the story of writing instruments (`Scribarium`)
and the field guide (`WildFolio`). One copy of the
news feeds, the story and article readers, the screen client and the shared
screens, so the apps cannot drift apart. Its site is [ernster.dev/reMarkablePro-common](https://ernster.dev/reMarkablePro-common/).

## Who it is for

Someone building or changing one of those apps from source.

## Who it is not for

Anyone looking for an app to install: [InkFoundry](https://ernster.dev/InkFoundry/)
does that, on Windows, macOS and Linux. This is a library with no app of its own. It is not published as a versioned Go module either; each app reaches it
as a sibling clone through a `replace` directive, which the app's own
scripts make the first time they run.

## What it holds

- **News:** feeds, headlines newest first with each story once, the built-in feed
  catalogue (UK and international) and its category screens' wording.
- **Stories:** a story's text and pictures read from its page, each picture
  with its caption in its place, falling back to the feed's summary with the
  reason.
- **Encyclopaedia articles:** Wikipedia's articles fetched at a gentle pace, kept
  with their pictures and read page by page with their credits.
- **Text:** fitting a line at a word with an ellipsis and wrapping.
- **The screen:** the client for AppLoad's qtfb window, following the
  tablet's turn through AppLoad's rotation code. For an app written on by hand it
  gives the pen's movements with their pressure and shows parts of a page quickly.
- **Handwriting:** a notebook with nine pens, a rubber, selection, layers, undo and saving,
  for an app that is written in.
- **Drawing:** a canvas on `golang.org/x/image` with DejaVu Sans and DejaVu Serif embedded.
- **Places:** a postcode, a town or coordinates found by name, with the time zone and the
  weather warnings that go with them, on a computer.
- **Maps:** the countries of the world, filled by how many things each has and numbered.
- **Shared screens:** the corner menu, the choice screens and the story pages,
  with the loops that run them and their geometry in both layouts.
- **The guards:** the structural checks every app runs over its own tree.

## What it does not do

It holds nothing one app alone needs: the dashboard's weather, warnings and
battery stay in the dashboard. It has no settings of its own and reads no
file the apps do not point it at.

## Stack

| Part | What |
|---|---|
| Language | Go, no CGO |
| Drawing | `golang.org/x/image`, DejaVu Sans, DejaVu Serif |
| Story pages | `golang.org/x/net/html`; pictures decoded by the standard library (JPEG, PNG) and `golang.org/x/image/webp` (WebP), then scaled by `golang.org/x/image/draw` |
| Screen | `golang.org/x/sys` (Linux socket and shared memory) |

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [SETUP.md](SETUP.md): from a stock tablet to a running app: developer
  mode, SSH over USB and then Wi-Fi, keys, xovi and AppLoad, build and deploy
- [ARCHITECTURE.md](ARCHITECTURE.md): layers, packages, invariants
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it beside the apps

## Licence

GPL-3.0; see [LICENSE](LICENSE). The DejaVu fonts carry their own licence,
`ui/canvas/fonts/LICENSE-DejaVu.txt`. The outlines of the countries are from
[Natural Earth](https://www.naturalearthdata.com), in the public domain, with Crimea drawn as part
of Ukraine.
