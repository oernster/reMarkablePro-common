# Architecture

Why it is so, with what each choice costs, is in [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure` | `tests/structural/structural_test.go`, running `archtest` (boundaries) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home per colour: `ui/theme` | `archtest` (colour home) |
| I-4 | No user-specific data: no postcode, no email address | `archtest` (no user data) |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | `archtest` (line counts) |
| I-6 | Every guard can fail | `archtest/archtest_test.go` plants a violation for each and requires a failure |
| I-7 | `VERSION` holds a version, never nothing | `archtest` (versioned) |

The apps run the same guards over their own trees, naming their own module,
so the layer rule holds across an app and this module together: an app's
domain may not import this module's infrastructure.

## 2. Packages

Module path `remarkablepro-common`.

```
domain/news               Feed (with its publisher), Same and its checks, Headline, NewestFirst(By), Told (no story twice), IsWebLink
domain/place              where a dashboard is (Place), which warnings its country gets (ProviderFor), a UK
                          place's Met Office region (MetOfficeRegion)
domain/freshness          when data has grown stale: StaleAfterCycles, Stale
domain/version            two versions of a program compared by their numbers (Compare)
domain/text               FitWords, WrapWords, BreakWords (a word wider than its line, split)
domain/choice             things turned on and off, kept as the names off; the last one on stays (Usable, Toggle, On)
domain/letters            finding by letters: Fold (small letters, no accents, a letter such as æ as the two it is
                          entered by), Find (by the start of any word), Entered (what typing makes of a line)
domain/dates              Date, a day with no time or zone; Turn, which of many has its turn on it; Century, that
                          of a year; Since, the days between two; Pace, a line of time that gives some years more
                          room than others
domain/cited              the words, sources and pictures of others that an atlas shows
domain/keyed              a list of things that are found by their IDs; Names, a set of them kept as one string;
                          Into, one more put among a few of them
domain/outlines           a mechanism as it is drawn: its Parts as filled outlines at a Stage of its motion, with
                          whether two of them lie over each other (Clash)
domain/cutaway            a thing cut open, stage by stage: its Surfaces with a colour and a Pattern (or a role of the
                          app's own), its Lines by a style, its Labels, the Box it takes
domain/geography          a map whatever is told on it: the Rings round its lands on one grid, what a Land holds, what
                          of it is in a box, a place on it for a mark (Inside); the Extent mapped, a View of it and the
                          Frame that turns places into pixels
domain/countries          the countries of the world on such a map (Outlines): which is at a place (At) or near one
                          (Near), where the main part of one is without its lands across the sea (Main); the same map with
                          the lands that have letters of their own apart from their countries (Apart)
domain/surface            the two layouts, Landscape and Portrait; Drag, a finger or pen from its touch to its lift
domain/article            an encyclopaedia's article: Topic, its Parts and Pictures with their credits, Entry (its line
                          in a list); WithoutAside and Drawable, the words left out as it is shown
domain/figures            a number as its source writes it, digit for digit
domain/hues               where each colour of the light we see begins among the wavelengths
domain/passage            sentences of an article with its revision
domain/ink                handwriting: nine pens and how wide each draws; strokes moved, resized, turned and made
                          straight; a Page of layers with what is rubbed out or circled; a Book of pages; the first line of what is
                          written, for a row of a list (FirstLine)
domain/solid              where the atoms of a crystal or a molecule are: a Cell of any shape with its volume, density,
                          system and neighbours (Around); a named Structure; the Model of balls, edges and joins
                          that either is drawn as; Agrees, a density held to its published range
domain/told               what is told of a thing beside its words: an Aside, a Fact, a Figure, a Ref to another thing
domain/gallery            the photographs built in, by their IDs
domain/harvests           what a country grew year by year with the flag of each figure
domain/molecules          a molecule's atoms and bonds as they lie on a page
domain/almanac            everything an app tells of a subject: Things, Moments, People, Recipes, Patents, Warnings and
                          Foods, each found by a Ref, with what is wrong among them (Faults)
domain/kitchen            a recipe's amounts made more or less in the units they are printed in (Made, Scaled), by weight or in
                          pieces (Weighed), what a mix holds (Mix), a temperature on three scales
domain/dials              what the reader of a laboratory sets: a Dial with its limits and steps, a Rack of them, a Set
domain/record             what a reader writes down of their own: an Entry of a sort its app names, with its Fields, its
                          ingredients (whole or ground where an app asks) and its log of temperatures; each change answers another entry
domain/hand               the strokes of a plain hand, for sample words that look written (Lines)
domain/played             a game of any kind played at one tablet, as it is kept: who sat where, what was chosen, every
                          move in the game's own words and how it ended; seats left empty and teams
domain/gameclock          the clocks of such a game: how much time each seat has and what a move costs it, with time added,
                          a wait that costs nothing, periods and stretches
domain/rating             a local rating of players, worked out from the games of one tablet alone
application/logging       the Logger port
application/credits       who made what an atlas shows, in words: the line under a page (Line), a source under its words
                          (Source), a picture's (Picture), those of About these figures (Sources), what several
                          sources give one page (Shared); which article is about a thing (Article); a museum's object
                          with its photograph (Object)
application/atlas         what an atlas's desk does whatever it is of: the page showing, moving, bookmarks, what is
                          written about each thing, the search's names, the sources (Desk, State); the words every atlas
                          says; what choices, rows side by side and a figure between arrows hold (Option, Compared, Stepper); Topic, a subject as an app hands it over; a map of the
                          countries with a number on each (MapChart) and the country a tap opens; what a list of a
                          museum's objects says (Exhibit), choices ordered under a Heading, what happened under its
                          lines of time (Times), the pages one leads to (Ways), names cut to a length (Shortened), where a copy is (Copied);
                          where the things of a collection were made (MadeOn, MadePage)
application/notebook      pages written by hand as an app uses them: the tools in hand, what the pen does with
                          each, undo, selection, saving beside the writing
application/leaves        an app of pages that are described, not drawn: a Book answers a Leaf for each Link; its blocks,
                          marks and charts; the desk over them (Open), with the dials as they were left
application/compendium    the pages of an almanac as leaves: one of a thing, lists, the line of time with its moments,
                          people and patents, a recipe, the experiments of a kitchen (Laboratory)
application/journal       dated entries of an app's own kind (Entry), the latest first: kept, changed, removed with their
                          notebooks, copied as a table; the words that say what came of it
application/diary         the reader's own entries in an app of leaves (Open): begun, written by pen or keys, chosen from a list,
                          deleted after asking; recipes with their batches and costs, a few entries side by side, copies out and
                          in; the pieces an app builds pages of its own with; an app's own words for what a recipe makes (Recipes)
application/stamp         how dates and times are written; the update line, Updated
application/story         Source and Pictures (the ports), Part, Block, View, Waiting, Compose
application/reading       articles fetched once, kept with their pictures (Stock) and worded with their credits
                          (Word, Entry); the ports and the network's pace
application/lookup        a place from a postcode, a name or coordinates (Find): the places found (Candidates), then
                          one with its time zone and warnings (Settle); the ports it asks
application/published     whether a build may go on a tablet: never one later than the published version (Allow)
application/gamebook      the players of a board game with the games they played; results, figures and ratings are worked
                          out from the games, never stored beside them; sample keeps them in memory for tests and pictures
application/sitting       a game being played: its clocks, taking back, giving up, pausing; whatever is done is saved before
                          it is shown; an app's own rules (Rules) say whose turn it is, what lost time means and when
                          no clock runs
application/gamedesk      what every board game's app does the same (Desk): its pages, what it remembers, players, names,
                          lists, seats and questions; an app adds its own acts from Own, its pages from OwnPage;
                          sample runs an app over stores in memory for tests and pictures
application/catalogue     the category screens: "My feeds" first, names, the one in use
infrastructure/markup     the words out of HTML: Walk, Find, Attr, HasClass, Text, Fragment
infrastructure/feeds      the RSS parser (Fetch; FetchChannel with the feed's title, each item's Media RSS
                          pictures and full HTML), Headline, News, the built-in Catalogue with publishers;
                          Entry and Listed, a feed as a settings file's "feeds" key lists it
infrastructure/article    story.Source: a story's paragraphs and pictures from its page
infrastructure/picture    story.Pictures: a picture fetched (Bytes) and decoded within Limits, the
                          Standard ones or an app's own
infrastructure/pace       an HTTP transport that parts requests to one host, waits out a short refusal and leaves a
                          longer one alone
infrastructure/wikipedia  reading.Source: an article from one request for its words and one for its pictures, equations
                          from their MathML, a map or a drawing in another language left out; At reads one at a
                          revision; Survey checks many titles; Holds checks
                          sentences against an article word for word, Check those of many passages against
                          their revisions, Tell shows the ones to pick from; Pinned, articles at one revision
infrastructure/wikibox    Wikipedia's wikitext at recorded revisions: its templates, its boxes of figures and its
                          sentences, for a command that makes an app's data (Pages, Named, Plain, Check)
infrastructure/packing    the one format built-in data is written and read in (Writer, Reader): counts capped; a list
                          kept by hand as JSON (List)
infrastructure/pinned     a published file read only as the version its SHA-256 names; for the commands that make
                          an app's data, never an app
infrastructure/sources    holds what is built into an atlas to its sources: articles at a revision (Wiki, Check), a
                          phrase in any document (Plain, Stands); makes its photographs in two sizes, whole or a part (Shoot); the
                          parts and the clients of such a command (Run, Clients), the whole of one over a folder of
                          answers (Holding, Command) and its tables of credits (Credited); never in an app
infrastructure/photographs  the two files of each built-in photograph, by its key (Name, Read)
infrastructure/compendium an almanac read from its files (Read, File) and held to its sources (Quoted: Told, Credits, Parts)
infrastructure/clock      the tablet's day (Today); one that stands still, for pictures (On)
infrastructure/rings      a map's rings in a file of built-in data (Pack, Unpack); for the commands that make one, the
                          lands of a published GeoJSON file put on the grid, each different ring once (Table,
                          Features, Collect)
infrastructure/countries  the map of the countries built in (Load), from Natural Earth at a version its SHA-256
                          names; made by cmd/packcountries (Make), which draws Crimea as part of Ukraine
infrastructure/cif        a file of the Crystallography Open Database read into a solid.Cell with who published it
                          (Read); one whose own notice does not place it in the public domain is refused; for the
                          commands that make an app's data
infrastructure/freepicture  the pictures built into an app from Wikimedia Commons: which licences allow it (Licence), one
                          fetched and made smaller (Maker), its line in the table of credits (Credit; CreditAt for a museum's); never in an app
infrastructure/answers    what a server answered kept in a folder for such a command to run again
infrastructure/library    reading.Library: the kept articles, a file each, with an index
infrastructure/shelf      the four adapters above and below put together over one folder (Open);
                          with the paced client for an app that asks Wikipedia for more (OpenAsking)
infrastructure/statefile  what an app remembers, one versioned JSON file; one that cannot be read is moved aside;
                          a file of the reader's own (NewOwn), which is never written over while the one before it cannot be moved aside
infrastructure/launch     an app's start under AppLoad: its folders, its log, its window (Start), its handwritten notes with
                          the pen connected (Session.Notebooks); the marker itself for an app that measures it (Session.Written)
infrastructure/kept       pictures fetched once and kept in a folder as sent (Pictures); Prune removes those no
                          longer wanted
infrastructure/atomic     a file written whole or not at all
infrastructure/gamefiles  the players of a board game in one file and each game in a file of its own (In); one that is
                          damaged or against the game's rules is set aside; Kept, all that such an app keeps in one folder
infrastructure/jsonkey    top-level keys of a JSON settings file rewritten in one write, the rest kept (Set, SetAll)
infrastructure/postcodesio  a UK postcode at postcodes.io, also the one nearest a point
infrastructure/zippopotam  a postcode of any other country at Zippopotam.us
infrastructure/geocoding  Open-Meteo's place search and the time zone at coordinates; its addresses
infrastructure/placesearch  the lookup on its real services (Services); a line of typing searched (Search) and
                          InkBoard's settings made for the place chosen (Settings); on a computer, never the tablet
infrastructure/boardsettings  InkBoard's settings file for its other writers: the keys of a place (Keys), a whole new
                          file with what it starts with (New)
infrastructure/webjson    a web service asked for JSON: body capped, status checked, a 404 told apart (Get; GetWithin for
                          longer answers)
infrastructure/publishedlist  the list of the apps as published, the one InkFoundry installs from (Read)
infrastructure/qtfb       the AppLoad qtfb screen client: frames, taps, turns; drags too for an app that asks; for
                          one that is written on, the pen's movements, parts of a frame and the ultra fast mode
infrastructure/notebooks  handwritten pages kept, a file for each thing written about under a name the app gives; a
                          damaged one is set aside; ByNumber names them by the numbers of a journal's entries
infrastructure/records    a diary's entries in one file (At) and its copies, a folder for each day (CopiesIn): a copy that is
                          not whole or not the app's is refused with the place of its fault
infrastructure/table      a journal's copy, a CSV file, written whole and read back (File)
infrastructure/strokes    ink as the files that hold it have it; as lines a web page can draw (Lines)
infrastructure/webcopy    what a reader recorded as one web page that needs nothing but itself, handwriting drawn (Copies);
                          its data read back (Read)
infrastructure/marker     the pen's pressure, tilt and eraser end, read from its own device (Open, Nib);
                          every reading with its time while one is followed (Follow)
infrastructure/awake      the tablet kept from sleeping while work is under way (Keeper.Hold), by a wake lock the
                          kernel ends after 30 s unless it is renewed; woken when a wait ends (Keeper.After)
infrastructure/runtime    the clock, the capped log, KeepStderr
infrastructure/genicon    writes an app's launcher icon (Run): its logo, scaled (FromLogo)
infrastructure/pngfile    a picture a command draws written to a file (Save); the whole command that draws an app's
                          pages (Command)
ui/theme                  black, white, red and the other pure hues the panel shows vivid; On, the black or
                          white with the higher contrast on a colour; the inks a notebook writes in;
                          Tints, the colours of a map's countries by how many things each has
ui/canvas                 drawing: shapes, panels, text in DejaVu Sans (regular, bold) and DejaVu Serif;
                          Within draws a frame laid out for the whole image smaller, at a scale from an origin
                          (bold, italic), the fonts embedded; Fit, a picture cropped to its space (FitFrom keeps more of its top),
                          scaled along its rows on every core;
                          Inside, the size that shows it whole; Centred, drawing about a box's middle; Has, whether
                          the fonts hold a letter; Over, more drawn on a frame already drawn; Together, work shared
                          between the cores, with Strips to share a frame out; Shared, shapes drawn into
                          eight strips at once, the same pixels whatever the machine
ui/plot                   many-sided shapes filled and outlined quickly, in bands on every core (Band); a map's rings as a
                          frame draws them (Trace), the mark of a place (Mark), names where their lands are widest (Names), the place
                          in a shape for a number to stand (Middle); a map of countries each in its colour (Countries),
                          one of them gone round (Encircle)
ui/album                  an app's built-in pictures at the sizes they are drawn, a page's scaled side by side
ui/spots                  a frame being drawn that keeps the places answering a tap and the words that were cut
ui/writing                a notebook on the screen: where a page and its tools sit (Geometry), how they are drawn
                          (Painter) and the loop that writes on them (Pad); Inking, the pen's part of it alone;
                          boxes on an app's page, one of which may measure the pen (Traced)
ui/atlas                  what every atlas's screens share: where it sits (Geometry), what a tap asks for (Act, an app's
                          own from Own), the frames of the menu, lists, search, notes, articles and every figure of a
                          thing (Painter), the head, foot, words, rows, buttons and
                          dashed lines of a page of an app's own (Sheet), its strip of buttons and
                          the turning of its lists (Button, Place), whole passages that take what
                          room there is (Passage), everything held of a thing (Sheets) and its
                          photographs with their credits (Photographs), small ones side by side at one
                          height (InRows); a stage cut open in its patterns (Cutaway, CutawayIn); a line of time that a finger can use
                          (Axis), choices under headings (Options), things side by side (Compared), a figure
                          between its arrows (Stepper), words beside a picture and then under it (Flowed), a
                          place that leads on (Linked) and a row of those under See also (Leads), a mechanism's stage in
                          its place (Works), a museum's record row by row (Record), a few things side by side under
                          their photographs (Abreast), one asked for out of many (Picking), what happened under lines
                          of time, its dots joined where they would meet (Times, Paced), the list of a collection
                          with its choices (Collected), the card of the day (FrontDay), an arrow along a line of points (Way), a numbered part (Numbered); a map of the
                          countries filled (Mapped), numbered (MapNumbers), one with a thick line round it
                          (Encircled), a part of it framed (Part) and the key to its colours (TintKey); every
                          country numbered, the number beside it where there is no room on it (NumberEvery);
                          the page of where a collection's things were made (Made)
ui/leaf                   leaves measured and drawn on an atlas's frame (Painter, Shown); what a tap on one does; the
                          loop of an app of leaves (Run); a front page with room for one tile more than its grid
ui/atlas/loop             the run loop of an atlas over its desk, its painters and its own pages (Pages)
ui/atlas/shots            a desk that keeps nothing, for the pictures an atlas is shown by; a diary's entries, written by hand (ByHand)
ui/scrawl                 sample words written by hand, for the pictures an app is shown by; the same as lines (Lines)
ui/keys                   keys on the glass: Board lays them out, Draw draws them, Pressed says which, Typed shows the line
ui/gamepage               the page every board game draws on: its head and foot, choices, tools, the seats with their
                          clocks and the signs on it
ui/gameroom               the pages that are the same in every board game's app, drawn from what its desk gives (Painter):
                          front, table, new game, games, players, names, looks, lessons; Both, the painters of the two
                          layouts; shots, a sample of each page for tests and pictures
ui/gameloop               the run of such an app: turns, taps, the pen, the clock and a search beside them that can be
                          halted; a fault in a search is told on the page
ui/screens                the shared screens: geometry, painting, the loops
ui/solids                 a solid.Model drawn inside a box from a corner, square on or along an edge (Look.Draw), in an
                          app's own colours; Ball, an atom for a key; Turned and Fit for an app's own drawing of a cell
ui/reader                 an open article: Loader reads its pictures beside an app's run loop, Article lays it out for
                          each layout and turns its pages, Page draws one; Fetcher fetches the one asked for beside the
                          run loop, giving up the one before
archtest                  the structural guards, for this module and the apps
                          (Check); Offline, for an app whose command may hold nothing that opens a connection
testkit                   a test HTTP server recording what it was asked; Golden, a frame checked
                          against its golden image (-update redraws it); Screen, a fake screen that
                          taps, drags, turns and closes; Frame and Sees, frames told apart by words; Holds, a
                          count of what holds it awake; Web and Library, a stand-in Wikipedia and shelf;
                          Notebooks, kept in memory, Numbered for a journal's; Table, the last copy made; Kept, a store in memory; Places, where the last frame drawn
                          answers a tap; Goldens, every page of an app; Picture, a plain one; Log;
                          Games, those of a board game kept in memory with a Clock that a test moves
testkit/atlaskit          an atlas under test: its frames say what was drawn (Saying), a tablet to tap it on (Rig),
                          its pages held to their words and places (Fit), what is wrong with
                          words and photographs built in (Faults, Unfit, Untidy); the dates of a timeline that stay
                          (DatesStay); small is an atlas made up for the tests here
testkit/deskkit           a board game's app under test: every page held to its words, places and golden image
                          (EveryPage), the whole app on a screen a test taps (Runs); a small game made up for the tests here (Toy)
testkit/sourcekit         a folder of kept answers for testing the command that makes an app's data
testkit/leafkit           walks every tap of an app of leaves, drawn in both layouts (Crawl) or not drawn at all
                          (Walk); what a page says in words (Says); a reader who taps, types and writes (Reader); sample,
                          larder and ledger are three such apps made up for the tests here
cmd/maydeploy             asked by the deploy scripts before they copy anything: fails for a build later than the
                          published one or where the list cannot be read; an app not on the list may go
cmd/packcountries         makes the map of the countries from its published source
tests/structural          runs the guards over this tree
```

### 2.1 The shared screens (`ui/screens`)

| Part | Does |
|---|---|
| `Geometry`, `For` | where the menu buttons, choice buttons and story areas sit in a layout, for a menu of any number of buttons; a list of more than `ChoiceSlots` (8) takes the dense grid, a column more, shorter rows and labels at `ChoiceDensePx`, up to `DenseSlots` (15) |
| `Painter` | draws the menu, a choice screen, a toggle screen and a story page from labels the app gives, so each app keeps its own wording |
| `Toggler`, `Toggles` | a toggle screen: a choice screen whose choices are each on or off, a box filled with a tick when on, then Back and a note in red beneath; an app that shows one gives a `Toggler`, so the others need not draw it |
| story layout | splits a story into pages by height: a line of text, the gap between blocks, a picture with its caption kept whole; a picture as wide as the body allows while it fits a page with its caption; a headline wrapped in full up to four lines, each line past the geometry's `StoryTitleLines` moving the page under it down; a heading kept with what follows it; a picture on its way keeping its place (`Block.Size`). `LayStory` lays a story out once, `LaidStory` draws a page of it and `StoryLayout.Holds` says which page shows a picture |
| `Painter.Fault`, `Painter.PageBar` | a screen that says what went wrong in words, the menu button on it; Back, Previous, Next and the page count, for an app's own paged screens |
| `MenuRows`, `Painter.Menu`, `Showing` | the corner menu: a panel of rows over the lower right corner of a page, which stays in sight; `Showing` remembers the page an app last showed so that the menu opens over a copy of it at once, drawing it again only for a turned tablet |
| `MenuControl`, `MenuHit` | the three bars of the corner menu button; a tap within `MenuMargin` of them is on it |
| `BannerLogo`, `BannerLine`, `Solid` | where an app's logo sits beside its banner or masthead: as tall as the text as drawn (measured from the strings' own ink with the canvas's `StyledInk`), as wide as the logo's shape; `Solid` trims a logo to the part at least half opaque, kept on `About.Mark` |
| `Foot`, `Painter.FootCells` | the row of controls along a page's foot, each a sign beside its label, spread evenly; the one in use marked |
| `Button`, `ButtonOn`, `Boxed`, `Arrow` | a labelled button, the same filled in while it is chosen, its box alone, an arrow to another page, grey when it leads nowhere |
| `Lines`, `Wrapped`, `HouseSign`, `GlassSign` | words wrapped into a place; the signs of Home and Find |
| `Geometry.Paged`, `Pages`, `OnPage` | a story's areas moved to sit above such a foot; which rows of a list are on which page |
| `Strokes`, `Dashed`, `Dot` | lines of one width, a line in dashes that run on round its corners, a place marked on a drawing |
| `IconSize` | the side of an app's AppLoad launcher icon, 512 px as AppLoad's own apps |
| `About`, `Info`, `Files`, `NewInfo`, `LicenceView` | an app's About screen (its name from its AppLoad manifest, its logo, its version from its embedded `VERSION` file, the author, the copyright and `Credits`, the open source projects every build ships, each with the licence read from its own file, then the sources an app names in `Files.Credits`) and its licence read page by page like a story, with the address it is published at on the date line |
| `Session` | runs the menu, a choice screen, a toggle screen, a story page, About and a licence (drawn once, since nothing more is fetched for it) on a `Screen`; `MenuWith` is the menu whose About and Licence come back to it on their Back: draws again on a turn, reads taps against the geometry of the layout now showing, ends on a choice, Back, the timeout, the window closing or the run ending |

An app draws through its own painter, which satisfies `Drawer`: its menu
labels, its story's Back label, its own geometry beside the shared one
(`Shared`). The loop never knows which app it serves.

### 2.2 Drags

`qtfb.Screen` always reports a tap where a finger or pen lifts. An app that
calls `Drags(least)` gets a lift at least that many pixels from its touch as a
drag in place of a tap. The app decides what a drag is worth where it began: one
over a button counts as a tap where it lifted. AppLoad keeps a downward pull
from the top 100 pixels for itself.

### 2.3 Writing

An app that is written on calls `Write(true)`. The pen's movements then go to
`Pens()`; a finger still taps, while two or three together go to `Hands()`. Taps by a
hand that is writing are left out: a touch just after the pen moved or while it does. A
hand at rest or a lift AppLoad never told of does not stand in the way of a later finger.

AppLoad gives every movement the same pressure (measured), so `Held` takes a function
that answers the marker's own. `marker.Marker` reads it beside the interface, which
keeps the device open too. If it cannot be read, then `Nib` answers a plain one.

An app that measures a line asks the marker to be followed: every reading then comes with the
time the device gave it. A box of `ui/writing` that is `Traced` starts that as its page opens and
ends it as the page is left, so nothing is read elsewhere.

`ShowPart` packs and shows only part of a frame. `Quick(true)` asks for the ultra fast
mode, in which ink keeps up with the pen. AppLoad reads nothing for a second from the
connection that asks for a mode (read in its source, measured), so the client asks by connections of
their own beside the one the frames go by: no frame waits for a mode. An app still changes it only as the
pen is first put down or a page is left, since the whole window is drawn again each time (measured). Ink
taken away is best shown a few times a second: told of every movement, the fast mode
leaves bits of it behind (seen).

InkFromage, InkGem, InkMatter, Scribarium and WildFolio write in the same notebook: `application/notebook` holds what a
tool does, `ui/writing` the page and its loop. An app opens one with a name and a place to
read and write it; `Pad` runs until the page is left. Only the part of the page that
changed is drawn again, from the strokes themselves.

### 2.4 Reading Wikipedia

`shelf.Open` hands an app everything `reading.Stock` needs, so every app but InkBoard and
Inkquirer, which show no article, fetches, keeps and shows one by the same code. The wording around it stays with each app.

### 2.5 Following the tablet's turn

AppLoad keeps one surface for the life of a connection and reports a
rotation code on connecting and on every turn. `qtfb.Screen` records the
code, answers the layout it means through `Layout()` and signals on
`Turns()`; `qtfb.Pack` turns each frame against the code so the picture is
upright; `qtfb.ToFrame` turns taps back the same way. The mapping is the
one measured on the tablet (2026-12-21).

### 2.6 An atlas

InkGem and InkMatter are atlases, as are most of the apps: a front page of tiles, subjects of pages with a head and a
foot, bookmarks, a search, notes, every figure of a thing, its article. All of that is here.
An app gives:

1. a page (a struct that says which subject it is on and where in each) and a
   `atlas.Topic` for each subject, which its desk hands to `atlas.Open` in a `Seam`;
2. a painter that embeds `ui/atlas`'s, with the frames of its own pages drawn on its `Sheet`;
3. `loop.Pages`, which draws what the desk is on and answers the taps that ask for acts of
   the app's own.

The desk keeps the app's page by pointer, so a page of any shape is saved as the app's own
JSON. A bookmark is mended by its topic before it is shown, since a later version may no
longer have what it was of.

`Desk.Unwrite` removes the notebook of a key with all the desk holds of it, so that a
journal whose entries are pages of an atlas can take one out: its app hands `journal.Open` a
`Notebooks` that turns an entry's number into its key.

### 2.7 An app of leaves

InkCacao, InkFudge, Infusica, InkBread, InkKernel and InkWhisky draw no page of their own. Each gives a `leaves.Book`: its subjects, its
dials and a `Leaf` for each `Link`. A leaf is its title, whose its words are and its blocks: in
columns for landscape, one under another for portrait. `ui/leaf` measures the blocks, shares the
room between them and draws them. What does not fit, a letter the fonts lack and a word cut
short are all told in `Drawn.Cut`, which `leafkit.Crawl` holds to nothing on every page that a
tap can reach.

Most of what such an app holds is an `almanac.Almanac`: things with words, moments, people,
recipes. `application/compendium` makes the pages of those; the app adds the pages that are its
own. It can hand over what its book needs beyond them: headings and asides within a recipe,
facts of its own beside one and its own way of crediting.

Find looks through the names first, then further names an app gives for a thing and last the
words of its pages. An app whose loop is told so (`Asks`) also offers to look the words up in
Wikipedia; nothing is sent before that is pressed. A book that answers `FindTitle` heads the
search in its own words.

### 2.8 A map

An app gives a `geography.Extent` (the edges of its map, how it is squeezed, how far it
zooms) and its `Rings`. `Extent.On` makes a `Frame` of a view. `plot.Trace` turns the rings
of each land into a shape of pixels, `plot.Bands` shares the map between the cores and each
`Band` fills and outlines the shapes in order. `Fill` answers the longest run inside each
shape, which is where `plot.Names` writes its name. What a land is and when it was one is the
app's own: InkEpoch's years stay there.

The countries of today are here, since seven of the apps show them.
`countries.Load` answers their `Outlines`; an app adds a `MapChart` with how many things each
country has, `Tints` that say what each colour stands for and draws it with `Mapped` and
`MapNumbers` on its `Sheet`. `MapChart.Tapped` says which country a tap opens. The code of a
country too narrow for its number is answered (as is one with no room left for it) so that the
app can list it in words.

## 3. Decisions

| Decision | Chosen | Over | Because |
|---|---|---|---|
| Sharing | a sibling module reached by `replace` | a published, versioned module; copying the code into each app | apps by one author change together; a version per change would be ceremony with no reader |
| Rasteriser | `golang.org/x/image` pinned at the version the dashboard's golden images were drawn with | the newest | a newer version can move pixels; the goldens hold the drawing still |
| The guards | one package, `archtest`, called by every structural test | a copy per repository | a rule held in two places drifts; this way a guard proved here holds everywhere |
| Screen wording | each app's own labels passed to the shared painter | fixed labels | the dashboard says "Back to the dashboard"; the newspaper says "Back to the paper" |
| Build and deploy | `build-app.ps1` and `deploy-app.ps1` here (with `.sh` twins for macOS and Linux), each app's `build.ps1` and `deploy.ps1` (and `.sh` twins) a call naming the app | a copy of the steps in each app | the steps are the same but for the app's name and settings folder, as the gate's are |
| AppLoad after a restart | `autostart/start.sh`, a service of its own that starts xovi when `/home` is mounted, watches the interface and puts the stock one back after a crash | starting it from the triple press's service; xovi loaded from the interface's first start | its service restarts itself, which would start xovi again; `/home`, which holds xovi, is still locked when the interface first starts (measured) |
| Starting an app | `launch.Start`, used by every app but InkBoard and Inkquirer | InkBoard's and Inkquirer's own start code | those two work and were left as they are; they take only the folders from it (`launch.Dirs`) |
| The atlases' shell | a generic desk over the app's own page type, with a topic for each subject | one page type for every atlas; a copy in each app | each app's page is a plain struct whose saved bookmarks stay as they are; a fix to the shell reaches both |
| Test helpers | the golden check and the fake screen in `testkit`, shared | a copy in each app's tests | both apps check frames and drive a screen the same way; a fix to one copy would miss the other |
| Crystals | `domain/solid`, `infrastructure/cif` and `ui/solids`, moved here from InkMatter | a copy in InkGem | both draw cells from the same database; a named `Structure` keeps its own exact places, since rounding the cosine of 90° changed which of two balls at one depth was drawn first (measured) |
| Maps | `domain/geography`, `infrastructure/rings` and `ui/plot`, moved here from InkEpoch | a copy in the next app with a map | both fill the same kind of shapes; the edges and the zoom are the app's to give |
| The countries | one file built into this module, moved here from InkFromage | a copy in each app | seven apps show the same countries; a border put right is right in both |
| Crimea | drawn as part of Ukraine | the source, which draws who holds a border | the United Nations has it so; `countries.Told` holds the words an app says it with |
| Pages described as data | `application/leaves` with one painter, `ui/leaf` | a layout, a painter and a desk method for each page, as the earlier atlases have | two apps of about fifty kinds of page each came at once and four more followed; a page that is data is laid out, drawn and tested in one place |
| Journals | a generic store over the app's own entry type | one entry type for every app; a copy | what an app writes of a thing is its own; WildFolio's file stays as it is on readers' tablets |
| Serif faces | DejaVu Serif 2.37, the release of the embedded Sans | another family | the newspaper's masthead and headlines are serif in its mock-ups; one family keeps the two faces' metrics alike |

---

[TESTING.md](TESTING.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
