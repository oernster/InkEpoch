# InkEpoch: Requirements

Appendix C names the test behind each requirement.

## 1. Introduction

### 1.1 Purpose

A historical atlas for the reMarkable Paper Pro. It shows who held which land in
any year from 3400 BCE to 2024 and lets the reader move through place and time
with equal ease, with no network needed for what is built in: the maps, the
cities, the roads, the voyages and the old maps.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

In scope: the map of any year, moving through years, zooming and
dragging, a card for the state tapped, its Wikipedia article, one place's
history, two years compared, finding a state or a city by name, bookmarks,
cities with the figures their sources give, three sets of roads, nine voyages
and a museum of old maps, as an application launched from AppLoad.

Won't this time (later versions), each needing a source checked as closely as
the borders were:

- Events, cultures and religions; the Silk Road and the ways over the Sahara
  (FR-057).
- Map packs, downloads of newer borders and a map of the day.
- Rivers, mountains and coastlines as they were in the past.

Out of scope (decided, not deferred):

- Borders guessed for a year or a place the source does not cover.
- Text written or summarised by AI.
- A web version, a remote settings page and logins.
- Choosing the layout by hand: it follows the way the tablet is held (FR-034).
- Any change to the reMarkable system partition made by this application.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| State | A political entity in the borders' source: an empire, kingdom, republic, city-state, colony or people |
| Record | One state's borders with the first and the last year they hold for |
| Year | A whole number as the source counts it: -31 is 31 BCE, 117 is 117 CE; there is no year 0 |
| Year of change | A year in which at least one record starts; also the year after one ends |
| View | The part of the world on the map: its middle and its scale |
| Unrecorded | Land no record covers in the year shown |
| Kept | Stored on the tablet, readable with no network |
| Card | The panel naming the state, city or place tapped |
| Figure | A number of people a source states for a city in a year |
| Layer | What can lie on the map: the cities, else a set of roads |
| Set of roads | One source's roads, with the years they are known for |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Cliopatria, version 0.2.2:
  <https://github.com/Seshat-Global-History-Databank/cliopatria>, described in
  <https://doi.org/10.1038/s41597-025-04516-9>
- Natural Earth: <https://www.naturalearthdata.com>
- CurioVault: REQUIREMENTS.md, whose article reader this shares
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002
  (colours)
- The approved screens, one per layout: the golden images in `cmd/screenshot/testdata`

## 2. Overall description

### 2.1 Product perspective

A fourth AppLoad application beside CurioVault, InkBoard and Inkquirer, sharing
their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on
xovi, one 1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a
rotation code on connecting and on every turn.

The borders and the drawing, measured on 2026-12-22:

| What | What was measured |
|---|---|
| Cliopatria, contents | 13,246 records. Leaving out 1,742 that only group others leaves 11,504 records of 1,551 states; every group's members cover at least 90% of its area |
| Cliopatria, years | 3400 BCE to 2024 CE; 508 years in which a record starts, of which 23 fall before 1000 BCE |
| Cliopatria, articles | Every state has a Wikipedia page named; 30 states have more than one over their time |
| Cliopatria, overlaps | None at 3,292 covered spots tried over nine years |
| Cliopatria, gaps | Africa and the Americas are thin before 1500. Mexico is unrecorded from 1913 to 1919 and Benin City before 1885 |
| Cliopatria, faults | Five records start or end in a year 0. Its open issues list errors; version 0.2.2 corrects earlier ones |
| Size | 177 MB as published; 1.15 MB as built in, on a grid of 0.02 degrees with each shared border kept once |
| Loading on the tablet | 0.37 to 0.46 seconds for every record |
| Drawing on the tablet | 12 maps, three views in four years, in both layouts, over two runs: 0.20 to 1.26 seconds each |
| Seven colours | One colour per state for all time leaves 12 of 6,258 pairs of neighbours sharing one |

The layers, measured on 2026-12-28:

| What | What was measured |
|---|---|
| Cities | 2,852 with 21,927 figures from 3700 BCE to 2000 CE; the most for one city is 70 and 357 cities have one |
| Roads | Roman 312 BCE to 400 CE; Islamic 801 to 1000; northern Europe 1350 to 1650 |
| Voyages | 9, each sentence held to its article; two ports of the guide have no settled place |
| Old maps | 59; 44 have a sharper copy to fetch, the largest 7,988,919 bytes; no holder is named where the file's page does not prove one |
| Size | 24 MB of pictures and data, the application 38 MB |
| Drawing on the computer that built it | 96 maps, three views in four years in both layouts with each mix of layers: 5 to 16 milliseconds with a layer, 4 to 14 with none. The tablet's times are read with `tests/speed` |

