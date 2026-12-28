# Development

## Tools

| Tool | What for | Where |
|---|---|---|
| Go (the version in `go.mod`) | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |

`staticcheck` is fetched by the gate through `go run` the first time, so
that run needs the network.

## Getting the source

Each app's `go.mod` points at `../reMarkablePro-common`; each app's
scripts clone this module there the first time they run (their
`common.ps1`; `common.sh` on macOS and Linux), so building an app
needs no clone of this by hand.
[SETUP.md](SETUP.md) takes a stock tablet to a running app. To work on this
module on its own, clone it beside the apps:

```powershell
git clone https://github.com/oernster/reMarkablePro-common.git
```

## Changing it

Run this module's gate, then the gate of every app that uses it, since a
change here reaches them all at their next build:

```powershell
.\test.ps1
```

```powershell
..\InkBoard\test.ps1
```

The others are Anatomica, Chronarium, CurioVault, InkBrew, InkCacao, InkCosmos,
InkEpoch, InkFromage, InkFudge, InkGem, InkMatter, Inkquirer, Luminarium,
Scribarium and WildFolio, each run the same way.

On macOS and Linux:

```sh
./test.sh && ../InkBoard/test.sh
```

A change to `gate.ps1` reaches every repository's gate at once; so does a
change to `build-app.ps1` or `deploy-app.ps1` reach every app's build and
deploy, which each app's DEVELOPMENT.md describes step by step. Each has a
`.sh` twin (`gate.sh`, `build-app.sh`, `deploy-app.sh`), as has
`autostart.ps1` (`autostart.sh`), for macOS and
Linux: a change to one is made to its twin in the same commit.

A change to anything the dashboard draws must leave its golden images
byte-identical unless the change is meant to be seen; the dashboard's
TESTING.md says how to rewrite them after a deliberate change.

## The map of the countries

`infrastructure/countries/countries.bin` is made by a command, which downloads its source once and
checks its SHA-256:

```powershell
go run ./cmd/packcountries
```

It draws Crimea as part of Ukraine. The goldens of the apps that show the map change with it.

## Dependencies

`golang.org/x/image` stays at the version in `go.mod` until the apps' golden
images are rewritten with it: `go mod tidy` may propose a newer one, which can
move pixels. Put it back with:

```powershell
go get golang.org/x/image@v0.43.0
```

## Versioning

`VERSION` holds this module's version. The apps build against the clone
beside them; each app's own `VERSION` names what ships.

## Standing rules

- Nothing one app alone needs belongs here.
- Each app keeps its own wording: the shared screens take their labels.
- Every colour lives in `ui/theme`; every new guard gets a planted violation
  in `archtest/archtest_test.go`.

---

[ARCHITECTURE.md](ARCHITECTURE.md) · [TESTING.md](TESTING.md)
