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
ellipsis and wrapping.

### The use cases hold under failure

`application/story` composes a story from a fake source that fails, finds no
text or is never asked because the link is not https, each falling back to
the summary with its reason. With pictures, each lands in its place; one
that fails, panics or has an address that is not https keeps its caption
alone and joins the error; no more than `MaxPictures` are fetched. `application/catalogue` puts "My feeds" first
only when there are any and finds the feed in use on each screen.

### The adapters read the real formats

`infrastructure/feeds` parses documents with the structure of the live BBC
feeds and holds the catalogue to what the screens can show (every address
https, no name twice, no more categories or feeds than a screen holds).
`infrastructure/article` reads pages built with the block structure measured
on BBC article pages, a page built with the WordPress blocks measured on New
Scientist pages (keeping its paragraphs, heading and picture while leaving
out the section label, advert, read-more box, chart embed, journal reference
and author card; with that rule taken out of the list the test was seen to
fail, as it was with a caption's text and credit run together), a page with
the storytext shape measured on NPR pages (keeping its picture with its
caption and credit, paragraphs, heading and transcript while leaving out the
byline, the links to other stories, the sponsor message, the hidden caption
button's label, the transcript's disclaimer and the funding notice; the rule itself and
each of those exclusions were taken out in turn and the test seen to fail), a page of plain paragraphs and pages with no article
(sample text, never a copied story), including each picture's widest srcset
address, its caption without the screen-reader text, an address read against
the page's own and a picture with no usable address left out; with the image
block's rule taken away the test was seen to fail. `infrastructure/picture`
decodes JPEG, PNG and WebP (the one-pixel lossless WebP browsers' feature
checks use, since Go has no WebP encoder) and refuses a body over `MaxBytes` or a picture stating
a side over `MaxSide`, before any pixel is set aside. `infrastructure/qtfb` proves, for each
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

Its story layout tests, in both layouts, keep every picture whole on one
page, inside the body, centred, in its own shape and filling either the
width or its room; a caption is cut to its lines; a picture that could not
be had leaves its caption; a headline needing three lines is drawn whole
and moves the body down, while a huge one stops at four lines with an
ellipsis (with the old two-line limit put back, this was seen to fail).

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