The source the original plan named, Historical Basemaps, was measured too and
turned down. It holds 54 separate years rather than spans; its author has
refused commercial use in writing, though its licence file says GPL-3.0.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named
  "InkEpoch"; its folder is `/home/root/xovi/exthome/appload/inkepoch`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a
  `replace` directive to the sibling folder; a piece a second app needs moves
  there rather than being copied. CurioVault's Wikipedia reader moves there
  for FR-021.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100%
  coverage.
- C-7: The borders are built into the application. A command run by the
  maintainer makes them from a named version of the source, checked by its
  SHA-256. So are the figures of the cities and the roads. Each sentence on a
  voyage or an old map is held to the revision of the article it is from; each
  picture to its SHA-256.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | AppLoad reports where a finger first touches as well as where it lifts, which FR-009 needs. Its source says so | The user, on the tablet | The first build shown on the tablet |
| A-2 | Large areas of pure colour and the grey of unrecorded land read well on the panel | The user, on the tablet | The first build shown on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't.

### 3.1 Functional requirements

#### The map

**FR-001 The year's map** (Must)
InkEpoch shall draw, within the view, the borders of every record whose first
year is not after the year shown and whose last year is not before it.
Acceptance: in 117 CE the Roman Empire is drawn as its record for that year; a
record ending in 394 is on the map of 394 and not on that of 395.

**FR-002 Unrecorded land** (Must)
InkEpoch shall draw unrecorded land in grey and shall say on the page that
grey means nothing is recorded.
Acceptance: Mexico in 1914 is grey; the words are on the golden images.

**FR-003 Colours of states** (Must)
InkEpoch shall fill each state with one of the seven pure hues, the same one
in every year.
Acceptance: the Roman Empire has one colour in 1 CE and in 300; a test counts
the neighbours that share a colour and fails above 12.

**FR-004 Names** (Must)
InkEpoch shall write a state's name on it, the largest state first, where
the name fits its place without touching another name, a button or the card.
While a layer is on, only the largest states are named.
Acceptance: no two names overlap on any golden image; a state left without a
name gives it when tapped (FR-016).

**FR-005 Heading** (Must)
While one map is showing, InkEpoch shall show above it the app icon at the top
left, its name in the middle of the page with "Explore the world through the ages"
beneath it, the year shown as "117 CE" or "31 BCE" and how many states are within
the view.
Decision: the icon, the centred name and the tagline replace the heading drawn on
the mock-ups.
Acceptance: inspection of the golden images; a test measures that no two parts
of the heading touch.

**FR-006 Largest states** (Must)
While no card is showing in portrait, InkEpoch shall list beneath the map the
twelve largest states within the view, each with its colour; a tap on one
opens its card. The key to the cities leaves room for fewer; while roads are drawn there
is no list.
Acceptance: the list for 1279 starts with the Mongol Empire.

**FR-007 Zoom** (Must)
When the reader taps + or −, InkEpoch shall draw the map at twice or half its
scale about the place tapped last, else about the view's middle.
Acceptance: after Rome is tapped, + shows Rome at the view's middle.

**FR-008 Limits of zoom** (Must; the failure path of FR-007)
If the scale is already the whole world's or 32 times that, then InkEpoch
shall leave the map as it is and draw that button in grey.
Acceptance: on the whole world, − is grey and a tap on it changes nothing.

**FR-009 Drag** (Must)
When a finger or pen lifts at least 40 pixels from where it touched the map,
InkEpoch shall move the map by that distance, stopping at the world's edge.
Acceptance: a drag of 300 pixels to the left moves Rome 300 pixels to the left.

**FR-010 Whole world** (Must)
When the reader taps World, InkEpoch shall show the whole world in the year
shown.
Acceptance: from any view the result matches the golden image of that year.

**FR-011 Map credit** (Must)
InkEpoch shall say on the page where the borders come from, their licence, that
they are simplified, where the coasts come from and that they are today's.
Acceptance: inspection of the golden images.

#### Time

**FR-012 Earlier and later** (Must)
When the reader taps an arrow beside the year, InkEpoch shall show the
nearest year of change in that direction in which the map within the view
differs.
Acceptance: with the view on Italy, a change in China alone is passed over.

**FR-013 No further change** (Must; the failure path of FR-012)
If nothing within the view changes in that direction, then InkEpoch shall
stay on the year shown and draw that arrow in grey.
Acceptance: in 2024 the later arrow is grey.

