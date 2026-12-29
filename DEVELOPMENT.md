# Development

How to work on InkEpoch from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkEpoch.git
```

```powershell
Set-Location InkEpoch
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkepoch`.
4. Builds `cmd/inkepoch` for `linux/arm64` with no C code into
   `build\inkepoch\inkepoch`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkEpoch first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkepoch/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkepoch\inkepoch).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkepoch/inkepoch"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| Articles and pictures | `/home/root/.cache/inkepoch/` |
| The log | `/home/root/.cache/inkepoch/inkepoch.log` |
| The last map and the bookmarks | `/home/root/.config/inkepoch/state.json` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkepoch/inkepoch.log"
```

Its screens can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## The borders

`internal/infrastructure/borders/borders.bin` is made by a command, never by
hand. It downloads Cliopatria and Natural Earth's land and lakes, checks each
against the SHA-256 written in it, then says what it made and names any record too
small for the grid:

```powershell
go run ./cmd/packborders
```

`-from <folder>` reads files already downloaded. To take a newer version of a
source, change its address and its SHA-256 in `cmd/packborders/main.go`, run it,
then read what the tests over the real borders say.

## The cities and the roads

`cities.bin` and `roads.bin` in `internal/infrastructure/packed/data` are made the
same way. The command downloads 133 MB and says how many cities, figures and lines
it kept and left out; `-from <folder>` reads files already there:

```powershell
go run ./cmd/packlayers
```

Which row of which file is which city, by its Wikipedia article, is in
`internal/infrastructure/sources/cities.json`.

## The voyages and the old maps

`voyages.json` and `oldmaps.json` in the same folder are written by hand. After a
change to either, this holds every sentence to its article, makes the pictures and
writes [SOURCES.md](SOURCES.md):

```powershell
go run ./cmd/packpages
```

`-only articles` does one part. `-kept` asks no site: what it fetched before is
read from `build/sources`.

## Removing it

These delete the app, then everything it kept, bookmarks included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkepoch"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkepoch /home/root/.cache/inkepoch"
```

## Moving from ChronoAtlas

InkEpoch was first released as ChronoAtlas. The tablet sees it as a new app. Close both, then bring over the last map, the bookmarks and the kept
articles, before starting InkEpoch for the first time:

```powershell
ssh root@<tablet address> "mv /home/root/.config/chronoatlas /home/root/.config/inkepoch && mv /home/root/.cache/chronoatlas /home/root/.cache/inkepoch"
```

This deletes the old app:

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/chronoatlas"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Needs Wi-Fi the first time" | the article is not kept yet and could not be fetched | turn Wi-Fi on, tap "Read about it" again; the log says why |
| "The sharper copy could not be fetched" | the larger copy of an old map is not kept yet and could not be fetched | turn Wi-Fi on, tap "Look closer" again |
| "Wikipedia is busy; try again later" | Wikipedia asked the app to wait | try again later; the maps are not affected |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkEpoch, deploy again |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

A border or the name of a state that looks wrong is most likely so in the source, which takes
reports at
[its own page](https://github.com/Seshat-Global-History-Databank/cliopatria/issues).

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About, the log and
the name the app gives when it fetches; the build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- Land with nothing recorded is never called empty.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
