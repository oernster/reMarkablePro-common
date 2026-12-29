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

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs `gate.ps1`, the gate every reMarkablePro repository runs
from its own `test.ps1`, naming the folders to format, the packages held at
the floor and a name for its coverage file. The formatting is
checked first and stops it; the rest run at the same time, each told in this
order. Any failure fails the gate:

1. `gofmt -l` over the folders named (here the whole module): nothing may
   be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet, so the Linux-only qtfb
   client and `KeepStderr` are checked too.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of `domain` and `application`, failing below the floor or where a
   statement was run by no test, however few they are; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| domain | 100% | pure rules; nothing stops a test reaching every line |
| application | 100% | every port has a hand-written fake |
| infrastructure | none | the Linux socket and shared memory cannot run here |
| ui | none | `screens` is tested on its geometry and its loops; `canvas` checks that the text height it reports holds every glyph's ink and that a canvas drawing `Within` a scale places shapes, pixels and text where the scale puts them; what is drawn in strips on every core is compared with the same drawn at once; the drawing itself and the screen painter are proved by the apps' golden images |
| testkit | none | test helpers; `Golden` is tested on a changed frame and on a golden that cannot be read or written, the fake screen through the apps' loop tests |

## What the tests prove

### The rules are right

`domain/news` checks a feed's name and address, newest-first ordering,
which links are web links and that a story told twice appears once, while two
episodes of a programme both do; `domain/text` checks cutting at a word with an
ellipsis, wrapping and splitting a word wider than its line; `domain/choice`
checks that the last thing on stays on and that a saved name no longer
listed is dropped. `domain/article` checks that the first aside in an
opening and letters the font lacks are left out and that the main picture is
not shown twice; `domain/surface` that a drag is as long as its straight line.

`domain/kitchen`: an amount made more or less in the words of real recipes; a mix whose missing
figure is not known, never none. `domain/almanac`: each kind of fault among things that name one
another. `application/leaves`, `application/compendium` and `ui/leaf` are tested on two small apps
made up for them, `sample` and `larder`: every tap in both layouts, a golden image of each kind of
page and one page with too much on it, which must say so. A front page with thirteen tiles, beside one thing
of the day and under two: every tile opens its subject and no two places to tap lie over one another.

`domain/record` and `application/diary` are tested on a third, `ledger`, with a reader who taps, types and writes: entries begun, left
empty, changed and deleted; numbers given once and never again; a save that fails, which keeps the words on the page; a recipe copied, made
into a batch and costed, an unknown price named and the cost of one piece then not worked out; copies out and in, one brought in
twice adding nothing; the page before a deletion naming what goes. `infrastructure/records`: entries
after a restart, a file that cannot be read moved aside, copies cut short or of another app refused with nothing changed.

`domain/ink`: how wide each pen draws; a rubber splitting a line in two; what is inside a
loop; moving, resizing, mirroring and turning; which strokes become a shape and which stay
as written; layers and pages.

`domain/solid`: the volume and system of cells of every shape; a density worked out from a
cell against one published; how many neighbours each atom has; atoms on a face drawn on
both sides.

`domain/geography`: a land with a hole in it; what a box holds of it, its border out of
view included; zooming, dragging and the edge of a map of the world and of a part of it; a
view as the apps' files have it. `domain/countries`: which country is at a place, at sea the
nearest that is wanted; the main part of a country with lands across the sea; a land with letters of its own set apart
from the country that governs it. `domain/dates`: months of different lengths; a date as the
files have it. `domain/letters`: every letter with a mark in Latin Extended-A and Latin Extended
Additional folds to plain ones.

### The use cases hold under failure

`application/story` composes a story from a fake source that fails, finds no
text or is never asked because the link is not https, each falling back to
the summary with its reason. A live blog update's heading reads its time
in the user's zone (a July time, so UTC left unconverted reads an hour
early, which was seen to fail). With pictures, each lands in its place; one
that fails, panics or has an address that is not https keeps its caption
alone and joins the error; no more than `MaxPictures` are fetched. `application/catalogue` puts "My feeds" first
only when there are any and finds the feed in use on each screen, a
choice read back from settings (which carries no publisher) included: with
whole feeds compared again, that was seen to fail.