**FR-014 Timeline** (Must)
When the reader taps the timeline, InkEpoch shall show the year at that
point, keeping the view. The timeline gives equal widths to the spans between
3400 BCE, 1000 BCE, 1 CE, 500, 1000, 1500, 1800 and 2024.
A tap within 14 pixels of one of those marks counts as on it.
Acceptance: a tap on the mark for 1500 shows 1500; no tap gives a year 0.

**FR-015 Go to a year** (Must)
When the reader taps Year, InkEpoch shall show a number pad with BCE and CE
and show the map of the year entered.
Acceptance: 3, 2, 3, BCE shows 323 BCE.

**FR-035 Year out of range** (Must; the failure path of FR-015)
If the year entered is 0, before 3400 BCE or after 2024 CE, then InkEpoch
shall stay on the number pad and say which years it holds.
Acceptance: 5000 BCE shows "The atlas runs from 3400 BCE to 2024 CE."

#### A place

**FR-016 Card of a state** (Must)
When the reader taps a state on the map, InkEpoch shall draw a mark at the
place, a heavy line around the state and a card with its colour, its name, the
first and last years it is recorded and two buttons: "Read about it" and "This
place over time".
Acceptance: Rome in 117 CE gives "Roman Empire, 31 BCE to 394 CE".

**FR-017 Card of unrecorded land** (Must)
If the place tapped is unrecorded land, then InkEpoch shall show a card
saying "Nothing recorded here", the year shown beneath it and "This place over
time".
Acceptance: Mexico City in 1914 gives that card.

**FR-018 Closing the card** (Must)
When the reader taps the card's cross or the sea, InkEpoch shall take the
card and the mark away.
Acceptance: the map is then as before the first tap.

**FR-019 Card kept through time** (Must)
When the year changes while a card is showing, InkEpoch shall show the card
for the same place in the new year.
Acceptance: Rome's card in 117 CE becomes the Papal States' in 1600.

**FR-020 This place over time** (Must)
When the reader taps "This place over time", InkEpoch shall list in order
every state recorded at the place with its years, joining records of one state
that follow on; each gap is listed as "nothing recorded". A tap on a line shows the
map of that line's first year with the place in the middle.
Acceptance: Rome's list holds the Roman Republic from 337 to 32 BCE, then the
Roman Empire from 31 BCE to 394 CE.

#### Reading

**FR-021 Read about a state** (Must)
When the reader taps "Read about it", InkEpoch shall show the Wikipedia
article the source names for that state in the year shown, in the reader
CurioVault uses, with its credits at the end.
Acceptance: the Roman Empire's opens at its first page; Back returns to the map
with the card showing.

**FR-022 Article kept** (Must)
When an article has been fetched, InkEpoch shall keep it with its pictures.
Acceptance: it opens again with the network off.

**FR-023 Article that cannot be fetched** (Must; the failure path of FR-021)
If an article is not kept and cannot be fetched, then InkEpoch shall say on
the card that Wi-Fi is needed to read it the first time.
Acceptance: with the network off, the card says so and the map stays.

**FR-036 Article Wikipedia does not give** (Must; the other failure path of
FR-021)
If Wikipedia answers that it is busy or has no such article, then InkEpoch
shall say which on the card.
Acceptance: a refusal says "Wikipedia is busy; try again later".

#### Comparing

**FR-024 Compare** (Must)
When the reader taps Compare and enters a second year, InkEpoch shall show
the maps of both years in the same view, the earlier first: side by side in
landscape, one above the other in portrait, each under its year.
Acceptance: golden images of 1 CE and 500 CE in both layouts; the two maps have
one scale and one middle.

**FR-025 Moving two maps** (Must)
While two maps are showing, InkEpoch shall apply each zoom, drag and tap to
both and change a map's year by the arrows beside that year.
Acceptance: + doubles both maps; the arrow of the second leaves the first's
year.

**FR-026 The same year twice** (Must; the failure path of FR-024)
If the second year is the year shown, then InkEpoch shall stay on the number
pad and say that it is the year already showing.
Acceptance: 117 CE entered from 117 CE shows the words.

#### Finding again

**FR-027 Find** (Must)
When the reader enters letters on the Find screen, InkEpoch shall list the
states with a word starting with them, whatever their accents, each with its
years.
Acceptance: "fran" lists the Kingdom of France; "dai" lists Đại Việt.

**FR-028 Nothing found** (Must; the failure path of FR-027)
If no state or city matches, then InkEpoch shall say so and keep the letters.
Acceptance: "zzz" shows "No state or city has a word starting with zzz."

**FR-029 Show a found state** (Must)
When the reader taps a state in the list, InkEpoch shall show the map of the
year in which it was largest, with the whole of it in view and its card showing.
Acceptance: the Mongol Empire opens with all of it on the map.

