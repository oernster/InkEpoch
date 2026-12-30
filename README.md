# InkEpoch

![The world in 1279 in landscape: the Mongol Empire from China to Hungary, other states in pure colours, unrecorded land in grey, a timeline beneath](cmd/screenshot/testdata/inkepoch-world-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/inkepoch-world-portrait.png).
A tap opens [a state's card](cmd/screenshot/testdata/inkepoch-place-landscape.png);
two years can be [compared](cmd/screenshot/testdata/inkepoch-compare-landscape.png);
[cities](cmd/screenshot/testdata/inkepoch-cities-close-landscape.png) and
[roads](cmd/screenshot/testdata/inkepoch-roads-close-landscape.png) can lie on the map.*

A historical atlas for the reMarkable Paper Pro. It shows who held which land in
any year from 3400 BCE to 2024 and moves through place and time with a tap.
Cities, roads, voyages and old maps go with it. All of that is built in and needs
no network. A full Wikipedia article needs Wi-Fi the first time you open it.

> **Commercial licences available.** InkEpoch is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the borders, the cities' figures,
> the roads, the old maps and Wikipedia's articles keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes to wander through history on a map.

## Who it is not for

- An unmodified tablet.
- Anyone who needs the borders to be right. They are one research project's
  account, drawn for maps of the world or a continent. Historians disagree about
  many of them.
- Anyone looking for battles, the Silk Road or the ways over the Sahara: it has
  none. No source that may be used was found for those two routes.

## What it does

- **Any year:** step to the next change in the part of the world on screen, tap
  the timeline or enter a year.
- **Any place:** zoom to 32 times the whole world, drag the map and tap a state
  for its name and years.
- **This place over time** lists everyone recorded as holding the place tapped.
- **Read about it** opens the state's Wikipedia article with its pictures. It
  needs Wi-Fi the first time; after that it is kept on the tablet.
- **Compare** shows two years together, in one view.
- **Find** lists states and cities by the first letters of any word in their names.
- **Cities:** 2,852 of them, each a dot sized by the last figure a source gives.
  A dot is hollow once that figure is 51 years old and gone after 200. Tap one
  for its people, the year and who says so, then for every figure it has.
- **Roads:** the Roman Empire's, the Islamic world's and northern Europe's, each
  in the years it is known for.
- **Voyages:** nine journeys, from a guide to the ports of the 1st century to
  Darwin's, stop by stop with a sentence on each. All but the guide give the dates.
- **Old maps:** 59 of them, whole and close up. Looking closer fetches a sharper
  copy over Wi-Fi and keeps it; without one the copy built in is enlarged.
- **Bookmarks** keep a map to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Land with nothing recorded is grey. That means the source says nothing about it,
not that nobody lived there: Africa and the Americas are thin before 1500.

No figure of a city is ever worked out from others: each is shown with its own
year. A dashed line between two stops of a voyage only joins them; it is not the
way taken.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article or a sharper old map you ask for. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Borders | [Cliopatria](https://github.com/Seshat-Global-History-Databank/cliopatria) 0.2.2: 11,504 records of 1,551 states |
| Coasts and lakes | [Natural Earth](https://www.naturalearthdata.com) 5.1.2, 1:50 million |
| Cities | Chandler's and Modelski's figures as put on the map by Reba, Reitsma and Seto; Buringh's for Europe |
| Roads | [Itiner-e](https://itiner-e.org), [al-Thurayyā](https://althurayya.github.io) and [Viabundus](https://www.viabundus.eu) |
| Articles, voyages and old maps | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkEpoch/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkEpoch and press Install.
4. Open AppLoad on the tablet and start InkEpoch.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkEpoch.git
Set-Location InkEpoch
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkEpoch.git
cd InkEpoch
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source
- [SOURCES.md](SOURCES.md): the makers and the licences of the old maps and the words

## Room on the tablet

InkEpoch takes about 38 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The two measured took about 6 MB each with their sharper maps. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open. If you mean to read a lot, about 500 MB free is a sensible amount: room for some 80 of those.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

InkEpoch is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="docs/donate-large.png" alt="Donate to InkEpoch" width="120"></a>

## Licence

© Oliver Ernster. InkEpoch's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence for my own code is also
available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The borders are Cliopatria's, by the Seshat project, under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). They are simplified
here: every corner is put on a grid of 0.02 degrees and records that only group
others are left out. They are described in
<https://doi.org/10.1038/s41597-025-04516-9>. Natural Earth's coasts are in the
public domain. The cities' figures and the roads are under CC BY 4.0 but for
Buringh's, which are CC0. [SOURCES.md](SOURCES.md) credits each old map and each
sentence.

The build also takes in `golang.org/x` libraries (BSD 3-Clause) and the DejaVu
fonts, whose
[licence](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt)
travels with them in reMarkablePro-common. Each keeps its own terms.

[NOTICE.md](NOTICE.md) says what each licence covers and names the authors.