`application/reading` fetches an article once and keeps it with its pictures;
it words one with its credits.

`application/notebook`: every tool, undo and redo of each change, what is pasted where and
what is said when a notebook cannot be read or saved.

`application/journal`: entries in order through every change; one that cannot be written, is
of tomorrow or was never readable; a notebook that stays when its entry goes keeps its number.

### AppLoad comes back safely

`autostart` runs `start.sh` in bash (on Windows the one Git brings) against
stand-ins for `systemctl` and xovi's scripts: xovi started once; a crash
putting the stock interface back; nothing started when xovi is running
already, when the tablet's software is not the version it was installed for
or after three starts that never finished, the restart after that trying
again; a start cut short counted. The way back, the crash check, the limit
and the version check were each taken out and seen to fail. `install.sh` and
the restart itself are checked by hand on a tablet.

### The tablet stays awake for as long as it must

`infrastructure/awake` runs on a clock of the test's own: a hold is renewed
before it runs out, overlapping holds end with the last one and a tablet that
cannot be asked is said once in the log. A wait asks the tablet to stay awake
before it says it is over. That the tablet stays awake, then wakes from sleep
when a wait ends, was measured on it.

### Articles are read, kept and asked for gently

`infrastructure/pace` runs on an injected clock: the gap between requests, a
short wait waited out, a longer refusal left alone, a server that never answers
given up on. `infrastructure/wikipedia` reads sample pages written in
Wikipedia's form: what is left out, lists, quotations, captions, raised and
lowered letters, equations and one that cannot be written; pictures with no
licence; a map whose words are in another language, which is left out; a missing
article. `infrastructure/library` and
`infrastructure/statefile` read back what they wrote, say so when they cannot
and set a damaged file aside. `infrastructure/shelf` opens one folder twice and
finds the article and the picture there with one request made in all.
`infrastructure/launch` says in the log why there is no window.

`ui/reader` reads an article's pictures a group at a time, ignores a load given
up and turns pages; the line under a title is its description in black, else a
note in red. An article asked for is fetched to its last picture and the tablet let
sleep, even while another screen takes no answers.

### Every atlas opens, turns and keeps the same way

`application/atlas` runs a desk over a made-up atlas: what each control does, bookmarks kept,
mended, refused and dropped, notes listed the latest first and found again by what they are
about, a notebook removed though it was read before, a search by every word, a store or a
notebook that fails; which country a tap on a map opens; the things of a collection
counted under their countries, the rest listed as on no map. A test holds the methods of a
topic apart from those of the desk, since an app embeds both.

`ui/atlas` draws each shared frame in both layouts: nothing cut, no two places over each
other, the page asked for shown; the parts an app builds its own pages of (the strip of buttons,
passages, sheets, photographs, maps, the dots along a line of time) hold what they are given and tell what they cannot. `ui/atlas/loop` runs that atlas on a fake screen: every control,
a turn, an article fetched, late or refused, a note written, a panic in drawing and beside
the loop.

### Writing is shown as it is and kept

`infrastructure/notebooks` reads a notebook back as written; a damaged file is set aside
and its name never given to another. `ui/writing` draws a page part by part as it is drawn
whole; ink is solid, a highlighter lies beneath and nothing is cut with any tool's choices
open. Its loop runs on a fake screen: the pen writes, rubs out, circles, is held still and
taps the tools; ink is saved by itself, on leaving and as the window closes.

### The adapters read the real formats

`infrastructure/markup` reads the text a reader sees (links kept in their
sentence; a line break, a div, a paragraph or a list item read as a space;
screen-reader text, a hidden button label, icon text, scripts and styles
left out) and reads a feed description in each shape measured: the
Guardian's paragraphs and lists ending in a link to the item itself (left
out), the Independent's paragraphs, NASA's character references and plain
text. Leaving the icon text in, running list items together and keeping the
item's own link were each seen to fail.

`infrastructure/rings` reads back what it packs and refuses damage; from a GeoJSON file it
keeps a ring met twice once and leaves out a speck; a file that is another version is refused.
`infrastructure/countries` reads the map built in and refuses a damaged one; Crimea is part of
Ukraine on it; every land with letters of its own lies where it should.
`infrastructure/table` reads a copy back as written, commas, quotes and lines included; a
file whose rows differ in length or whose quotes do not close is refused.