**FR-030 Bookmarks** (Must)
InkEpoch shall list the bookmarks, the latest first, each with its year and
the largest state in its view, offer "Keep this map" above them and a cross on
each that removes it; a tap on one shows that year and view.
Acceptance: a bookmark is there after a restart and shows the same map.

**FR-031 Bookmark not saved** (Must; the failure path of FR-030)
If a bookmark cannot be saved, then InkEpoch shall say so on the screen and
log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-032 Where the reader left off** (Must)
When InkEpoch starts, it shall show the year and view last shown, else the
whole world in 1279.
Acceptance: close on Italy in 1500, open on Italy in 1500.

**FR-033 Corner menu** (Must)
InkEpoch shall offer in the shared corner menu, which opens over the page showing: Back, About,
Licence and Close InkEpoch. About credits Cliopatria and Natural Earth.
Acceptance: Close returns to the tablet's interface.

#### Layers

**FR-037 Layers button** (Must)
While the map is shown, InkEpoch shall show a button named Layers under World,
black while any layer is on.
Acceptance: Layers stands on the map in both layouts; it turns black when Cities
is on.

**FR-038 Layers page** (Must)
When the reader taps Layers, InkEpoch shall show a page with a switch for
Cities, a switch for the road set that covers the year shown and buttons to
Voyages and Old maps.
Acceptance: in 117 CE the page offers Cities and the Roman roads as switches.

**FR-039 A road set that does not cover the year** (Must; the failure path of FR-038)
If a road set does not cover the year shown, then InkEpoch shall list it under
"Not for this year" with the years it covers and a button that goes to one of
them, with no switch.
Acceptance: in 117 CE the roads of northern Europe say "Known for 1350 to 1650."
with a button to 1500.

**FR-040 Layers are kept** (Should)
InkEpoch shall open with the layers the reader left on; if the kept choice
cannot be read, it shall open with none.
Acceptance: Cities on, close, open: Cities is on. A spoilt state file: the
map opens with no layer.

#### Cities

**FR-041 Cities on the map** (Must)
While Cities is on, InkEpoch shall mark each city with a figure for the year
shown or the 200 years before it, with a dot in one of five sizes: from 1,000,
25,000, 100,000, 250,000 and 1 million people.
Acceptance: in 1500, at four times the whole world about Paris, London, Paris
and Istanbul are marked.

**FR-042 The age of a figure** (Must)
Where the last figure is 51 to 200 years old, InkEpoch shall draw the dot
hollow; where it is older, no dot.
Acceptance: in 1000 CE Damascus is hollow; London, last told in 100 BCE, has no
dot.

**FR-043 No figure is made up** (Must)
InkEpoch shall never show a figure for a year that no source gives.
Acceptance: a test makes cities from files of figures and finds only those the
files state, each with its own year.

**FR-044 Key to the cities** (Must)
While Cities is on, InkEpoch shall show under the map the five dots at the size
drawn, what hollow means and how many of the cities in view are drawn.
Acceptance: the key's dots measure the same as those on the map.

**FR-045 Cities too close to draw** (Must; the failure path of FR-041)
If a dot would touch another or a name, then InkEpoch shall leave the smaller
city out and say "zoom in for more" with both counts. The largest cities take
their places before any name.
Acceptance: the whole world in 1500 says that 82 of 850 are drawn in landscape.

**FR-046 A year with no city** (Must; the other failure path of FR-041)
If no city in view has a figure of the last 200 years, then InkEpoch shall say
"No figures for this part of the map in this year."
Acceptance: Australia in 1000 CE says so.

**FR-047 City card** (Must)
When the reader taps a city's dot, InkEpoch shall show a card with its name, the
figure, the figure's year, its source and the buttons Its figures, Read about it
and This place over time.
Acceptance: Baghdad in 1000 shows 125,000 from Chandler. In 1050 it still says
"in 1000 CE".

**FR-048 Sources that differ** (Must; the failure path of FR-047)
If two sources give different figures for one year, then InkEpoch shall give
each with its source on the card; the dot has the size of the first of
Buringh's, Chandler's and Modelski's.
Acceptance: Baghdad in 1000 also gives Modelski's 1,500,000.

**FR-049 A city's figures** (Must)
When the reader taps Its figures, InkEpoch shall show every figure as a chart
and as a table with year, people and source, in pages with arrows. No line shall
join the marks.
Acceptance: Baghdad's 33 figures are all in the table; the page says why no line
joins them.

**FR-050 One figure only** (Must; the failure path of FR-049)
If a city has a single figure, then InkEpoch shall show the table without the
chart.
Acceptance: London, Ontario shows one row and no empty chart.

