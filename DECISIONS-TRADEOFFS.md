# Decisions and trade-offs

The deliberate choices every reMarkablePro app rests on: what was chosen, what it costs and why. Each app
records its own in a document of the same name; what they share is here once. Detail lives in
[ARCHITECTURE.md](ARCHITECTURE.md).

## The family

**One shared module, no published library.** The apps reach this code as a folder beside their own rather than as
a versioned package or a copy in each. They change together and cannot drift apart. A change here reaches every
app at its next build, so all their checks have to run after it.

**What two apps need lives here; what one needs stays in that app.** The module grows from real use rather than
from guesses. A piece is moved after the fact, when its second user appears.

**Go, one program per app, no C code.** An app is one file to copy to the tablet, built the same on Windows, macOS
and Linux. Drawing, handwriting and the screen's own protocol had to be written here instead of taken from a
toolkit.

**One tablet.** Everything is written for the reMarkable Paper Pro in developer mode. Its sizes, colours and pen
can be used to the full; no other model has been tried.

**Apps under AppLoad, not a replacement for the tablet's own software.** The stock interface and the documents
stay as they are and an app is a window over them. The tablet has to be put in developer mode, which erases it.
Two community projects have to keep up with its software updates.

**Not a business in disguise.** The apps are free, with nothing held back behind a donation. The code is GPL-3.0; a
separate commercial licence covers the author's own code only, never the sources or libraries of others.

## The screen

**Pure hues, black, white and grey.** The panel shows a handful of pure colours vivid and turns tasteful shades to
grey. The pages are plainer than a printed design would be. Photographs keep their own colours.

**Colour never alone.** A word, a shape or a pattern always says the same thing. That takes room on the page.

**The layout follows the way the tablet is held.** There is no setting for it. Every page is designed, drawn and
checked twice.

**Pages, not scrolling; no animation.** The panel takes about half a second to redraw a page in full
colour. A long list is turned a page at a time.

**Words large enough to read at arm's length.** Fewer of them fit, so a full subject takes more pages.

**The panel's full-colour mode for reading, its fastest for the pen.** Ink keeps up with the hand. The whole page
is drawn again when the mode changes, so it changes only as writing starts and as the page is left.

**A mode is asked for beside the pictures, not among them.** AppLoad stops listening for a second to whatever asked,
so the asking has connections of its own and no page waits. It holds a few more connections open while it does.

**A button that leads nowhere is not shown.** Every button does something. Pages of the same kind can differ by a
button; only arrows and steppers turn grey at their end.

**The menu opens over the page.** It is a panel over the corner whose button was tapped, not a screen of its own, so the
reader never loses sight of where they are. It hides that corner while it is open; its rows are smaller than a screen
of buttons would allow, though still taller than a fingertip.

**A failure is said in words.** A page that cannot be drawn or fetched says why, with the menu still on it. Each
way of failing needs its own wording.

## Writing

**The pen first, keys on the glass second.** People buy this tablet to write on, so an app that takes words takes
them by hand. Handwriting is kept as ink and never turned into text, so it cannot be searched for a word.

**One notebook for every app that is written in.** Nine pens, a rubber, selection, layers and undo are the same
everywhere. An app cannot have a tool of its own without giving it to all.

**Pressure and tilt come from the pen's own device.** AppLoad passes on where the pen is but not how hard it
presses. The apps read a second source for it; where that cannot be read the ink is plain.

**What is written stays on the tablet.** Notes and journals are files on it, saved as they are written. A copy goes
only where the reader sends it, so a tablet that is lost takes its notes with it unless one was made.

**A damaged file is set aside, never written over.** Nothing a reader wrote is thrown away by a program. They may
find an empty notebook with the old file beside it.

## The network and privacy

**No accounts, keys or telemetry.** Only sources that need none are used, since a key in open source is a published
key. Some good sources are out of reach for that reason.

**Nothing names the reader.** A request says which app asks and no more. No place, address or account of anyone is
in the code; a check looks for them. Whoever answers a request still sees the address it came from.

**Wikipedia one request at a time.** The apps keep to a gentle pace and wait when told to, rather than fetch side by
side. An article with many pictures fills in slowly.

**Articles are kept and shown again without the network.** One opened once can be read anywhere. It stays as it was
fetched, so a later correction is not seen by itself.

**Credit on the page.** Words and pictures carry their author, licence and source where they are shown. It takes a
line of every page that has them.

**English only.** An article leaves out a map or drawing whose words are in another language. Some good pictures go
with them.

**The tablet is woken for work, then let sleep.** It sleeps soon after the last touch and stops every program, so
work under way holds it awake for a short time that ends by itself. Fetching on a timer therefore uses the battery
of a tablet nobody is holding.

## What is built in

**Data is built into the app from recorded versions of its sources.** A command makes it from files known by their
checksum or from an article at one revision. What is built in opens with no network and can be traced; it ages until
a new version is made.

**Sentences are quoted, never reworded, where a source is cited.** Each is checked against its source word for word.
Some read less smoothly than a sentence written for the page.

**A figure stays as its source writes it.** Nothing is rounded or filled in and what is not known says so. Two
sources can give figures of different precision side by side.

**Pictures only under licences that allow them to be passed on.** Each is taken from Wikimedia Commons with its maker
and licence recorded. Better pictures with narrower terms are left out. The photographs make up most of an app's
size.

**One map of the countries, with Crimea drawn as part of Ukraine.** Its source draws who holds a border; the
United Nations' view is followed instead. The map therefore differs from its source at that border.

**Pages described as data where an app has many of a kind.** One painter lays them out, so a page can be checked by a
machine for words that do not fit. Such a page can hold only what the painter knows how to draw.

## Installing

**InkFoundry for most people; scripts for the rest.** Most people never need the source. An app can also be
built from it, which takes a developer's tools.

**A tablet never gets a later version than the published one.** The install scripts read the published list first and
copy nothing if the build is later or the list cannot be read. Installing therefore needs a network even over
the cable. A trial carries the published version's number until its release, so the two look alike on the tablet.

**A small service brings AppLoad back after a restart and gives the stock interface the last word.** It steps aside
after a crash or a software update. After an update the tablet has to be prepared again.

## Engineering

**Layers that point inwards, held by tests.** Rules know nothing of the screen, the network or the clock, so they are
tested without any of them. The wiring is written out by hand.

**Every statement of the rules and the use cases is run by a test.** The screen and the tablet's own devices are
held to no figure, since only stand-ins could reach it there. Leaving one statement untested stops a build.

**Pages are compared with pictures of themselves.** Any change to what is drawn fails until it has been looked at. The
drawing library stays at one version, since a newer one can move a pixel.

**No mocks; every guard is proved.** Tests use real parts or small stand-ins written by hand; each guard has been seen
to fail on a planted fault. That is slower to write than asserting a call was made.

**One set of scripts for every app, in two languages.** Windows has its own and macOS and Linux share the other. Each
change is made twice.