`infrastructure/cif` reads a crystal's file as the Crystallography Open Database writes it:
symmetry, places partly filled, authors with accents. A file without the notice that places
it in the public domain is refused, as is one with a narrower notice or a missing figure.

`infrastructure/feeds` parses documents with the structure of the live BBC
feeds, reads a description holding HTML (a Guardian sample) as its text
alone, which was seen to fail with the description left as written. It
reads a channel's title and each item's pictures as Media RSS names them
(sizes, a thumbnail, a video told apart from a picture) and its full HTML;
a feed list written as settings entries reads back as written. It also
holds the catalogue to what the screens can show (every address
https, no name twice, no more categories or feeds than a screen holds;
every feed names its publisher, the publishers with "My feeds" no more than
one list screen holds, as the newspaper's sources screen lists them).
`infrastructure/article` reads sample pages built to the markup measured on
each site's real pages (sample text, never a copied story). For each, the
rule and every exclusion it makes were taken out in turn and the test seen
to fail. A paragraph whose words are all links is left out under rule 4,
one with a link inside its own words kept.

- **BBC:** the marked blocks, each picture's widest srcset address, its
  caption without the screen-reader text, an address read against the
  page's own and a picture with no usable address left out.
- **New Scientist (WordPress):** paragraphs, heading and picture; the
  section label, advert, read-more box, chart embed, journal reference and
  author card left out; a caption's text and credit kept apart by a space.
- **NPR:** the picture with its caption and credit, paragraphs, heading and
  transcript; the byline, links to other stories, sponsor message, the
  hidden caption button's label, the transcript's disclaimer and the
  funding notice left out.
- **Guardian articles:** the lead picture, the summary under the headline
  and the body; the summary's link list, a quote icon's title and the
  thumbnails of cards linking to other stories left out.
- **Guardian live blogs:** every update once, newest first, each headed by
  its title and the time its datetime gives; the pinned copy of the opening
  update left out; an update with no title, no header or a time that cannot
  be read still shown.
- **Anything else:** a page of plain paragraphs and figures; pages with no
  article give nothing; a page that cannot be read is an error.

`infrastructure/picture`
decodes JPEG, PNG and WebP (the one-pixel lossless WebP browsers' feature
checks use, since Go has no WebP encoder) and refuses a body over `MaxBytes` or a picture stating
a side over `MaxSide`, before any pixel is set aside; an app's own smaller
limits refuse what the standard ones let by; `Bytes` gives the picture
as sent. `infrastructure/atomic` writes into a new folder, replaces a file
whole leaving no temporary file behind and fails beneath a file.
`infrastructure/wikibox` takes each page at its recorded revision and refuses an answer
without it; every template it knows is worked out, a box is opened with its fields under
their names and a sentence that its article does not hold is reported.

`domain/place` holds the Met Office regions to every measured region of postcodes.io and to all 32
Scottish council areas. `application/lookup` runs InkBoard's worked examples against fakes answering
what the services answered for the same public places, plus every refusal: several matches, a pick
out of range, a name too long, a council area no table holds. `infrastructure/postcodesio`,
`infrastructure/zippopotam` and `infrastructure/geocoding` parse answers with the shape measured from
each live service, a 404 reading as no such place. `infrastructure/placesearch` reads each way a
place is typed, tells places of one name apart and says why there is nothing.
`infrastructure/boardsettings` states every key of a new file; InkBoard's own suite loads one.

`application/published` refuses a build later than the published version, lets an app that is not
listed through and refuses what is no version; `infrastructure/publishedlist` refuses an empty list and
one in another form. A structural test holds both deploy scripts to asking before they reach for the
tablet.

`infrastructure/webjson` decodes an answer and sends the header given; it
tells a 404, another status and an answer that is not JSON apart, each
naming the service, as is an address nothing answers.
`infrastructure/jsonkey` sets one key or several in one write keeping the
others (a value that cannot be encoded leaves the file as it was), makes a missing
file folder and all; it refuses a file that is not a JSON object, a
folder or a value JSON cannot hold, naming the file and leaving it as it
was. `infrastructure/qtfb` proves, for each
of AppLoad's four rotation codes, where the frame's corners land, that taps
map back to the frame pixel, that a frame of the wrong shape or an unknown
code is refused, the RGB565 packing and that an init reply asking for an
absurd amount of shared memory is refused. A lift is paired with its own
touch, so a finger and a pen never make one drag between them. A frame never waits for a change of
refresh mode: that is held against a stand-in for AppLoad on a real socket, which runs on Linux and the
tablet only; which connection asks is decided apart from it and tested everywhere. A part of a frame
packs to the same bytes as the whole does there, for each rotation; fingers tapping
together are counted and a palm beside the pen is not. `infrastructure/marker` reads
pressure, tilt and the eraser end from the device's own events; followed, it gives each
reading once with its time and none after.

### The shared screens fit and answer

`ui/plot`: fills and outlines cover the pixels they should, neighbours meet with no gap and
strips drawn apart make the whole; a number stands inside its shape; a mark that would be cut is left off; a name is written
where it fits and nowhere else; the countries in view are filled, a land gone round leaves its
islands alone.

`ui/solids` draws a cell, a sheet and a molecule from every side and checks that nothing
leaves the box, that an element without a colour is told and that smaller balls are smaller.

`ui/screens` checks that a banner logo's top and foot meet the title's and
subtitle's ink within a pixel in sans and serif, that its width follows the
logo's shape and that `Solid` keeps a solid block while leaving a faint stray
pixel out. It checks that the menu is drawn over the corner of a page with
nothing else on that page touched and that a turned tablet has the page under it
drawn again without being shown alone. It checks, in both layouts and for menus of
two and three buttons, that the menu buttons, the story areas and the choice buttons sit inside the
frame with none overlapping another, for a full large grid, a full dense
grid and a list longer than it, with a note beneath Back still inside the
frame and dense labels at no less than the reading size. The About screen's
text ends above its Back in both layouts with no line cut or too wide, shrinking
where an app names many sources; its
logo is drawn and a licence's text splits into paragraphs at every blank
line. Its loop tests drive `Session` on a fake
screen: the menu answers the button tapped and ignores other taps; a choice
screen ends on a choice, Back, the timeout, the window closing or the run
ending, as does a toggle screen, which draws again on a turn; a toggle
screen fills the box of a choice on, leaves one off empty and draws its
note in red beneath Back only when there is one, inside the frame in both
layouts; a story pages within its pages, draws again on a turn, lets a
refresh run meanwhile and ends on Back, the timeout, a close or a cancel. A
refresh tick shared with the timeout was seen to hang the story test. A tap
within `MenuMargin` of the menu control is on it; one further out is not.

Its story layout tests, in both layouts, keep every picture whole on one
page, inside the body, centred, in its own shape and filling either the
width or its room; a caption is cut to its lines; a picture that could not
be had leaves its caption; a headline needing three lines is drawn whole
and moves the body down, while a huge one stops at four lines with an
ellipsis (with the old two-line limit put back, this was seen to fail).

### The guards bite

`archtest` runs every guard over a tree holding a planted violation and
requires it to fail (the domain reading the clock is planted twice: called,
then taken as a value, which the guard once let through), plus the allowed cases (a test file reaching another
layer, a colour inside the theme). `tests/structural` then runs them over
this module.

`infrastructure/genicon` writes a drawing as a PNG at its size and answers
a failing exit code with a message for a wrong command line, a drawing that
fails, a folder that is not there and a picture PNG cannot hold. `FromLogo`
scales a logo down to the icon's side with its transparent corners kept and
refuses a logo smaller than the icon or one that is not a PNG.

`testkit.Golden` passes a pixel within the rounding and fails on a pixel
changed beyond it, a frame of another size, a missing golden and a golden
it cannot read or write.

## What the tests never do

They never reach the network, the tablet or AppLoad itself.

## Running part of the suite

```powershell
go test ./domain/...
```

```powershell
go test -race ./ui/screens/
```

---

[ARCHITECTURE.md](ARCHITECTURE.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
