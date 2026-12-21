# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

## The gate

```powershell
.\test.ps1
```

It runs these in order, stopping at the first failure:

1. `gofmt -l .`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet, so the Linux-only qtfb
   client and `KeepStderr` are checked too.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of `domain` and `application`, failing below the floor and naming
   every function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| domain | 100% | pure rules; nothing stops a test reaching every line |
| application | 100% | every port has a hand-written fake |
| infrastructure | none | the Linux socket and shared memory cannot run here |
| ui | none | `screens` is tested on its geometry and its loops; `canvas` and the screen painter are proved by the dashboard's golden images, not here |

## What the tests prove

### The rules are right

`domain/news` checks a feed's name and address, newest-first ordering and
which links are web links; `domain/text` checks cutting at a word with an
ellipsis, wrapping and paging.

### The use cases hold under failure

`application/story` composes a story from a fake source that fails, finds no
text or is never asked because the link is not https, each falling back to
the summary with its reason. `application/catalogue` puts "My feeds" first
only when there are any and finds the feed in use on each screen.

### The adapters read the real formats

`infrastructure/feeds` parses documents with the structure of the live BBC
feeds and holds the catalogue to what the screens can show (every address
https, no name twice, no more categories or feeds than a screen holds).
`infrastructure/article` reads pages built with the block structure measured
on BBC article pages, a page of plain paragraphs and pages with no article
(sample text, never a copied story). `infrastructure/qtfb` proves, for each
of AppLoad's four rotation codes, where the frame's corners land, that taps
map back to the frame pixel, that a frame of the wrong shape or an unknown
code is refused, the RGB565 packing and that an init reply asking for an
absurd amount of shared memory is refused.

### The shared screens fit and answer

`ui/screens` checks, in both layouts and for menus of two and three buttons,
that the menu buttons, the story areas and the choice buttons sit inside the
frame with none overlapping another. Its loop tests drive `Session` on a fake
screen: the menu answers the button tapped and ignores other taps; a choice
screen ends on a choice, Back, the timeout, the window closing or the run
ending; a story pages within its pages, draws again on a turn, lets a
refresh run meanwhile and ends on Back, the timeout, a close or a cancel. A
refresh tick shared with the timeout was seen to hang the story test.

### The guards bite

`archtest` runs every guard over a tree holding a planted violation and
requires it to fail, plus the allowed cases (a test file reaching another
layer, a colour inside the theme). `tests/structural` then runs them over
this module.

## What the tests never do

They never reach the network, the tablet, a real qtfb socket or the clock.

## Running part of the suite

```powershell
go test ./domain/...
```

```powershell
go test -race ./ui/screens/
```

---

[ARCHITECTURE.md](ARCHITECTURE.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