**FR-051 Reading about a city** (Must)
When the reader taps Read about it, InkEpoch shall open the city's Wikipedia
article as FR-021 does for a state; if it cannot be had, FR-023 and FR-036
apply.
Acceptance: with Wi-Fi off the page says the article could not be fetched and
offers the way back.

**FR-052 Finding a city** (Could)
When the reader types in Find, InkEpoch shall list cities beside states, by the
source's name and the article's name. If none fits it shall say so as it does
now.
Acceptance: "Baghdad" lists the city beside any state of that name;
"Constantinople" finds no city, since no source row uses it.

#### Roads and sea lanes

**FR-053 Roads on the map** (Must)
While a road set is on and covers the year shown, InkEpoch shall draw its lines
over grey land with black borders and say so in the key.
Acceptance: the Roman set shows in 117 CE.

**FR-054 Smaller roads wait** (Must)
While the map is at less than 16 times the whole world, InkEpoch shall leave the
smaller roads and sea lanes out and say that they show closer in, where the set
has any. A sea lane beside
another is drawn once.
Acceptance: Italy at 16 times shows secondary roads; the whole empire does not.

**FR-055 Key to the roads** (Must)
While a road set is on, InkEpoch shall show under the map a sample of each kind
of line drawn, at the same width, with what the source does not know.
Acceptance: the Roman key says that most lines are conjectured and have no date
of their own and that sea lanes that run together are drawn once.

**FR-056 Leaving the years of a set** (Must; the failure path of FR-053)
If the reader goes to a year the set does not cover, then InkEpoch shall take
the lines off and say which years the set covers. It shall draw them again on
coming back.
Acceptance: from 400 to 401 CE the Roman roads go; the page says "Roman roads:
312 BCE to 400 CE."

**FR-057 Routes with no free source** (Must)
InkEpoch shall draw no line that has no source with a usable licence and shall
say so on Layers for the Silk Road and the Sahara.
Acceptance: the sentence stands at the foot of Layers.

#### Voyages

**FR-058 List of voyages** (Must)
When the reader taps Voyages, InkEpoch shall list each journey with its years,
its ends and its number of stops, the oldest first.
Acceptance: nine rows, from the 1st century to 1836.

**FR-059 A voyage** (Must)
When the reader taps a voyage, InkEpoch shall show a map with numbered stops,
the list of the same numbers with places and dates and the quoted sentence of
the stop chosen. The guide to the ports gives no dates.
Acceptance: Magellan's stop 11 is Tidore, 8 November 1521, with its sentence.

**FR-060 Lines between stops** (Must)
InkEpoch shall join the stops by straight dashed lines and say on the same page
"Each dashed line only joins two stops. It is not the way taken."
Acceptance: the sentence is on every voyage in both layouts.

**FR-061 A stop with no settled place** (Must; the failure path of FR-059)
If a stop's place is not settled, then InkEpoch shall list it with "place not
settled" and give it no mark.
Acceptance: Ocelis has a row and no mark.

**FR-062 From a voyage to the atlas** (Should)
When the reader taps "The world in" with a year, InkEpoch shall show the map of
the voyage's first year; for the guide, which has none, that of 50 CE.
Acceptance: Magellan's opens 1519.

#### Old maps

**FR-063 Gallery of old maps** (Must)
When the reader taps Old maps, InkEpoch shall show the maps, the oldest first,
with English names and dates, in pages.
Acceptance: 59 maps over 8 pages; the undated stick chart comes last.

**FR-064 One old map** (Must)
When the reader taps a map, InkEpoch shall show it whole with maker, date,
holder, one quoted sentence, the credit and the licence. A fact not known shall
have no row.
Acceptance: Behaim's globe shows no "Kept at" row.

**FR-065 Look closer** (Must)
When the reader taps Look closer, InkEpoch shall show the map enlarged with
arrows, plus, minus, Whole and a small picture on which a red box marks the part
shown.
Acceptance: the arrow is not shown at an edge of the map.

**FR-066 The larger copy cannot be had** (Must; the failure path of FR-065)
If the larger copy is neither kept nor fetched, then InkEpoch shall enlarge the
built-in copy and say that the sharper one could not be fetched.
Acceptance: with Wi-Fi off the page says so and still zooms.

**FR-067 From an old map to the atlas** (Must)
When the reader taps "The world in" with a year, InkEpoch shall show its own map
of that year; if a map has no year the button shall not be shown.
Acceptance: the Catalan Atlas opens 1375; the stick chart has no such button.

#### Credits

