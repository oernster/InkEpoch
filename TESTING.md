# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is
checked first and stops it; the rest run at the same time, each told in this
order. Any failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or
   where a statement was run by no test, naming each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain` | 100% | reachable with no network, no device and no clock |
| `internal/application` | 100% | the same, through a hand-written store |
| `internal/infrastructure` | none | measured above 90%; the lines left are failures that data built into the binary does not give |
| `internal/ui` | none | measured above 90%; the rest of the drawing is proved by the golden images, which another package holds |

## What each suite proves

`internal/domain`: which records are on the map of a year; who is at a place and
who was there over time, gaps included; the nearest year that changes what is in
view; finding by letters whatever the accents; the whole world on the map; years with
no year 0. The last figure of a city, how old it is and the size of its dot; the
years of a set of roads; the box a voyage is shown in. Zooming and dragging are tested in the shared module.

`internal/application`: every way the desk changes, its words and what it saves;
two maps moving as one; the number pad refusing a year the atlas does not hold;
a bookmark that cannot be saved is said to be. The layers as they are kept, their
keys and credits, a city's card and figures, each voyage and old map, the steps of
the closer look.

`internal/infrastructure/borders` reads the borders built in. They hold what the
source held, the examples in REQUIREMENTS.md come out as written and no spot tried
is held by two states. A file cut short at any byte is refused.

`internal/infrastructure/sources` makes an atlas from small made-up sources:
groups and specks left out, year 0 put right, neighbours still sharing their
border. Over the real borders it counts the neighbours that share a colour. It
makes the cities and the roads from made-up files too: which figures are left out,
which lines, that sea lanes side by side are drawn once and that a changed file is
refused. Over what is built in, every sentence is whole, every picture has its
maker and a licence, every figure keeps to the rules.

`internal/infrastructure/packed` writes the cities and the roads and reads them
back; a damaged file is refused; every old map has both its pictures.

`internal/ui/layout`: nothing overlaps on any screen in either layout, every key
answers in its middle, every marked year on the timeline can be tapped, no text
is under its size.

`internal/ui/paint`: every label in the real fonts against its place,
the map's colours, every screen at its layout's size. Filling, outlining and where a name
goes are tested in the shared module.

`internal/ui/app` runs the real loop on a fake screen that taps, drags, turns and
closes: every control, a finger that slides on a button, an article fetched,
kept, late, refused or given up, faults beside the loop and in drawing, the ways
a run ends. It counts the requests: none before an article or a sharper old map is
asked for.

`cmd/screenshot` compares 54 screens over what is built in with their golden
images. A plain grey picture stands for every old map.

`cmd/packpages` holds a made-up list to a made-up Wikipedia: a sentence, a
revision, a page or a picture that is not as written stops it. The fonts have every
letter of the names built in.

`tests/fit` lays out every page of the real data in both layouts: the card and the
figures of 2,852 cities, every stop of every voyage, every old map whole and close
up, the Layers page and the keys. No word may be cut, no box empty, no two places a
tap could mean may overlap. It checks the examples in REQUIREMENTS.md as well.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. They hold no copied
article: words are samples and pictures are generated.

`cmd/packborders`, `cmd/packlayers` and `cmd/packpages` do reach the network. They
are run by hand when a source changes ([DEVELOPMENT.md](DEVELOPMENT.md)) and are not
part of the gate. How the
colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept. The README shows
some of them:

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the maps on the tablet

`tests/speed` times 24 maps from the desk to the frame handed to AppLoad, each
with no layer, with cities, with roads and with both, then a voyage and the loading
of all that is built in. It holds no checks, so read the times against the 2
seconds of NFR-SPEED-001 and NFR-SPEED-002. Close every other app first:

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/domain/
```

```powershell
go test -run TestAPlace ./internal/ui/app/
```

The run loop's tests also pass under the race detector, which needs a C
compiler:

```powershell
go test -race ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