**FR-068 Credits** (Must)
InkEpoch shall credit Chandler, Modelski, Reba and others, Buringh, Itiner-e,
al-Thurayyā, Viabundus, Wikipedia and each old map's file, in About, NOTICE.md
and SOURCES.md between them, with licence and address, saying that the lines
were simplified. If a licence cannot be confirmed before release, that source
shall be left out.
Acceptance: a test finds one credit for every source letter and road set in the
data.

#### Turning

**FR-034 Layout follows the tablet** (Must)
When AppLoad reports a rotation, InkEpoch shall draw whatever is showing
again in the landscape layout for codes 1 and 2 and in the portrait layout for
codes 0 and 3, keeping the year, the view's middle and scale, the layers, the
card, an article's page and what a page beside the map shows.
Acceptance: a test per screen turning a fake screen and then tapping a control
of the new layout.

### 3.2 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds for each of the 12 maps timed in 2.3; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-SPEED-002 | A map with cities or roads takes at most 2 seconds from a tap to the frame handed to AppLoad, in the worst of the 12 maps timed in 2.3 | A timing run on the tablet |
| NFR-START-001 | The map shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; an article's pictures keep their own | A test over the theme, as InkBoard's |
| NFR-COLOUR-002 | Text on a colour is black with a white edge; a sign on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: every border is a black line and every state gives its name when tapped | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | No text is smaller than 52 px except names on the map, the timeline's years, the tagline, the World button, credits, the names and keys of what lies on the map, a city's card and the pages beside the map. Of those a sentence, a button and a figure are at least 34 px; nothing is below 30 px | A test over the size table |
| NFR-FIT-001 | Every city's card and figures, every stop of a voyage and every old map is laid out in both layouts with no word cut or overlapping | A test over all the data |
| NFR-SHAPE-001 | Neighbours that share a border in the source share it on the map, with no gap or overlap made by the simplifying | A test over the packed borders |
| NFR-NET-001 | Nothing is fetched except an article or a sharper old map the reader asks for, at CurioVault's pace and limits | A test counting requests |
| NFR-NET-002 | The layers and the pages beside the map fetch nothing but the article or the sharper old map the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article or a sharper old map is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-DATA-002 | Each figure, line, stop and old map carries its source; none is worked out, joined or moved beyond the grid | A test over the data built in |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request; review of every request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that the borders are right. They are one research project's account,
drawn for maps of the world or a continent. Where historians disagree the atlas
shows that account alone and About says so.

### 3.3 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

### 3.4 Data requirements

- **Borders:** the 11,504 records of single states. Records that group others are
  left out, since their members cover the same land. A record starting in a year
  0 starts in 1 CE; one ending there ends in 1 BCE.
- **Map shape:** longitude and latitude at a fixed ratio of 0.8 on the whole
  world, the ratio of the middle latitude when zoomed in. The Antarctic south of
  60° S is left off the whole world.
- **Coasts:** Natural Earth's land at 1:50 million beneath the states, its
  larger lakes over them.
- **Cities:** each has the name and the place of its Wikipedia article, today's
  name. Its figures are those of the rows matched to it, less those under 1,000,
  those a source worked out from others and slips of typing: a figure five times
  as large or as small as both beside it. Four more, read by hand, are refused as wrong.
- **Roads:** each line is its source's on the borders' grid. None is joined to
  another or dated by itself.
- **State kept on the tablet:** the last year and view, the layers that are on,
  bookmarks, articles and sharper old maps.
  Kept articles stay until the reader deletes them, as DEVELOPMENT.md shows;
  there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Cliopatria's borders are CC BY 4.0: the atlas
credits it, gives the licence's address and says the borders are simplified (FR-011,
FR-033). Natural Earth is in the public domain. Wikipedia's words are CC BY-SA
4.0; pictures carry their own licences. The figures by Chandler and Modelski are
CC BY 4.0 by the record DataCite holds of each file; Buringh's are CC0; the three
sets of roads are CC BY 4.0 (FR-068). NOTICE.md says what the GPL covers and names
the authors; SOURCES.md credits each old map and each sentence. Tests use sample states and text.

### 4.2 Localisation

English only. Names of states are written as the source has them, those of cities
as the English Wikipedia titles them.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a border or a name
that is wrong in the source. The atlas names its source on the map so that an
error can be reported there; a newer version of the source comes with a new
version of the app.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Historical Basemaps, 54 dated maps | Cliopatria, spans of years | Dates, licence and errors: see 2.3 |
| QML front end with a separate back end | One Go program on the shared module | The way the other three apps already work on this tablet |
| SQLite database and data packs | Borders built into the app | They are 1.15 MB and load in under half a second |
| Ivory paper, ochre, burgundy, sage and slate | White paper and pure colours | Muted shades read as grey on this panel (InkBoard NFR-COLOUR-002) |
| Eight modes | One atlas with reading, comparing and finding, layers and pages beside the map | See 1.3 |
| Nearest earlier map shown for a missing year | Not needed | Every record carries its years; a gap is shown as unrecorded |

## Appendix B: Open questions

None beyond the assumptions in 2.5.

## Appendix C: Traceability

The test that fails when the requirement breaks. Paths are under `internal`
unless they start with `cmd` or `tests`; the golden images are those of
`cmd/screenshot`: `TestTheScreensMatchTheirGoldens`.

| Requirement | Test |
|---|---|
| FR-001 | `domain`: `TestTheMapOfAYear`; `infrastructure/borders`: `TestTheRequirementsExamples` |
| FR-002 | `ui/paint`: `TestTheMapsColours`; `infrastructure/borders`: `TestTheRequirementsExamples`; the golden images |
| FR-003 | `infrastructure/sources`: `TestTheColoursBuiltIn` |
| FR-004 | the shared `ui/plot`: `TestWhereANameGoes`, `TestNamesAreWritten`; the golden images |
| FR-005, FR-011 | `ui/paint`: `TestEveryWordFitsItsPlace`; the golden images |
| FR-006 | `ui/app`: `TestAPlace`; `infrastructure/borders`: `TestTheRequirementsExamples` |
| FR-007, FR-008, FR-010 | `domain`: `TestTheWholeWorld`; the shared `geography`: `TestZoom`; `application`: `TestMovingOverTheMap`; `ui/app`: `TestTheMapMoves` |
| FR-009 | the shared `geography`: `TestDrag`, `TestAViewIsHeldWithinItsExtent`; `ui/app`: `TestTheMapMoves`, `TestASlidingFingerTaps`; the shared `TestALiftIsPairedWithItsTouch` |
| FR-012, FR-013 | `domain`: `TestTheNearestChangeInView`; `application`: `TestMovingThroughTime`; `ui/app`: `TestGoingToAnotherYear` |
| FR-014 | `domain`: `TestTheTimeline`; `ui/layout`: `TestTheTimeline` |
| FR-015, FR-035 | `domain`: `TestAYearEntered`; `application`: `TestTheNumberPad`; `ui/app`: `TestGoingToAnotherYear` |
| FR-016 to FR-019 | `application`: `TestTheCard`; `ui/app`: `TestAPlace`; the golden images |
| FR-020 | `domain`: `TestAPlaceOverTime`; `application`: `TestThePlacesList`; `ui/app`: `TestAPlace` |
| FR-021, FR-022 | `application`: `TestAStatesArticle`; `ui/app`: `TestReadingAboutAState`; the shared `reading` and `library` tests |
| FR-023, FR-036 | `ui/app`: `TestAnArticleThatCannotBeHad` |
| FR-024 to FR-026 | `application`: `TestComparing`; `ui/app`: `TestComparing`; the golden images |
| FR-027 to FR-029 | `domain`: `TestFind`, `TestAStateAsAWhole`; the shared `geography`: `TestALandIsShownWhole`; `application`: `TestFindingAState`; `ui/app`: `TestFinding` |
| FR-030 to FR-032 | `application`: `TestBookmarks`, `TestTheDeskOpensAsItWasLeft`; `ui/app`: `TestBookmarks` |
| FR-033 | `ui/app`: `TestTheMenu`, `TestBookmarks` |
| FR-034 | `ui/app`: `TestTurning`, `TestReadingAboutAState` |
| NFR-SPEED-001 | `tests/speed`: `BenchmarkMaps`, run on the tablet: 0.20 to 1.26 seconds |
| FR-037, FR-040 | `application`: `TestTheLayersAreKept`; `ui/app`: `TestTheLayersPage`; the golden images |
| FR-038, FR-039, FR-057 | `application`: `TestTheLayersAreKept`; `tests/fit`: `TestTheOtherLayersExamples`; the golden images |
| FR-041, FR-042 | `domain`: `TestWhatIsKnownOfACity`, `TestTheCitiesOfAYear`; `ui/paint`: `TestTheCitiesDots`; `tests/fit`: `TestTheCitiesExamples` |
| FR-043 | `domain`: `TestWhatIsKnownOfACity`; `infrastructure/sources`: `TestTheFiguresAreTheSources`, `TestTheCitiesBuiltIn` |
| FR-044, FR-046 | `application`: `TestTheKeyOfTheCities`; `ui/layout`: `TestThePartsOfAMapWithAKeyStayApart`; `tests/fit`: `TestEveryLayer` |
| FR-045 | `ui/paint`: `TestTheCitiesDots`; `tests/fit`: `TestTheCitiesExamples` |
| FR-047, FR-048 | `application`: `TestACitysCard`, `TestTheDots`; `ui/app`: `TestACityOnTheMap`; `tests/fit`: `TestEveryCitysCard`, `TestTheCitiesExamples` |
| FR-049, FR-050 | `application`: `TestACitysFigures`; `tests/fit`: `TestEveryCitysFigures`, `TestTheCitiesExamples` |
| FR-051 | `ui/app`: `TestACityOnTheMap`, `TestAnArticleAskedForFromAPage` |
| FR-052 | `application`: `TestFindingACity`; `tests/fit`: `TestTheCitiesExamples` |
| FR-053 | `domain`: `TestRoads`; `ui/paint`: `TestRoadsLieOnGreyLand`; the golden images |
| FR-054 to FR-056 | `application`: `TestTheKeyOfTheRoads`; `infrastructure/sources`: `TestTheRoadsAreTheSources`, `TestSeaLanesAreThinned`; `tests/fit`: `TestTheOtherLayersExamples` |
| FR-058 to FR-060, FR-062 | `application`: `TestTheVoyages`; `ui/app`: `TestAVoyage`; `tests/fit`: `TestEveryStop`; the golden images |
| FR-061 | `domain`: `TestTheBoxOfAVoyage`; `ui/paint`: `TestTheStopsOfAVoyage`; `infrastructure/sources`: `TestTheVoyagesBuiltIn` |
| FR-063, FR-064, FR-067 | `application`: `TestAnOldMap`; `ui/app`: `TestTheListOfOldMaps`, `TestAnOldMap`; `tests/fit`: `TestEveryOldMap`, `TestTheOtherLayersExamples` |
| FR-065 | `application`: `TestLookingCloser`; `ui/app`: `TestAnOldMap`; `ui/paint`: `TestAPartOfAnyPicture` |
| FR-066 | `application`: `TestWhichCopyIsLookedAt`; `ui/app`: `TestLookingCloserOffline` |
| FR-068 | `application`: `TestTheCreditsNameWhatIsDrawn`; `ui/paint`: `TestAboutNamesTheSources`; `infrastructure/sources`: `TestTheCreditsNameEverySource` |
| NFR-SPEED-002 | `tests/speed`: `BenchmarkMaps`, to be run on the tablet |
| NFR-START-001 | `tests/speed`: `BenchmarkLoad`, run on the tablet: up to 0.46 seconds before the first map is drawn |
| NFR-COLOUR-001, NFR-COLOUR-002 | `ui/theme`: `TestOnlyPureHuesAndGreys`; the shared `theme` tests |
| NFR-COLOUR-003 | the shared `TestTheRefreshModeMessages` |
| NFR-COLOUR-004 | review of the golden images |
| NFR-LEGIBLE-001 | `ui/layout`: `TestNoTextIsTooSmall` |
| NFR-SHAPE-001 | `infrastructure/borders`: `TestTheBordersDoNotOverlap`; `infrastructure/sources`: `TestTheSourcesBecomeAnAtlas` |
| NFR-NET-001 | `ui/app`: `TestReadingAboutAState`; the shared `pace` tests |
| NFR-NET-002 | `ui/app`: `TestAnOldMap`, `TestLookingCloserOffline`, `TestACityOnTheMap` |
| NFR-FIT-001 | `tests/fit`: `TestEveryCitysFigures`, `TestEveryCitysCard`, `TestEveryStop`, `TestEveryOldMap`, `TestEveryLayer` |
| NFR-DATA-002 | `infrastructure/sources`: `TestWhatIsBuiltInIsClean`, `TestTheCitiesBuiltIn`, `TestTheRoadsBuiltIn`, `TestTheVoyagesBuiltIn`; `cmd/packpages`: `TestEachPartFindsItsFault` |
| NFR-AWAKE-001 | `ui/app`: `TestReadingAboutAState`, `TestAnArticleComesLate`; the shared `awake` tests |
| NFR-PRIV-001 | the root's `TestTheAppNamesItselfAndItsPage` |
| NFR-DATA-001, NFR-LOG-001 | the shared `atomic` and `runtime` tests |
| C-6 | `tests/structural`: `TestTheTreeKeepsEveryInvariant` |
| C-7 | `infrastructure/sources`: `TestABadSourceIsRefused`; `infrastructure/borders`: `TestTheBordersBuiltIn` |
